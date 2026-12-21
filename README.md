# Drycc Client

[![Build Status](https://woodpecker.drycc.cc/api/badges/drycc/workflow-cli/status.svg)](https://woodpecker.drycc.cc/drycc/workflow-cli)
[![Go Report Card](https://goreportcard.com/badge/github.com/drycc/workflow-cli)](https://goreportcard.com/report/github.com/drycc/workflow-cli)
[![codebeat badge](https://codebeat.co/badges/b609cb7f-7b42-4214-8787-09298f553176)](https://codebeat.co/projects/github-com-drycc-workflow-cli-main)
[![codecov](https://codecov.io/gh/drycc/workflow-cli/branch/main/graph/badge.svg)](https://codecov.io/gh/drycc/workflow-cli)

Download Links: https://github.com/drycc/workflow-cli/releases

`drycc` is a command line utility used to interact with the [Drycc](http://drycc.cc) open source PaaS.

Please add any [issues](https://github.com/drycc/workflow-cli/issues) you find with this software to the [Drycc Workflow CLI Project](https://github.com/drycc/workflow-cli).

## Download and run the Drycc install script(not windows):

For example, install v1.0.1 version:

```console
sudo bash < <(curl -fsSL https://github.com/drycc/workflow-cli/releases/download/v1.0.1/install-drycc.sh)
```

After you execute the appropriate command for your system, you'll have a `drycc` binary in the current directory.

Run the following to see the version:

```console
$ ./drycc --version
```

You can then move it anywhere in your path:

```console
$ mv drycc /usr/local/bin
```

### From Scratch on OS X and Linux

To compile the client from scratch, ensure you have Container installed and run

    $ make

### From Scratch on Windows

To compile the client from scratch, open PowerShell and execute the following commands in the source directory.

    $ .\make bootstrap
    $ .\make build

`.\make bootstrap` will fetch all required dependencies, while `.\make build` will compile and install
the client in the current directory.

    $ .\drycc --version

## Usage

Running `drycc help` will give you a up to date list of `drycc` commands.
To learn more about a command run `drycc help <command>`.

### Interactive authentication

Log in with the Controller URL provided by your administrator:

```console
$ drycc login https://drycc.example.com
```

Complete the sign-in in the browser window that opens. The CLI waits for authorization and then saves the session in `~/.drycc/client.json` by default.

Controller URLs always use HTTPS: omitting the scheme defaults to `https://`, and `http://` URLs in existing profiles or `DRYCC_ENDPOINT` are upgraded to `https://` with a warning. On clusters using the default self-signed platform certificate, either trust the platform certificate or disable verification:

```console
# self-signed platform certificate
$ kubectl get secret drycc-tls -o jsonpath='{.data.tls\.crt}' | base64 -d > drycc-ca.crt
$ drycc login https://drycc.example.com --ca-cert drycc-ca.crt

# or accept an unverified connection
$ drycc login https://drycc.example.com --ssl-verify=false
```

From an authenticated workstation, create an additional Controller token with `drycc tokens add ci`. After confirmation, this command also uses browser login. Copy the new token immediately: it is printed only once and cannot be displayed again later.

### CI and other non-interactive environments

The native CLI can authenticate directly from environment variables, so CI authentication does not require a profile or an interactive login:

```console
$ export DRYCC_TOKEN="raw-controller-token"
$ export DRYCC_ENDPOINT="https://drycc.example.com"
$ export DRYCC_WORKSPACE="team-a"
$ drycc apps info --app example-go
```

Set `DRYCC_TOKEN` to the raw Controller token value and `DRYCC_ENDPOINT` to the Controller URL. Both must be set and non-empty when either one is present. Environment settings take precedence over a profile and are not mixed with it. In this mode the native CLI does not read or create a profile, and attempts to save settings fail rather than writing the token to disk.

| Variable | Purpose |
| --- | --- |
| `DRYCC_TOKEN` | Required raw Controller token. |
| `DRYCC_ENDPOINT` | Required Controller URL. |
| `DRYCC_CA_CERT` | Optional path to a PEM CA certificate file used to verify the controller. |
| `DRYCC_WORKSPACE` | Optional default workspace. Commands that already require a workspace read this value in environment mode; use it instead of saving a workspace with `drycc workspaces switch`. |
| `DRYCC_SSL_VERIFY` | Optional boolean for TLS certificate verification; defaults to `true`. |
| `DRYCC_USER` | Optional username used when displaying the current session. |
| `DRYCC_RESPONSE_LIMIT` | Optional integer default for paginated responses; defaults to `100`. |

Commands that operate on an existing application also need an app name. Pass it explicitly with `--app` (or `-a`) in CI, or run from a Git checkout with a Drycc remote from which the CLI can detect it.

## License

see [LICENSE](https://github.com/drycc/workflow-cli/blob/main/LICENSE)

[k8s-home]: http://kubernetes.io
[install-k8s]: http://kubernetes.io/gettingstarted/
[mkdocs]: http://www.mkdocs.org/
[issues]: https://github.com/drycc/workflow/issues
[prs]: https://github.com/drycc/workflow/pulls
[Drycc website]: http://drycc.com/
[blog]: https://blog.drycc.info/blog/
[slack community]: https://github.com/orgs/drycc/discussions
