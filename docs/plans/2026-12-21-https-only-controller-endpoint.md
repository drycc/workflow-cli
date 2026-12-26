# HTTPS-only Controller Endpoint Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make workflow-cli default to HTTPS, migrate explicit HTTP endpoints to HTTPS, and let users trust the platform's self-signed certificate with a CA file instead of disabling verification.

**Architecture:** `controller-sdk-go` defaults scheme-less URLs to HTTPS and gains a PEM CA-file loader on the client transport. `workflow-cli` normalizes controller URLs in `pkg/settings` (used by login, profile load, and environment settings), adds `--ca-cert` / `DRYCC_CA_CERT` / `ca_cert` profile storage, and wraps TLS verification errors with actionable guidance.

**Tech Stack:** Go 1.26+, controller-sdk-go, cobra, testify, i18n (.po/.mo).

**Spec:** `docs/specs/2026-12-21-https-only-controller-endpoint-design.md`

> **Update (v2):** the CLI flag is now `--insecure`; `--ssl-verify` is removed
> entirely. The `--ssl-verify=false` examples below describe the v1 CLI.

## Global Constraints

- Cross-repo change: one commit per repo with the same subject; bump the SDK pseudo-version in `go.mod`, never commit `replace` or `vendor/`.
- Every new user-facing string wrapped in `i18n.T()`; regenerate catalogs with `scripts/update-translations.sh -xkg` and translate zh_CN additions before `-g`.
- Tests are hermetic (httptest fake servers only) and marked `t.Parallel()` where existing style allows.
- Do not change `drycc open` scheme behavior.
- Keep `--ssl-verify` default `true`; no `--insecure` alias.

## Review Focus

- Controller URL edge cases: uppercase `HTTP://`, trailing whitespace, scheme-less host with port, existing `https://` untouched.
- CA file failures: missing file, empty/non-PEM file must return clear errors, not silently fall back to insecure.
- TLS error wrapping must keep `errors.Is/As` working for callers while adding the hint.
- Old profile JSON without `ca_cert` must stay readable; new profiles round-trip `ca_cert`.
- Test server migration to TLS must keep every command test on HTTPS profiles.

---

### Task 1: SDK HTTPS default and CA file support (controller-sdk-go)

**Files:**
- Modify: `controller-sdk-go/drycc.go` (`New`)
- Modify: `controller-sdk-go/http.go` (add `SetCACertFile`)
- Create: `controller-sdk-go/drycc_test.go`
- Create: `controller-sdk-go/tls_test.go`

**Interfaces:**
- Produces: `drycc.New(verifySSL bool, controllerURL, token string) (*Client, error)` defaults missing scheme to `https://`; explicit `http://`/`https://` preserved.
- Produces: `func (c *Client) SetCACertFile(path string) error` loads PEM certs into a root pool containing system roots plus the file, replacing the transport TLS config's `RootCAs`; errors on unreadable file, no valid PEM certs, or non-`*http.Transport`.

- [ ] **Step 1: Write failing tests**

`drycc_test.go`: `TestNewDefaultsSchemeToHTTPS` asserts `New(true, "drycc.example.com", "")` yields `https://drycc.example.com`; asserts explicit `http://` and `https://` unchanged.
`tls_test.go`: `TestSetCACertFileTrustsSelfSignedServer` starts `httptest.NewTLSServer`, writes `server.Certificate().Raw` as PEM to a temp file, creates `New(true, server.URL, "")`, calls `SetCACertFile(path)`, asserts a request succeeds; also asserts request fails before `SetCACertFile`; asserts `SetCACertFile` errors for missing path and a non-PEM file.

- [ ] **Step 2: Run tests and watch them fail**

Run: `cd ../controller-sdk-go && go test ./... -run 'TestNewDefaultsSchemeToHTTPS|TestSetCACertFile' -v`
Expected: compile error (`SetCACertFile` undefined) / scheme assertion failure.

- [ ] **Step 3: Implement**

Change `New` prefix default from `http://` to `https://`. Add `SetCACertFile` in `http.go` using `os.ReadFile`, `x509.SystemCertPool` (fallback `x509.NewCertPool`), `AppendCertsFromPEM`.

- [ ] **Step 4: Run tests**

Run: `cd ../controller-sdk-go && go test ./...`
Expected: PASS.

---

### Task 2: CLI endpoint normalization and CA settings (workflow-cli)

**Files:**
- Create: `pkg/settings/normalize.go`, `pkg/settings/normalize_test.go`
- Modify: `pkg/settings/settings.go` (`settingsFile.CACert`, `Settings.CACert`, `Load`, `loadEnvironment`, `Save`)
- Modify: `pkg/settings/settings_test.go`
- Modify: `pkg/testutil/testutil.go` (TLS test server)

**Interfaces:**
- Consumes: `drycc.Client.SetCACertFile(path string) error`.
- Produces: `func NormalizeControllerURL(raw string) (string, bool)` — trims space; scheme-less → `https://` with `upgraded=false`; `http://` (case-insensitive) → `https://` with `upgraded=true`; other schemes/`https://` unchanged.
- Produces: `settings.Settings.CACert string`; profile JSON key `ca_cert`; env `DRYCC_CA_CERT`.
- `pkg/testutil.NewTestServer` uses `httptest.NewTLSServer`; `NewTestServerAndClient` keeps `drycc.New(false, server.Server.URL, "")`.

