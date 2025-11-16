# user-service

Minimal Go user-service scaffold.

Endpoints
- GET /health — returns 200 {"status":"ok"}
- POST /auth/login — accepts JSON {"username":"...","password":"..."}, returns {"token":"..."}

Run locally

1. Build

```sh
make build
```

2. Run

```sh
PORT=8080 make run
```

Docker

```sh
make docker
```

Notes
- This is a tiny scaffold with a dummy auth handler. Replace with real auth logic and proper token generation/integration.

Environment variables
- `JWKS_URL` — URL to the JWKS JSON (for example: `https://example.com/.well-known/jwks.json`)
- `ISSUER` — expected token issuer (iss claim)
- `AUDIENCE` — expected token audience (aud claim)
- `PORT` — optional, defaults to `8080`

Example:

```sh
export JWKS_URL="https://api.asgardeo.io/t/<org-name>/oauth2/jwks"
export ISSUER="https://api.asgardeo.io/t/<org-name>/"
export AUDIENCE="<your-client-id>"
PORT=8080 make run
```
