# StudySprout — Go backend + Next.js frontend

The original Next.js monolith (`temp/`) is split into two deployables:

| | | |
|---|---|---|
| `server/` | Go 1.26 + Fiber v3 | REST API, auth, WebSocket realtime, background workers |
| `ui/` | Next.js 16 + React 19 + Tailwind v4 | Frontend only |

## Layout

```
server/
├── cmd/
│   ├── api/          HTTP + WebSocket server
│   ├── worker/       asynq consumers (term index, PDF)
│   └── dbinspect/    database inspection utility
├── internal/
│   ├── config/       env loading + validation
│   ├── database/     mongo client + index management
│   ├── model/        16 bson structs
│   ├── dto/          request payloads
│   ├── repository/   mongo access (generic Base[T] + per-collection)
│   ├── service/      business logic
│   ├── handler/      fiber handlers
│   ├── routes/       route registration
│   ├── middleware/   auth, cors, recover, logging
│   ├── ws/           websocket hub, rooms, presence, locks
│   ├── worker/       task definitions + handlers
│   └── pkg/          response, apperr, token, hash, validate,
│                     cloudinary, mailer, gemini, ydoc,
│                     intelligence, flashcard, pdf
└── scripts/          pdf_extractor.py (pdfplumber/PyMuPDF)
```

Layering is strict: `handler → service → repository → model`. Handlers never
touch Mongo; repositories never import Fiber.

## Running

### Backend

```bash
cd server
cp .env.example .env      # fill in MONGO_URL and JWT_SECRET
go run ./cmd/api          # :8080
go run ./cmd/worker       # requires REDIS_URL
```

### Frontend

```bash
cd ui
cp .env.example .env.local
bun install
bun run dev               # :3000
```

### PDF import

The Go worker shells out to the original Python extractor:

```bash
cd server
python3 -m venv venv && ./venv/bin/pip install -r requirements.txt
PYTHON_BIN=./venv/bin/python3 go run ./cmd/worker
```

## API contract

Every response uses the same envelope the original Next.js API returned, so the
frontend service layer needed only a base-URL change:

```json
{ "statusCode": 200, "message": "...", "data": {}, "success": true }
```

Route paths are unchanged (`/api/workspace`, `/api/file/:fileId/blocks`, …).

## Auth

Go owns authentication and issues HS256 JWTs, returned both as an httpOnly
cookie (`ss_session`) and a bearer token. `next-auth` is gone. The token is
accepted from the `Authorization` header, the cookie, or `?token=` (the
WebSocket handshake, since browsers cannot set headers on `WebSocket`).

## Realtime

A native WebSocket hub at `/ws` replaces Socket.IO. Control frames are JSON
(`{event, data, ackId}`); Yjs document updates are binary with a small header
(`0x01 | uint16 name length | name | payload`). Event names are unchanged, so
the frontend's Redux wiring maps one-to-one.

Yjs documents are handled with `github.com/reearth/ygo`, a pure-Go port that is
byte-compatible with `yjs@13.6.30`. Block extraction reads the fragment as XML
and parses it with `encoding/xml`, mirroring what the original sync worker did.

## Verification

```bash
cd server && go build ./... && go vet ./... && go test ./internal/...
cd ui && bunx tsc --noEmit && bun run build
```

`go run ./cmd/dbinspect` prints collection counts and verifies that existing
documents decode against the Go structs.
