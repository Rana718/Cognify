# StudySprout

> **Block-based collaborative workspace that turns your notes into knowledge.**  
> Write, organize, collaborate in real time, auto-generate AI flashcards, visualize concept graphs, and extract knowledge from PDFs — all in one place.

---

## What is StudySprout?

StudySprout is a full-stack productivity and learning platform built for students and knowledge workers. It combines a rich block-based document editor with AI-powered study tools so the notes you write actively help you learn — not just sit on a page.

The platform is split into two independently deployable services:

| | Stack | Responsibility |
|---|---|---|
| `server/` | Go 1.26 · Fiber v3 · MongoDB · Redis | REST API, auth, WebSocket, background workers |
| `ui/` | Next.js 16 · React 19 · Tailwind v4 | Frontend SPA |

---

## Features

### Workspace & Editor
- **Block-based editor** powered by BlockNote — headings, lists, code blocks, embeds
- **Workspaces → Folders → Files** hierarchy with emoji logos and cover images
- Drag-and-drop block reordering, slash-command menu
- File-level activity log and breadcrumb navigation

### Real-time Collaboration
- Native WebSocket hub (no Socket.IO) — presence indicators, live cursors, user avatars
- Yjs CRDT document sync (`ygo` — pure-Go, byte-compatible with `yjs@13.6`) for conflict-free concurrent editing
- Block-level optimistic locking to prevent edit collisions
- Workspace member management, invitation system, in-app notifications

### AI Study Tools
- **Flashcard generation** via Gemini — question-answer, MCQ, fill-in-the-blank
- Spaced-repetition review scheduler (SM-2 algorithm)
- Mastery tracking per card and per document
- **PDF import** — Python extractor (pdfplumber / PyMuPDF) shells out from the Go worker, chunks pages, and creates blocks automatically
- **Term index** — background worker extracts and indexes key concepts from documents
- **Research graph** — visualizes concept connections across your workspace
- **Document prerequisites** — detects what you need to know before studying a file

### Auth & Security
- Email/password sign-up with verification code
- OAuth — GitHub and Google
- HS256 JWT issued as both `httpOnly` cookie and bearer token
- Forgot password / reset password email flow via Brevo SMTP
- Cookie-based session, accepted from header, cookie, or `?token=` (WebSocket handshake)

### Infrastructure
- **asynq** (Redis) background job queue for PDF processing and term indexing
- Cloudinary image storage for workspace logos and banners
- Structured JSON logging with `log/slog`
- Graceful shutdown with 15-second drain timeout

---

## Project Structure

```
.
├── server/                         Go backend
│   ├── cmd/
│   │   ├── api/                    HTTP + WebSocket server entry point
│   │   ├── worker/                 asynq consumer (PDF, term index)
│   │   └── dbinspect/              MongoDB collection inspector
│   └── internal/
│       ├── config/                 Env loading + validation
│       ├── database/               MongoDB client + index management
│       ├── model/                  BSON structs (User, Workspace, File, Flashcard…)
│       ├── dto/                    Request/response payload types
│       ├── repository/             Generic Base[T] + per-collection repos
│       ├── service/                Business logic layer
│       ├── handler/                Fiber HTTP handlers
│       ├── routes/                 Route registration
│       ├── middleware/             Auth, CORS, recover, logging
│       ├── ws/                     WebSocket hub, rooms, presence, locks
│       ├── worker/                 Task definitions + asynq handlers
│       └── pkg/                    response · apperr · token · hash · validate
│                                   cloudinary · mailer · gemini · ydoc
│                                   intelligence · flashcard · pdf
│
├── ui/                             Next.js frontend
│   └── src/
│       ├── app/                    Next.js app router pages
│       ├── components/             UI components (editor, sidebar, flashcard, …)
│       ├── hooks/                  Data-fetching and domain hooks
│       ├── services/               Axios API service layer
│       ├── store/                  Redux Toolkit slices + selectors
│       ├── lib/                    Auth provider, WebSocket client, API client
│       └── landing/                Marketing landing page + sections
│
└── Taskfile.yml                    Dev task runner
```

Layering is strict: `handler → service → repository → model`. Handlers never touch MongoDB; repositories never import Fiber.

---

## Getting Started

### Prerequisites

