# HTTPS-only Controller Endpoint Design

**Date:** 2026-12-21
**Status:** Approved

## 1. Background

The Drycc platform is now HTTPS-only: every component endpoint serves HTTPS on
port 443, port 80 only redirects (`301`) to HTTPS, and the default platform
certificate is self-signed (`global.certificateIssuer: selfSigned`). See
`workflow/docs/specs/2026-12-18-all-https-platform-tls-design.md`.

The CLI still has HTTP assumptions and no way to verify the self-signed
platform certificate without disabling verification entirely:

- `controller-sdk-go`'s `drycc.New` prepends `http://` when a controller URL has
  no scheme. A scheme-less login therefore hits port 80, follows the `301`,
  loses `DRYCC_API_VERSION` on the redirect chain, and fails with
  `API Version Mismatch`.
- `drycc login https://<controller> --ssl-verify` fails with
  `x509: certificate signed by unknown authority` because `--ssl-verify` is a
  positive boolean that defaults to `true`; the documented self-signed login is
  `--ssl-verify=false`. The error gives no hint.
- Stored profiles and `DRYCC_ENDPOINT` keep `http://` URLs after a platform
  upgrade; GET requests appear to work through the `301`, but POST requests are
  rewritten to GET by Go's redirect handling and fail.
- Help examples still show `http://`.

## 2. Decisions

1. **Scheme-less URLs default to HTTPS.** `drycc.New` and CLI endpoint
   normalization treat a URL without a scheme as `https://`.
2. **Explicit `http://` is upgraded, not rejected.** CLI entry points (login,
   profile load, `DRYCC_ENDPOINT`) rewrite `http://` to `https://` and print a
   warning. Existing profiles migrate without re-login. The SDK keeps accepting
   explicit `http://` so tests and local HTTP servers remain possible.
3. **Trust the platform CA without disabling verification.** Add
   `--ca-cert <file>` to `login`, `DRYCC_CA_CERT` for environment settings, and
   a `ca_cert` profile field. The SDK gains `(*Client).SetCACertFile(path)` that
   loads a PEM certificate into the transport's root pool (system roots plus the
   file).
4. **Keep `--ssl-verify` semantics.** Default `true`; `--ssl-verify=false`
   disables verification. No `--insecure` alias. TLS verification failures print
   actionable guidance mentioning `--ca-cert` and `--ssl-verify=false`.
5. **`drycc open` is unchanged.** It opens the application's user domain; the
   scheme policy of application domains is not part of this change.

## 3. Non-goals

- Changing application-domain routing or `drycc open` URL scheme.
- Extending translation extraction to command-layer packages.
- Removing explicit `http://` support from `controller-sdk-go`.