- [ ] **Step 1: Write failing tests**

`normalize_test.go`: table test for scheme-less, explicit http (upgraded=true), https (upgraded=false), `HTTP://` uppercase, surrounding whitespace, host:port without scheme.
`settings_test.go`: update existing `http://` expectations to normalized `https://`; add `TestLoadUpgradesHTTPController`; add `TestLoadEnvironmentCA Cert` (`DRYCC_CA_CERT` set, invalid path errors) and `TestCACertProfileRoundTrip` (`ca_cert` saved/loaded, `Settings.CACert` preserved).

- [ ] **Step 2: Run tests and watch them fail**

Run: `go test ./pkg/settings/...`
Expected: failures for undefined `NormalizeControllerURL`, missing `CACert`, wrong http expectations.

- [ ] **Step 3: Implement**

Add `normalize.go`; in `Load`/`loadEnvironment` normalize endpoint, warn on stderr via `fmt.Fprintf(os.Stderr, ...)` when upgraded; if CA path set call `client.SetCACertFile`; store/emit `ca_cert` in `Save`; switch testutil to TLS server.

- [ ] **Step 4: Run tests**

Run: `go test ./pkg/settings/... ./pkg/testutil/... ./internal/...`
Expected: PASS (command tests run against TLS test servers).

---

### Task 3: Login CA flag, normalization warning, TLS guidance

**Files:**
- Modify: `internal/commands/auth.go` (`Login(controller string, sslVerify bool, caCert string) error`)
- Modify: `internal/commands/commands.go` (`Commander.Login` signature)
- Modify: `internal/commands/auth_test.go`
- Modify: `internal/parser/auth.go` (add `--ca-cert` flag, https example)
- Modify: `internal/parser/auth_test.go`
- Modify: `internal/parser/shortcuts.go` (https example)

**Interfaces:**
- Consumes: `settings.NormalizeControllerURL`, `drycc.Client.SetCACertFile`.
- Produces: `Login` normalizes controller (prints warning via `d.PrintErrf` when upgraded), configures CA file when non-empty, wraps TLS verification failures (`*tls.CertificateVerificationError`, `x509.UnknownAuthorityError`) with hint mentioning `--ca-cert` and `--ssl-verify=false`, saves `CACert` in settings.
- Parser flag: `--ca-cert` string with i18n description, passed to `Login`.

- [ ] **Step 1: Write failing tests**

`auth_test.go`: update existing `Login` calls to three args; add `TestLoginTLSFailureHint` (TLS test server with `sslVerify=true` → error contains `--ca-cert` and `--ssl-verify=false`); add `TestLoginWithCACert` (write TLS server cert PEM, `Login(server.URL, true, certPath)` succeeds and saved profile contains `ca_cert`); add `TestLoginUpgradesHTTPController` if test server supports scheme rewrite check (assert `NormalizeControllerURL` integration via warning output).
`parser/auth_test.go`: assert `--ca-cert` flag exists and example uses `https://`.

- [ ] **Step 2: Run tests and watch them fail**

Run: `go test ./internal/commands/... ./internal/parser/... -run 'TestLogin|TestAuthLogin'`
Expected: compile error on Login arity / missing flag.

- [ ] **Step 3: Implement**

Update `Login`, interface, parser flag + example, shortcuts example, error wrapping.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/commands/... ./internal/parser/...`
Expected: PASS.

---

### Task 4: Docs and i18n

**Files:**
- Modify: `README.md` (document `--ca-cert`, `DRYCC_CA_CERT`, self-signed login, HTTP upgrade)
- Modify: `pkg/i18n/translations/drycc/en_US/LC_MESSAGES/cli.po`, `zh_CN/.../cli.po`, generated `.mo` files.

- [ ] **Step 1: Run extraction and translation**

Run: `bash scripts/update-translations.sh -xkg`; translate new parser msgids in zh_CN `cli.po`; run `bash scripts/update-translations.sh -g`.
Expected: `.po`/`.mo` updated, no untranslated new parser strings in zh_CN.

---

### Task 5: Cross-repo commit, SDK bump, verification

**Files:**
- Modify: `go.mod`, `go.sum` (SDK pseudo-version bump), `vendor/` regenerated but untracked.

- [ ] **Step 1: Commit and push SDK**

Commit controller-sdk-go with subject `feat(tls): default to https and support custom CA certificates`; push to `main` with `--force-with-lease` if amending.

- [ ] **Step 2: Bump workflow-cli dependency**

Run: `go get github.com/drycc/controller-sdk-go@<sha> && go mod vendor && go build ./...`
Ensure no `replace` remains.

- [ ] **Step 3: Full verification**

Run: `go vet ./... && go test ./...` in both repos; build binary and test on `root@server-7-8`:
- `drycc login https://drycc.192.168.254.0.ip.drycc.dev --ssl-verify=false`
- scheme-less login
- `--ca-cert` with downloaded `drycc-tls` cert
- old `http://` profile upgraded with warning.

- [ ] **Step 4: Commit workflow-cli**

Single commit with same subject; include `deny`/docs/i18n/tests.
