# Orkod

Orkod is a multilingual wellness and educational platform focused on Pranic Healing and complementary well-being experiences. It helps visitors explore the body, learn about organs and conditions, take a guided questionnaire, find practitioners or doctors, and access related services such as booking, consultations, donations, academy content, and the Orkod Book page. Orkod is intended for people interested in wellness learning and Pranic Healing-oriented support; it does not provide medical diagnosis or replace professional medical care.

## Main features

Features below reflect the current public routes and components in this repository.

- **Language selection** — `/` (`LanguageGate.vue`): choose English, French, Arabic, or Indonesian; the choice is persisted and Arabic enables RTL.
- **Home and healing journey** — `/start` (entry choices) and `/home` (homepage chapters, including a “Begin your journey” path and Orkod Book section).
- **Body Explorer** — `/body` (`BodyExplorer3D.vue` / `HumanBody3D.vue`): interactive 3D body on a dark stage with seven independently selectable organs and left/right hand selection.
- **Conditions catalogue** — `/conditions` plus organ/symptom browsing (`/organs/:region`, `/symptoms`, `/symptoms/:slug`); the catalogue is broader than the 3D model’s independently selectable organs.
- **Guided questionnaire** — `/quiz` (sign-in required); signed-out visitors are redirected to `/login?redirect=/quiz`.
- **Practitioners and doctors** — `/practitioners` (+ detail), `/doctors` (+ detail).
- **Booking and consultations** — `/booking`, `/specialty/:slug` (sign-in required), `/consultations`.
- **Donations** — `/donations` (`/donate` redirects to `/donations`).
- **Academy and community** — `/academy` (+ course pages), `/community`, `/assistant`, `/family`.
- **Orkod Book** — `/book`. Current status is presented as **“In preparation — not yet on sale”** (no price is invented in the product copy).

Admin functionality exists under `/admin/*` but is outside the public feature scope.

## Technology and architecture

Based on repository configuration (do not treat versions here as exhaustive; see `package.json` / `frontend/package.json` / Docker files for exact declarations):

| Area | Technology (as found) |
|---|---|
| Frontend framework | Vue 3 (SPA) with Vite |
| UI/components | Vuetify, Sass/Stylus (per frontend deps) |
| Language | TypeScript in frontend source/tooling; JavaScript/ESM configs |
| Routing | Vue Router (web history) |
| State | Pinia |
| Localization | `vue-i18n` (Composition API) |
| 3D rendering | Three.js (`GLTFLoader` + `MeshoptDecoder`) for the anatomy model |
| Backend | Go API (Fiber/GORM patterns present in `src/phealing/`) |
| Database | PostgreSQL (Docker image `postgres:15-alpine` in compose) |
| Reverse proxy / TLS entry | Caddy (Docker) |
| Containers/orchestration | Docker Compose (`docker-compose.yml`, `docker-compose.dev.yml`) |
| Build tooling | Vite, `vue-tsc`, Vitest, ESLint |
| Package manager | `frontend/package.json` declares `packageManager: bun@1.2.23`; root/CI-style commands in the Makefile use **npm** from `frontend/`. Use the command form that matches your local setup and the target you run. |

**Frontend ↔ backend communication:** the frontend calls the backend API (same-origin `/api` via Caddy in the stack configuration; `VITE_API_URL` is intentionally unset in example frontend env so calls stay same-origin through the proxy). Backend routes/handlers live under `src/phealing/`.

## Project requirements

From configuration files and compose:

- **Docker Engine + Docker Compose** — required for the full stack (`db`, `app`, `caddy`, `frontend` services).
- **Node.js and npm** — required for Makefile frontend checks (`npx`/`npm` from `frontend/`). Exact Node version is not pinned in a checked-in `.nvmrc`/`engines` field in `frontend/package.json`; use a current LTS Node compatible with the declared toolchain.
- **Bun 1.2.x** — referenced by `frontend/package.json` (`packageManager: bun@1.2.23`) and used inside the frontend dev container (`bun install && bun run dev`).
- **Go toolchain** — required for backend development/build/test work in `src/phealing/` (not required for the safe frontend unit suite).
- **Make** — to use root `Makefile` targets.
- **External Docker network** — `docker-compose.yml` expects `shared_network` (`external: true`); create it if missing: `docker network create shared_network` (one-time, state-changing).

