# ADR-0004: Authentication port

Status: accepted
Date: 2026-12-30

## Decision

Authentication goes through `internal/auth`:

- `Provider`: identity of a request or session.
- `PasswordProvider`: username and password sign-in.
- `RedirectProvider`: start and callback for redirect flows (OIDC).
- `Chain`: tries providers in order.

The development provider accepts `admin` / `admin@123` only when `ADMINITY_ENV` (or `APP_ENV`) is `dev`, `development` or `local`. The default is production, where the test login is disabled. Login is rate limited (10 per minute per IP). Sessions use the `adminity_session` cookie and the `X-CSRF-Token` header, with a 12 hour lifetime.

Authfly (OIDC) will be added later as a `RedirectProvider`. It is not implemented now. Two-factor sign-in stays a stub until then.

Production does start after `adminity:install`, because CRM is mounted in every mode, but there is no production sign-in until Authfly is connected. The only implemented sign-in provider is the development provider. Production login requests return HTTP 403 with an explicit message, and startup logs a warning. `adminity:make-user` only assigns a panel role and does not enable production sign-in.
