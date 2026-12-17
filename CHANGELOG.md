# Changelog

## 0.5.0 — 2026-12-18

- Added online receipts: `client.Receipts` with `Create`, `Get`, `GetByExternalID`,
  `MarkInvoicePaid` and `CancelInvoice`, using a separate lazily minted `receipts` token.
- `Create` needs an idempotency key (`receipts.WithIdempotencyKey`) or an `ExternalID`; with only
  `ExternalID` the key is `ext-` + first 40 hex of SHA-256(external id) (`receipts.ExternalIDKey`),
  so a retry never creates a duplicate receipt. Neither given is a local `ErrInvalidRequest`.
  Mark-paid and cancel default to `paid-<id>` / `cancel-<id>`.
- Domain refusals are typed: `*receipts.ResultError` matches `receipts.Err*` sentinels
  with `errors.Is` (for example `ErrRecipientNotFound`, `ErrInvoiceClosed`).
- `APIError.Body` keeps the raw response body of non-2xx answers.
- Receipts are in beta: they work once Link enables them for your project.
- `Create` requires `Currency` (ISO 4217, upper case) and `Locale` (BCP 47, for example `en-US`)
  and returns `ErrInvalidRequest` without them, before any request.
- A business refusal (a response with a `result` code) is final and is no longer retried, even
  with HTTP 429 or 503; gateway errors without a result code are still retried with the same key.
- Examples `receipts-create-sale`, `receipts-refund` and `receipts-invoice`.
- New examples in a shared layout: `token`, `otp-send` and `login-verify-id-token`. The README
  no longer describes Mini Apps merchant payments; that API is unchanged.

## 0.4.0 — 2026-10-29

- Added Mini Apps merchant payments: create, read, lookup by merchant reference,
  cancel and record fulfillment, with typed requests, responses and contract enums.
- Added a separate lazily minted `payments` token cache, preserving OTP scope behavior.
- Added lossless ProtoJSON int64 handling, durable operation-ID retries and support
  for gateway ProtoJSON errors alongside the existing OTP error format.
- Added Test merchant examples and contract fixtures covering business refusals,
  token scope isolation, refresh and unchanged retry bodies.

## 0.3.0 — 2026-10-24

- Added standalone `NewLoginClient` and `VerifyIDToken`: Ed25519/JWKS signature,
  issuer/client/azp/time checks and required backend nonce; no private key required.
  Includes subject-bound UserInfo, bounded shared key cache and key rotation.
- Added own-backend integration documentation; JWT validation uses `golang-jwt/jwt/v5`.

- Added `Client.Login.GetUserInfo` and `Client.MiniApps.GetUserInfo` with typed
  profile/phone fields and optional `WithExpectedSubject` session binding.
- UserInfo uses only the per-call user bearer, with no app-token exchange,
  automatic retries, redirects, or user-data caching; bounded JSON and safe errors.
## 0.2.0 — 2026-07-13

- OAuth2 `client_credentials` with Ed25519 `private_key_jwt` replaces HMAC authentication.
- Added optional `Locale` field to `otp.SendRequest` (ISO 639-1: `ru`, `en`, `kk`, `uz`; see `otp.Locale*` constants). When omitted, the gateway auto-detects the locale from the phone country code.
- Added optional `TemplateID` and `Variables` fields to `otp.SendRequest` for selecting a message template and supplying template substitutions.
- Added `TemplateUsed` and `LocaleUsed` fields to `otp.SendResponse`.

## 0.1.0

- Initial Go SDK skeleton.
- Added service-key credentials loading from file and JSON.
- Added HMAC-SHA256 request signing compatible with the Link SDK API.
- Added OTP send client with phone normalization and idempotency support.
- Added typed API, authentication, idempotency, rate limit, and connection errors.