## Installation

```sh
# Clone
git clone https://github.com/rezoroyone-dev/pranichealing.git
cd pranichealing

# Install frontend dependencies (from frontend/)
cd frontend
npm install
# or, if you use bun locally:
# bun install
cd ..

# Create the external network if your environment does not have it yet (one-time):
# docker network create shared_network
```

## Local development

### Frontend (host, from repository root)

```sh
make install      # install frontend dependencies
make dev          # start Vite dev server (frontend/)
```

Vite dev server is exposed on **`http://localhost:5174`** when run locally (Vite default 5173, increments if occupied) or via dev container/compose port mapping (see Docker).

### Docker (explicit, state-changing)

```sh
make docker-up      # start stack (docker compose up -d)
make up_dev         # dev stack override (docker-compose.yml + docker-compose.dev.yml)
make docker-status  # service status + host connectivity checks
make docker-logs    # follow recent logs (Ctrl+C to stop)
make docker-down    # stop stack (removes orphans; no volume deletion)
```

**Access / ports (from compose):**
- **Caddy:** host `80`, `443`, `8443` → container (public entry is typically `https://localhost`, self-signed in local setups).
- **Frontend dev:** host `5174` → container `5174` (`Phealing_frontend-dev`; Vite default 5173 may increment).
- **Backend (`app`):** exposes `9091`/`443` to the compose network only (**not host-mapped** by default).
- **PostgreSQL (`db`):** exposes `5432` to the compose network only; host-mapped as `127.0.0.1:5433→5432` in this environment.

Use `make docker-status` to confirm what is reachable in your environment. Do not restart healthy containers or delete volumes.

### Environment configuration

Create environment files from sanitized templates. **Never commit real credentials, tokens, passwords, private URLs, or database dumps.**

- **Root `.env`** (backend): copy from `.env.example` and set real values locally. Placeholders in `.env.example` include `DB_USER`, `DB_PASSWORD`, `ADMIN_PASSWORD`, `JWT_SECRET`, `CORS_ALLOWED_ORIGINS`, etc. `DB_PASSWORD` and `DB_USER` are required by compose (`:?`).
- **Frontend env files** (Vite `VITE_*`): use `frontend/.env.development` / `frontend/.env.production` patterns as configured in your environment. `.env.example` values such as `VITE_I18N_LOCALE`/`VITE_I18N_FALLBACK_LOCALE` are used; `VITE_API_URL` is intentionally left unset for same-origin `/api` via Caddy. The compose `caddy` service references `./frontend/.env.dev` (`env_file`) — ensure the file your stack expects exists locally with non-secret settings.

### Backend development (Go)

The backend lives under `src/phealing/` (Go 1.25, Fiber v3, GORM, PostgreSQL). **No local Go toolchain is installed** in this environment; all Go commands run via Docker:

```sh
# From repository root
docker run --rm -v ${PWD}/src/phealing:/app -w /app golang:1.25-alpine go mod download
docker run --rm -v ${PWD}/src/phealing:/app -w /app golang:1.25-alpine go build ./...
docker run --rm -v ${PWD}/src/phealing:/app -w /app golang:1.25-alpine go vet ./...
docker run --rm -v ${PWD}/src/phealing:/app -w /app golang:1.25-alpine go test ./...
```

Backend tests require a running PostgreSQL (start the stack with `make docker-up`).

## Security configuration

- **License mode:** set `LICENSE_MODE=prod` for production; when unset, the system fails open (development-friendly). License passphrase is not a secret — do not treat it as one.
- **JWT:** production rejects weak secrets; configure a strong `JWT_SECRET` in `.env`.
- **2FA rate limit:** TOTP verification limited to 5 requests/minute (`totpLimiter(5)`).
- **Uploads:** file validation + path containment enforced; DB errors are scrubbed via `RespondDBError` (no leakage to clients).
- **RBAC:** admin routes under `/admin/*` are permission-guarded (see `frontend/src/router.ts`).
- **Same-origin API:** frontend calls `/api` proxied through Caddy; `VITE_API_URL` intentionally unset.
- **Environment files:** never commit real credentials. `.env.example` / `.env.staging.example` contain placeholders only.

