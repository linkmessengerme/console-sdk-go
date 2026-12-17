# Examples

Each topic is a small program in `examples/<topic>/main.go`. The documentation shows
the part between the `docs:start main` and `docs:end main` markers, so keep that
part self-explanatory; imports and reading the environment stay outside it.

| Topic | What it shows |
| --- | --- |
| `token` | Get an access token from the key file (private_key_jwt), for curl. Uses no SDK. |
| `otp-send` | Send a one-time code. |
| `login-verify-id-token` | Verify a Login with Link ID token on your backend. |
| `receipts-create-sale` | Send a sale receipt and read it back (beta). |
| `receipts-refund` | Refund part of an issued receipt (beta). |
| `receipts-invoice` | Issue an invoice and mark it paid (beta). |

Environment:

- `LINK_KEY_FILE`: path to the key file downloaded from Link Console (`<client_id>.json`).
- `LINK_SCOPE`: scope for `token` (`otp` by default, `payments` or `receipts`).
- `LINK_API_BASE_URL`: optional API URL override, for example a local mock server.
- `LINK_CLIENT_ID`, `LINK_ID_TOKEN`, `LINK_NONCE`: for `login-verify-id-token`.
- `LINK_RECEIPT_ID`: the receipt to refund, for `receipts-refund`.

Run a topic:

```sh
LINK_KEY_FILE=./<client_id>.json go run ./examples/otp-send
```

Example data is neutral: `+15555550100`, `en`, `example.com`. CI checks every
example with `go vet ./examples/...`.
