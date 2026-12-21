# AGENTS.md — workflow-cli

> Component of the Drycc Workflow platform. `../workflow/AGENTS.md` defines
> the platform-wide rules — Language, commit format, design and test
> discipline, the Controller API contract, CI-injected build variables
> (DEV_REGISTRY/CODENAME), and the integration architecture — and they
> apply in full here. This file adds only the rules specific to this
> repository; update it in the same commit that changes them.

`drycc` is the command line utility for the Drycc PaaS. This Go project is the
**user-facing tier** of a three-repo stack — it talks to a controller over HTTP
through `controller-sdk-go`. Read this file before editing anything.

**i18n is a definition-of-done rule.** Every user-visible string — help text,
errors, prompts, progress/success messages, table headers and detail labels —
is wrapped with `i18n.T()` and translated in the same change that introduces
it. `internal/i18ncheck` enforces this as part of `go test ./...`; see
[i18n](#i18n--translation-is-part-of-the-feature-not-a-follow-up).

## The three-repo stack (read first)

```
controller            (Python/Django, the API server)  ← defines the contract
   ↓ HTTP REST
controller-sdk-go     (Go client SDK)                  ← wraps the HTTP calls
   ↓ imported
workflow-cli          (this repo, the `drycc` binary)  ← parses args, renders output
```

- The **controller is the source of truth** for URL shape, request/response
  payloads, and error semantics. When adding a feature, look at the controller's
  `rootfs/api/urls.py` and `rootfs/api/views/` first.
- A new backend endpoint normally touches **all three repos**: add the SDK
  function, then the CLI command, then (if needed) the controller test already
  exists or is added by the controller author.
- These repos live as siblings on this machine under `~/Sources/`. Paths used in
  examples below assume that layout.

## Tech stack

- Go 1.26, module path `github.com/drycc/workflow-cli`
- CLI framework: `github.com/spf13/cobra`
- HTTP client: `github.com/drycc/controller-sdk-go`
- Output: `github.com/olekukonko/tablewriter` (tables), `pkg/coder` (flat TOML)
- i18n: `github.com/chai2010/gettext-go` + `.po`/`.mo` catalogs
- `vendor/` is **gitignored** — it is regenerated locally, never committed

## Directory structure

```
cmd/root.go            Binary entrypoint; builds the root cobra command
internal/
  parser/              cobra command definitions (one file per domain)
  commands/            command implementations (DryccCmd methods) + Commander interface
  completion/          shell-completion helpers (AppCompletion, AddonCompletion, ...)
  loader/              LoadAppSettings: resolves appID + settings + SDK client
  template/            cobra example templating
  plugins/             plugin loader
  i18ncheck/           i18n gate: catalogs, extraction, unwrapped-string AST scan
pkg/
  coder/               TOML encode/decode (flat snake_case, no K8s Manifest wrapper)
  i18n/                translation loader + catalogs (en_US, zh_CN)
  settings/            client config file (~/.drycc/client.json)
  testutil/            test HTTP server + helpers
  git, ssh, logging, webbrowser   small supporting packages
scripts/
  build                release build script
  update-translations.sh   i18n extraction (needs go-xgettext + gettext)
version/               version constants
```

## Command layers

Every domain (addons, apps, certs, gateways, ...) is spread across the files
below. To add a subcommand you touch the ones that apply. Example for
`addons conn`:

| Layer | File | Responsibility |
|-------|------|----------------|
| 1. SDK | `controller-sdk-go/<domain>/<domain>.go` | `Connection(c, appID, name)` → HTTP call |
| 2. command | `internal/commands/addons.go` | `(d *DryccCmd) AddonsConnection(...)` — loads settings, calls SDK, renders output |
| 3. cobra wiring | `internal/parser/addons.go` | `addonsConnectionCommand(cmdr)` — `Use`/`Short`/`Example`/flags; registered in `NewAddonsCommand` via `cmd.AddCommand(...)` |
| 4. interface | `internal/commands/commands.go` | add the method signature to the `Commander` interface |
| 5. root | `cmd/root.go` | `rootCmd.AddCommand(parser.NewAddonsCommand(&cmdr))` (only for new top-level domains, not subcommands) |
| 6. completion | `internal/completion/completion.go` | `<Domain>Completion` struct with `CompletionFunc` (shell tab-complete) |
| 7. coder | `pkg/coder/<domain>.go` | only when the command reads/writes TOML config files |

**Don't forget layer 4.** The `Commander` interface enumerates every command
method; mocks and tests rely on it. Adding a `DryccCmd` method without declaring
it in the interface is the #1 missed step.

## Conventions

### Naming
- Top-level cobra `Use` strings are **full words** unless they are an industry
  term (`tls`, `ps`, `ptypes`, `certs`). `addons`, `gateways`, `volumes`,
  `domains` are all full words. Don't abbreviate casually.
- Go identifiers mirror the SDK/controller exactly: SDK `Connection()` → CLI
  `AddonsConnection()`. Never invent a divergent name (e.g. don't call the SDK
  `Connection` something else in the CLI).
- `addon` / `AddOn` / `addon` — the project spells it **lowercase "addon"** in
  prose and identifiers (`addons`, `AddonInstance`, `AddonClass`). Keep it.

### i18n — translation is part of the feature, not a follow-up

Every string a user can see is part of the feature's definition. Decide about it
while writing the code; do not leave it for a later "i18n pass". A new command,
flag, error or table is not done until it renders correctly under
`LANG=zh_CN.UTF-8` and the gate passes.

**Must be wrapped with `i18n.T()` and translated:**
- cobra `Short` / `Long` / flag descriptions / `<arg>` descriptions;
- every runtime message: errors (`fmt.Errorf`, `errors.New`), warnings,
  confirmation prompts, progress and success text, `d.Print*` / `fmt.Print*`;
- table headers (`getDefaultFormatTable`) and detail-row labels
  (`table.Append([]string{"Name:", ...})`);
- errors emitted from supporting packages (`pkg/settings`, `pkg/git`,
  `pkg/ssh`, `internal/loader`).

**Must stay untranslated:**
- cobra `Use` syntax and `Example` command lines (`Example` placeholders may be
  translated through `template.CustomExample`);
- flag names, API paths, JSON/YAML keys, environment variable names;
- machine formats and protocol identifiers: `key=value`, `type=#unit`,
  `http_get`, `post_start`, status enums;
- errors returned by `controller-sdk-go` (the library has no locale).

**Message shape.** Keep one complete format string per message (including
`%s` / `%w` order) and apply arguments outside the translation. Never
concatenate translated fragments; keep `%w` where it is so `errors.Is/As` still
works.
```go
Short: i18n.T("Show connection details for an addon"),
return fmt.Errorf(i18n.T("failed to write Procfile: %w"), err)
d.Printf(i18n.T("No addons found in %s app.\n"), appID)
table := d.getDefaultFormatTable([]string{i18n.T("NAME"), i18n.T("VALUE")})
table.Append([]string{i18n.T("App:"), app.ID})
```
Do **not** call `i18n.T` from a package-level `var`/`const`: it loads the locale
while the package initializes, before `main` or `TestMain` can set `LANG`. Use a
function or translate at the call site.

**Catalogs.** They live in `pkg/i18n/translations/drycc/{en_US,zh_CN}`. `en_US`
is generated from the template and must stay an exact `msgstr == msgid` mirror
(tests assert English output); never translate it. `zh_CN` must have no empty
`msgstr`; identical msgstr is allowed only for the technical allowlist in
`internal/i18ncheck` (`CPU`, `ID`, `SAN`, `TOKEN`, `UUID`, `DRYCC_CA_CERT: %w`).
Keep the technical term "addon" untranslated and preserve format verbs
verbatim.

After adding or changing any user-visible string:
```bash
export PATH="$PATH:$(go env GOPATH)/bin"                  # go-xgettext lives here
go install github.com/gosexy/gettext/go-xgettext@latest    # one-time
bash scripts/update-translations.sh -xkg                   # extract + merge + build .mo
# translate every new/empty zh_CN msgstr in
# pkg/i18n/translations/drycc/zh_CN/LC_MESSAGES/cli.po
bash scripts/update-translations.sh -g                     # sort + rebuild .mo
go test ./internal/i18ncheck                               # gate (also runs via go test ./...)
```
The gate and extraction both scan all of `cmd`, `internal` and `pkg`, excluding
`pkg/i18n`, `pkg/testutil` and `internal/i18ncheck`; a new package is covered
automatically.

**New-feature i18n walkthrough** (do it with the feature, not after):
1. Grep the new code for user-facing literals (`fmt.Errorf`, `errors.New`,
   `d.Print*`, `getDefaultFormatTable`, `table.Append`, flag descriptions).
2. Wrap each literal in place — including headers and labels even when the API
   payload is English and even when the table is empty.
3. Run `-xkg`, translate every new zh_CN `msgstr`, run `-g`, then run the gate.
4. Smoke-test in Chinese: `LANG=zh_CN.UTF-8 LC_ALL=zh_CN.UTF-8 go run . <cmd> --help`,
   plus at least one success and one error path.

### Output rendering
- **Lists** -> `d.getDefaultFormatTable([]string{i18n.T("NAME"), i18n.T("VALUE")})`,
  render with `table.Append`/`table.Render`. Headers and row labels are
  user-visible, so translate them (see i18n). The table is whitespace-packed
  (`NoWhiteSpace`); assert with `assert.Contains` in tests, not exact-string
  equals.
- **Single-object details** -> `pkg/coder` flat TOML (snake_case, no K8s Manifest
  wrapper) via a `*Coder.Encode()`. `Encode` uses `MarshalTOML` (reflection over
  SDK structs keeps the field order, json tags name the keys); `Decode` is
  `UnmarshalTOML` (TOML -> map -> JSON -> SDK request struct) - no field
  renaming, no duplicated struct definitions.
- **Connection/secret-style key->value blobs** -> KEY/VALUE table, keys sorted
  (`i18n.T("KEY")` / `i18n.T("VALUE")`).
- **Mutating ops** (apply/remove/upsert) -> print `i18n.T("<verb> <obj> ... ")`,
  call `progress(d.WOut)` for a spinner, then `i18n.T("done")`.

### Shared parser state
`internal/parser/flags.go` holds **package-level** `app`, `version`, `limit`
vars reused across command constructors. Set via `PersistentFlags` / `Flags`.
`commands.ResponseLimit(limit)` resolves `0` → user's configured default.

### Flag and argument order
`--help` is part of the UX: order flags the way a user reasons about the task,
not the order they happened to be written.

- Positional arguments in `Use` follow the objects: scope first, then the
  value/action (`certs attach <name> <domain>`, `volumes add <name> <size>`).
  Optional arguments stay in brackets.
- Leaf subcommands set `cmd.Flags().SortFlags = false` and declare flags in
  business order:
  1. scope/target (`--app`, `--ptype`, `--container`, `--version`),
  2. primary input (`--remote`, `--path`, `--procfile`, `--mount`, `--lines`),
  3. behavior modifiers (`--follow`, `--interactive`, `--save`, `--merge`,
     timeouts),
  4. destructive overrides (`--force`, `--overwrite`) and the final
     confirmation (`--confirm`) at the end — when both exist, put `--confirm`
     after `--force`;
  5. security opt-outs such as `--insecure` last of all, so the dangerous
     choice is the last thing users read.
- Group related flags together (`--nfs-*` before `--oss-*`, probe tuning in
  Kubernetes order) instead of interleaving unrelated options.
- Domain/parent commands (`New<Domain>Command`) keep cobra's default sorting for
  their shared flags: they are inherited by subcommands (`--app`, `--ptype`,
  `--version`, `--limit`) and forcing declaration order across the local /
  persistent boundary renders them in the wrong order. Set
  `cmd.PersistentFlags().SortFlags = false` when several persistent flags are
  declared.
- After adding or reordering flags, check `go run . <domain> <cmd> --help` in
  both locales; tests do not assert help order.

### Testing
- Tests are hermetic per `../workflow/AGENTS.md` (Test Discipline); the fake
  HTTP server below is how this repo satisfies that rule.
- `pkg/testutil.NewTestServerAndClient()` spins up an `httptest` server + writes
  a temp client config. Register handlers with `server.Mux.HandleFunc(...)`.
- `internal/commands/main_test.go` sets `LANG=LC_ALL=LC_MESSAGES=en_US.UTF-8`
  so `i18n.T()` returns English and assertions are deterministic. **Don't delete
  it** and don't set conflicting locales in command tests. Packages whose errors
  are translated (`pkg/settings`, `pkg/git`, `pkg/ssh`, `internal/loader`) have
  the same `main_test.go`; add one when a new package starts asserting
  translated text.
- `go test ./internal/i18ncheck` is the i18n gate: catalog completeness (`zh_CN`
  translated, `en_US` mirrored), format-verb parity, extraction of every
  `i18n.T` literal, and an AST scan for unwrapped user-facing strings. Run it
  after any user-visible change.
- Mark new tests `t.Parallel()`.
- Use `github.com/stretchr/testify/assert` (already imported everywhere).
- The whole `commands` package is tested via the `DryccCmd` struct wired to the
  fake server; never hit a real controller in unit tests.

## SDK dependency management (important)

`workflow-cli` depends on `github.com/drycc/controller-sdk-go` by **pseudo-version
commit**. When you change the SDK locally and want to test here:

1. Commit (and usually force-push, since feature commits get amended) the SDK
   change to `controller-sdk-go` first.
2. In workflow-cli: `go get github.com/drycc/controller-sdk-go@<new-sha>`,
   then `go mod vendor`, then `go build ./...`.
3. Commit `go.mod` + `go.sum`. `vendor/` stays untracked (gitignored).

## Build / test / vet commands

```bash
go build ./...                              # compile everything
go vet ./...                                # static checks — run before commit
go test ./...                               # all tests
go test ./internal/commands/... ./pkg/...   # just the layers you touched
go test -run TestAddons -v ./...            # one feature's tests
go test ./internal/i18ncheck                # i18n gate (also in go test ./...)
go run . addons conn --help                 # smoke-test a command's help
LANG=zh_CN.UTF-8 LC_ALL=zh_CN.UTF-8 go run . addons conn --help   # zh check
LANG=zh_CN.UTF-8 LC_ALL=zh_CN.UTF-8 go run . apps list --help    # zh runtime/help check
```

There is no `go generate` step in normal builds. CI (`Makefile`) runs inside a
`go-dev` container and calls `update-translations.sh -g` during `build-binary`.

## Git conventions

- A single feature spans both `controller-sdk-go` and `workflow-cli`. Land it as
  **one commit per repo** with the **same subject** in both. If you iterate on
  the feature after the initial commit, `git commit --amend --no-edit` to fold
  follow-ups into that one commit rather than stacking new ones.
- Force-pushing an amended feature commit to `controller-sdk-go` is expected and
  accepted here — confirm the target branch first (`main`) and use
  `--force-with-lease`.
- Never commit secrets, `vendor/`, or the dev `replace` directive.

## Adding a new domain end-to-end (checklist)

1. **Controller** — confirm the URL + viewset exist in `controller/rootfs/api/`.
2. **SDK** (`controller-sdk-go`): add types in `api/<domain>.go`, functions in
   `<domain>/<domain>.go`, fixtures+tests in `<domain>/<domain>_test.go`.
   `go build && go test ./<domain>/...` there, commit, force-push.
3. **CLI SDK bump**: `go get ...@<sha> && go mod vendor`.
4. **CLI command** (`internal/commands/<domain>.go`): `DryccCmd` methods, load
   settings via `loader.LoadAppSettings`, render output. Wrap every user-visible
   string as you write it: errors, prompts, progress/success messages, table
   headers and detail labels (see i18n above).
5. **CLI parser** (`internal/parser/<domain>.go`): cobra commands, i18n-wrapped
   `Short`/`Long`/flag descriptions, flag wiring, register subcommands in the
   domain's `New<Domain>Command`.
6. **Commander interface** (`internal/commands/commands.go`): add every new
   method signature.
7. **Root** (`cmd/root.go`): `rootCmd.AddCommand(parser.New<Domain>Command(&cmdr))`.
8. **Completion** (`internal/completion/completion.go`): if the command takes a
   `<name>` arg that maps to existing resources, add a `<Domain>Completion`.
9. **Coder** (`pkg/coder/<domain>.go`): only if the command reads/writes TOML
   config files.
10. **i18n**: `bash scripts/update-translations.sh -xkg`; translate every new
    `msgstr ""` in zh_CN; `bash scripts/update-translations.sh -g`; run
    `go test ./internal/i18ncheck`. Then smoke-test `--help`, a success path and
    an error path with `LANG=zh_CN.UTF-8 LC_ALL=zh_CN.UTF-8`. Do not leave English
    fallbacks or edit `en_US`.
11. **Tests**: `internal/commands/<domain>_test.go` (+ `pkg/coder/<domain>_test.go`),
    including the new message/table output; keep the package locale pinned to
    `en_US`.
12. **Verify**: `go vet ./... && go test ./...` before committing; the i18n gate
    is part of `go test ./...`.

## Common mistakes

- Forgetting to add the method to the `Commander` interface (step 6 above).
- Wrapping only help text while leaving runtime output, errors, prompts, table
  headers or detail labels in English.
- Calling `i18n.T` from a package-level `var`/`const` — it loads the locale
  before `main`/`TestMain` and breaks the `en_US` test pinning.
- Leaving new zh_CN `msgstr` entries equal to the English msgid, or translating
  `en_US` instead of `zh_CN` (the gate checks both).
- Changing `%s`/`%w` placeholders while translating, or splitting one message
  into concatenated `i18n.T` fragments (split translations break word order and
  format checks).
- Translating command syntax, flag names, or machine formats such as
  `http_get`, `post_start`, `key=value` and `type=#unit`.
- Leaving the `replace` directive in `go.mod` (breaks CI / other clones).
- Hardcoding `LANG` in a test that conflicts with `main_test.go`.
- Committing `vendor/` (it's gitignored — if `git status` shows vendor files,
  your `.gitignore` is wrong).
- Asserting exact table output strings — the tablewriter pads unpredictably; use
  `assert.Contains`.
- Abbreviating a `Use` name that should be a full word (see Naming).
- Adding a `msgstr` but forgetting `-xkg`/`-g` to rebuild catalogs and the `.mo`.