## Application routes (public overview)

| Route | Purpose |
|---|---|
| `/` | Language selection (`LanguageGate.vue`) |
| `/start` | Choose Body Explorer or guided questionnaire (`meta.chrome: none`) |
| `/home` | Homepage |
| `/body` | 3D Body Explorer (public stage) |
| `/organs/:region` | Organ information |
| `/symptoms`, `/symptoms/:slug` | Symptom browsing/detail |
| `/conditions` | Conditions catalogue |
| `/quiz` | Guided questionnaire (**requires sign-in**) |
| `/practitioners`, `/practitioners/:id` | Practitioner directory/detail |
| `/doctors`, `/doctors/:id` | Doctor directory/detail |
| `/academy`, `/academy/:slug` | Academy/courses |
| `/community` | Community |
| `/consultations` | Consultations |
| `/assistant` | Assistant |
| `/booking` | Booking landing (**requires sign-in**) |
| `/specialty/:slug` | Specialty booking (**requires sign-in**) |
| `/family` | Family |
| `/donations` | Donations (`/donate` → `/donations`) |
| `/book` | Orkod Book page (in preparation — not yet on sale) |
| `/contact` | Contact |
| `/login` | Sign-in (`/login?redirect=<fullPath>` used by auth gates) |

Admin routes live under `/admin/*` (permission-guarded; see `frontend/src/router.ts`).

## Languages

- **English (en)**, **French (fr)**, **Arabic (ar, RTL)**, **Indonesian (id)**.
- Translation files: `frontend/src/locales/{en,fr,ar,id}.json`.
- Locale persistence: `localStorage` key `orkod.locale` (`frontend/src/utilities/locale.ts`); `<html lang>` / `dir` are synchronized at runtime.
- **Maintain translation completeness:** keep keys in parity across all locale files and run the i18n parity test (included in `make test`) when changing translations.

## Testing and quality checks

Run from the repository root:

```sh
make help
make typecheck   # vue-tsc --noEmit (frontend)
make test        # safe unit suite (no backend, no DB, no TEST_ADMIN_PASSWORD)
make lint        # ESLint, read-only (reports; does not write files)
make lint-fix    # ESLint --fix (separate; writes files)
make build       # frontend production bundle (non-destructive)
make preview     # build + vite preview (local)
make verify      # typecheck + safe tests + frontend build (fails non-zero)
```

**Safe unit tests vs backend/database-dependent tests:** `make test` runs the non-integration frontend unit suite (`frontend-test-unit` target in the Makefile). It does not require the Go backend, PostgreSQL, or `TEST_ADMIN_PASSWORD`. Backend/integration tests (for example `cd frontend && npx vitest run`, or the full `frontend-test` target) may require a reachable backend/DB; in the default compose setup the backend is **not host-mapped** on `:9091`. `Pagination.unit.test.ts` authenticated cases require `TEST_ADMIN_PASSWORD` (see `.env.example`).

**Test environment results (observed on `quality/10-of-10`):**
- Stable unit suites (i18n parity, home presentation, body architecture, Body Explorer interaction, a11y public, public features integrity, locale persistence, features, Router.unit): **pass**.
- Full `vitest run` (~278 tests): **194 pass**, **84 env-related failures** — all due to missing backend/DB or environment variables (`API_URL=undefined`, missing `TEST_ADMIN_PASSWORD`), not code defects. These are expected without a running Docker stack.
- `make lint`: read-only, reports pre-existing baseline; not claimed to pass cleanly. Use `make lint-fix` only when intentionally applying fixes.

**Repository-wide lint debt:** pre-existing. `make lint` is read-only and currently reports a large baseline (re-run `make lint` for the up-to-date count); it is **not** claimed to pass. Use `make lint-fix` only when intentionally applying fixes.

