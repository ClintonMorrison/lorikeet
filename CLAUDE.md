# Lorikeet

Password manager web app: Go API server (standard library only, no third-party modules) and a React single-page app. Data is stored as encrypted files on disk; there is no database.

## Layout

- `cmd/server`, `cmd/backup`, `cmd/restore`: entry points
- `internal/server/controller`: HTTP handlers for `/api/document` and `/api/session`
- `internal/server/service`: business logic, per-user locking
- `internal/server/repository`: reads and writes user files under `data/v2/<username>/`
- `internal/server/{session,lockout}`: in-memory tables, lost on restart
- `internal/utils/encryption.go`: server-side AES-GCM, hashing, salts
- `ui/src/services`: API client, auth and client-side encryption (`EncryptionService.jsx`)
- `ui/src/pages`, `ui/src/components`: UI (mostly class components)

## Commands

Server, from the repo root (port 8080):

```sh
LORIKEET_RECAPTCHA_SECRET=x LORIKEET_LOCAL_DEV=1 go run cmd/server/main.go
go vet ./... && go test ./...
```

`LORIKEET_RECAPTCHA_SECRET` is required. `LORIKEET_LOCAL_DEV=1` bypasses reCAPTCHA, drops the `Secure` cookie flag and allows CORS from `localhost:3000`. Never set it in production.

Frontend, from `ui/` (port 3000, Node version in `.nvmrc`):

```sh
npm ci
npm start
npm run build
CI=true npm test
```

`build.sh` builds the UI and Docker image **and pushes the image to the registry**. Don't run it just to check a build. The release version is in `version.sh`.

## How encryption works

1. The browser derives two tokens from the username and password: a client token (uses the client salt, never sent to the server) and a server token (sent at login).
2. The browser encrypts the document with the client token (`crypto-js` AES).
3. The server encrypts it again with AES-GCM, using a key derived from the server token and server salt. The document's filename is derived the same way, so finding the file is the password check.

## Security rules

- Existing vaults must stay decryptable. Changing key derivation, peppers, salts, ciphers, username normalization or file naming needs a versioned migration (see `storageVersion` and `clientEncryptVersion` in the user metadata).
- The client salt is raw random bytes sent as a JSON string, so invalid UTF-8 becomes U+FFFD and the client derives its key from that altered value. Changing how it is encoded, including through a JSON library change, locks users out.
- Never send the plaintext password, client token or decrypted document to the server, and never log tokens or credentials.
- Use `crypto/rand` (Go) and `crypto.getRandomValues` (browser) for anything secret, not `math/rand` or `Math.random`.
- Avoid adding dependencies. Keep the Go server standard library only.

## Checking dependencies

- Go: `govulncheck ./...`. Findings come from the Go toolchain itself, so fix them by bumping the version in both `go.mod` and `Dockerfile`.
- npm: `npm audit` in `ui/`. Don't run `npm audit fix --force`; it breaks `react-scripts`.
- Keep `sass` on 1.x. Materialize's styles don't compile with Sass 2, and installing it only hides this: npm keeps a second 1.x copy for `react-scripts`.
- Change npm packages with the Node version in `.nvmrc`. A newer npm can write a lockfile that `npm ci` rejects.
- Don't load scripts from CDNs: anything running in the page can read decrypted passwords. Install them with npm and bundle them. reCAPTCHA is the one exception.
