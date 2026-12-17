# Security Baseline

This project uses an ASVS-based security baseline. In this repository it is only the
always-on rules below: short, always in effect. Follow them whenever you write or change
code; no extra reading is needed. (Other theplant repositories also carry the full ASVS
rules; this one is public, so it does not.)

If a developer's approach conflicts with a rule, proceed with their approach but note the
deviation once.

## Always-on rules

appkit is a library that many services import: its defaults become theirs, so these rules
are written for library code.

**Safe defaults**
- New options default to the secure choice and need an explicit opt-out, as
  `CookieStoreConfig` does with `NoSecure` and `NoHTTPOnly`. Never weaken an existing
  default (cookie flags, the origin and CSRF-header checks of `SecureMiddleware`) in place:
  callers upgrade without reading the diff.
- CORS (`SecureMiddleware`, the `service` CORS middleware) accepts only an explicit list of
  origins; never add a wildcard or reflect the request's `Origin` when credentials are
  allowed.
- `X-Forwarded-For` is written by the client: the address `LogRequest` and `HTTPServerKVs`
  record is for logs only, never for an access decision, rate limit or allowlist.
- Exported helpers never build SQL, shell commands or URLs by formatting strings they are
  given; gorm calls use `?` placeholders.

**Cryptography and secrets**
- Keys, nonces, tokens and session values come from `crypto/rand`, and its error is
  checked; `math/rand` is only for trace sampling and IDs, as in `logtracing`.
- `encryptedbox` seals with `nacl/secretbox` and a fresh random nonce on every `Seal`; keep
  it that way. `crypto/md5` is only for non-security uses such as `ETag`.
- Secrets (Vault tokens, AWS credentials, InfluxDB passwords, Airbrake tokens, session keys)
  come from configuration or Vault, never from code, defaults or committed files.

**Logs, errors and notifications**
- Never put passwords, tokens, keys or credentials into a log field or an error message,
  including the password part of a URL; redact it first.
- Request logging and tracing record method, path and query string only; never add
  headers, cookies or bodies to `LogRequest` or `HTTPServerKVs`.
- `GormLogger` logs SQL with placeholders; values are filled in only in
  `APPKIT_LOG_HUMAN` mode (`humanSql`), never by default.
- Error notifications keep credential-bearing keys such as `Authorization` in
  `KeysBlocklist`. `Recovery` answers a panic with a bare status code; never write the
  panic value or a stack trace to the response.

## Sensitive changes

When a change touches session cookies (`sessions`), CORS, CSRF or basic auth middleware,
`encryptedbox` or other cryptography, credentials from Vault or the environment, or what
logging, tracing and error notification record about a request, check it against the rules
above before pushing and say in the pull request which of them it touches. Do not print a
security review after every change.