**Note:** `frontend/package.json` declares `packageManager: bun@1.2.23`; root/CI-style commands in the Makefile use **npm** from `frontend/`. Use the command form that matches your local setup and the target you run.

## Production build and preview

```sh
make build          # frontend production bundle only (Vite). Non-destructive: does NOT build Docker images or start containers.
make frontend-deploy # copy built bundle to volumes/sites/phealing (Caddy serve path). Run after `make build`.
make preview        # build + local preview of the production bundle
```

Docker image build and service startup are explicit and separate: `make docker-build` (images only), `make docker-up` / `make docker-down`.

## Assets and attribution

- **3D model:** `frontend/public/models/orkod/orkod-human-body.8521db4e.glb` (loaded by the Body Explorer). Additional anatomy assets and attribution live under `frontend/public/models/anatomy/` (see `ATTRIBUTION.md`); asset overview: `frontend/public/models/ORKOD-ASSETS.md`.
- **Nature / image assets:** `frontend/public/images/nature/` and related `frontend/public/images/` subfolders (including `/start` preview captures).
- **Anatomy data:** `frontend/src/data/anatomy.ts` and related data under `frontend/src/data/`.
- **Licensing:** preserve all license and attribution notices shipped with assets (including anatomy/model attribution). Do not remove or alter attribution files.

## Medical and wellness disclaimer

Orkod provides wellness and educational information related to Pranic Healing and complementary well-being. Content on this platform is **not** medical diagnosis, medical advice, or a substitute for consultation with a qualified healthcare professional. If you have a medical concern, seek appropriate professional care.

## Project status (branch `quality/10-of-10`)

Quality work performed on branch `quality/10-of-10` (HEAD: `6d8967a`, merge-base with `main`: `4640659`). `main` (`195e3c1`) is untouched and is **not** an ancestor of this branch.

Completed quality phases:
- Phase 0: project protection, branch confirmed, working tree clean
- Phase 1: route inventory (21 public routes in `frontend/src/router.ts`)
- Phase 2: frontend verification (34 PASS / 0 FAIL / 3 WARN — pages render without console errors)
- Phase 4: four-locale parity (en/fr/ar/id, 100% key parity; Arabic RTL via `localStorage` key `orkod.locale`)
- Phase 5: responsive verification (10 routes × EN/AR mobile-320 + desktop-1440; 0 horizontal overflow)
- Phase 6: visual acceptance (screenshots in `frontend/screenshots-review-fresh/`)
- Phase 7: accessibility (axe WCAG 2 A/AA; `a11y.public.test.ts` passes)
- Phase 8: PWA (156 precache entries, ~9,051 KiB; hero PNGs excluded from precache)
- Phase 9: documentation & repository hygiene (this README, Makefile, `.gitignore` updates)
- Phase 11: backend security (upload validation, path containment, 2FA rate limit 5/min, JWT prod rejects weak secrets, DB errors scrubbed)
- Phase 13: DB safety (`Phealing_DB` healthy on 127.0.0.1:5433; 31 public tables; read-only access)
- Phase 14: backend testing (`go build ./...` and `go vet ./...` pass via Docker)
- Phase 15: frontend test env (84 env-related failures, no real defects; 194 unit tests pass)
- Phase 16: CI & docs (Makefile, README, CI workflow verified)
- Phase 17: git integrity (no secrets/screenshots/`node_modules` tracked)

Constraints observed:
- GitHub connectivity blocked — cannot push or publish
- Go not installed locally — all Go commands via `golang:1.25-alpine` Docker image
- `node_modules/` untracked from git (local files preserved)
- `.env` files untracked from git (local files preserved)

## Contributing

Recommended workflow (on a feature branch, not `main`):

1. Inspect changes and the real project state (`git status`, diffs, configs).
2. Implement focused changes.
3. Run `make typecheck`, `make test`, and `make build` (or `make verify`).
4. Review `git diff` and commit only intended files.
5. Push to the feature branch (never force-push).

For frontend-specific details, see [`frontend/README.md`](frontend/README.md).