- Go 1.26+
- Node.js 20+ with [Bun](https://bun.sh)
- MongoDB (local or Atlas)
- Redis (local or managed)
- Python 3.10+ with pip (for PDF import)

### Backend

```bash
cd server
cp .env.example .env
# Fill in MONGO_URL and JWT_SECRET at minimum
go run ./cmd/api        # API server on :8080
go run ./cmd/worker     # Background worker (requires REDIS_URL)
```

### Frontend

```bash
cd ui
cp .env.example .env.local
bun install
bun run dev             # Dev server on :3000
```

### PDF Import (optional)

The Go worker shells out to a Python extractor:

```bash
cd server
python3 -m venv venv
./venv/bin/pip install -r requirements.txt
PYTHON_BIN=./venv/bin/python3 go run ./cmd/worker
```

### Hot Reload (recommended)

Uses [air](https://github.com/air-verse/air) + [Task](https://taskfile.dev):

```bash
task server    # Go API with hot reload
task worker    # Worker with hot reload
task ui        # Next.js dev server
task dev       # All three in a Zellij split layout
```

---

## Environment Variables

### Server (`server/.env`)

| Variable | Required | Default | Description |
|---|---|---|---|
| `MONGO_URL` | ✅ | — | MongoDB connection string |
| `JWT_SECRET` | ✅ | — | HS256 signing key |
| `PORT` | | `8080` | HTTP listen port |
| `APP_URL` | | `http://localhost:3000` | Frontend origin (used for CORS) |
| `API_URL` | | `http://localhost:8080` | Backend public URL |
| `REDIS_URL` | | `redis://localhost:6379` | Redis for asynq queue |
| `GEMINI_API_KEY` | | — | Google Gemini for flashcard AI |
| `GEMINI_MODEL` | | `gemini-2.5-flash` | Model name |
| `CLOUDINARY_*` | | — | Image storage credentials |
| `BREVO_SMTP_USER/PASS` | | — | Transactional email |
| `GITHUB_ID/SECRET` | | — | GitHub OAuth |
| `GOOGLE_ID/SECRET` | | — | Google OAuth |
| `COOKIE_SECURE` | | `false` | Set `true` in production (HTTPS) |
| `FLASHCARD_USE_MOCK` | | `false` | Skip Gemini, return mock cards |
| `PYTHON_BIN` | | `python3` | Python interpreter for PDF worker |

### Frontend (`ui/.env.local`)

| Variable | Description |
|---|---|
| `NEXT_PUBLIC_API_URL` | Go backend base URL (`http://localhost:8080`) |
| `NEXT_PUBLIC_REALTIME_URL` | WebSocket server URL (`http://localhost:8080`) |
| `NEXT_PUBLIC_SESSION_COOKIE` | Cookie name (`ss_session`) |

---

## API Overview

Every response uses a consistent envelope:

```json
{
  "statusCode": 200,
  "message": "ok",
  "data": {},
  "success": true
}
```

### Auth
| Method | Path | Description |
|---|---|---|
| POST | `/api/sign-up` | Register with email + username |
| POST | `/api/verify-code` | Verify email with OTP |
| POST | `/api/auth/login` | Login, returns JWT + cookie |
| POST | `/api/auth/logout` | Clear session |
| GET | `/api/auth/session` | Get current user from token |
| GET | `/api/auth/oauth/:provider` | Start OAuth (github / google) |
| POST | `/api/forgot-password` | Send reset email |
| POST | `/api/reset-password` | Submit new password |

### Workspace / Folder / File
| Method | Path | Description |
|---|---|---|
| GET/POST | `/api/workspace` | List / create workspaces |
| GET/POST/DELETE | `/api/workspace/:id` | Get / update / delete |
| GET/POST | `/api/folder` | List / create folders |
| GET/POST/DELETE | `/api/folder/:id` | Get / update / delete |
| GET/POST | `/api/file` | List / create files |
| GET/POST/DELETE | `/api/file/:id` | Get / update / delete |
| POST/PATCH/DELETE | `/api/file/:id/blocks` | Block-level CRUD |

### Flashcards
| Method | Path | Description |
|---|---|---|
| POST | `/api/flashcard-set` | AI-generate a set for a resource |
| GET | `/api/flashcard-set/:setId` | Get set with cards |
| POST | `/api/flashcard-review` | Submit a review session |
| POST | `/api/flashcard-progress/rate` | Rate a single card (SM-2) |
| POST | `/api/reset-flashcard` | Reset progress |

### Collaboration
| Method | Path | Description |
|---|---|---|
| GET/POST/DELETE | `/api/workspace/:id/members` | Manage members |
| POST | `/api/workspace/invitations` | Send invite |
| PATCH | `/api/workspace/invitations/:id` | Accept / decline |
| GET | `/api/notifications` | Fetch notifications |
| GET | `/api/search` | Full-text search across workspace |

### WebSocket

Connect to `ws://localhost:8080/ws?token=<jwt>`.

Control frames are JSON: `{ "event": "...", "data": {}, "ackId": "..." }`

Yjs document updates are binary with a small header:
```
0x01 | uint16 name-length | name-bytes | yjs-update-payload
```

---

## Tech Stack

**Backend**
- [Go 1.26](https://go.dev) + [Fiber v3](https://gofiber.io)
- [MongoDB](https://mongodb.com) via `go.mongodb.org/mongo-driver/v2`
- [Redis](https://redis.io) + [asynq](https://github.com/hibiken/asynq) for background jobs
- [ygo](https://github.com/reearth/ygo) — pure-Go Yjs CRDT port
- [golang-jwt/jwt v5](https://github.com/golang-jwt/jwt) for HS256 tokens
- Gemini API for AI flashcard generation
- Cloudinary for media storage
- Brevo SMTP for transactional email

**Frontend**
- [Next.js 16](https://nextjs.org) + [React 19](https://react.dev)
- [Tailwind CSS v4](https://tailwindcss.com)
- [BlockNote](https://blocknote.dev) — block-based rich text editor
- [Redux Toolkit](https://redux-toolkit.js.org) for global state
- [Yjs](https://yjs.dev) + y-protocols for CRDT sync on the client
- [Framer Motion](https://framer.motion.com) for animations
- [Radix UI](https://radix-ui.com) primitives
- [Bun](https://bun.sh) as package manager + runtime

---

## Verification

```bash
# Backend
cd server
go build ./...
go vet ./...
go test ./internal/...
go run ./cmd/dbinspect   # Verify MongoDB collections decode correctly

# Frontend
cd ui
bunx tsc --noEmit
bun run build
```

---

## License

MIT
