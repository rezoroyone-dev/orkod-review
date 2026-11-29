# ORKOD frontend

Technical documentation for the Vue 3 single-page application in `frontend/` (public site + admin area). In Docker the dev container runs with **bun**; the Makefile checks below run with **node/npx** from `frontend/` (invoked from the repository root).

## 1. Frontend overview

The frontend serves ORKOD’s public wellness experience (language gate, healing journey, 3D Body Explorer, conditions/symptoms, guided questionnaire, practitioners/doctors, booking, donations, academy, community, assistant, family, book) and an admin area under `/admin/*`. Public routes use a nature-green presentation; the anatomy stage remains dark for model visibility.

## 2. Actual frontend technologies

From `frontend/package.json` and source (treat as the source of truth for exact versions):

- **Framework/build:** Vue 3, Vite 5, TypeScript, `vue-tsc`
- **UI:** Vuetify 3, Sass, Stylus
- **Routing/state:** Vue Router 4, Pinia
- **Localization:** `vue-i18n` (Composition API)
- **3D:** Three.js (`GLTFLoader` + `MeshoptDecoder`) for the anatomy GLB
- **Data/utilities:** Axios, date-fns, DOMPurify, PDF.js (where used), Quill, PWA/workbox tooling
- **Testing/quality:** Vitest, Vue Test Utils, ESLint (+ Vue/TS plugins), axe-core, jsdom, MSW (where used)
- **Package manager:** `packageManager: bun@1.2.23` declared; root Makefile uses `npm`/`npx` from `frontend/` for checks.

## 3. Folder structure (important directories)

```
frontend/
├── public/                 # static assets served as-is
│   ├── images/             # nature/start/other imagery (e.g. nature/, start/)
│   └── models/             # 3D/anatomy assets + attribution
│       ├── anatomy/        # anatomy data/assets (ATTRIBUTION.md, anatomy.json, bins)
│       ├── orkod/          # orkod-human-body.8521db4e.glb (Body Explorer)
│       └── ORKOD-ASSETS.md
├── scripts/                # utility/verification scripts (optional; may require live stack)
├── src/
│   ├── assets/ components/ locales/ plugins/ router.ts services/ stores/
│   ├── data/               # anatomy.ts, conditions.ts, quiz.ts, etc.
│   ├── tests/              # Vitest suite (unit + integration-style files)
│   ├── utilities/          # locale persistence, helpers
│   └── views/              # page-level components (public/, StartJourney, HomePage, etc.)
├── package.json
└── vite.config.* / tsconfig*
```

## 4. Routing and main page components

Routing is defined in `frontend/src/router.ts` (HTML5 history). Chrome is controlled by `route.meta.chrome` (`none` | `public` | `admin`) and `stage` for the 3D stage.

**Public (selected):** `/` → `LanguageGate.vue`; `/start` → `StartJourney.vue`; `/home` → `HomePage.vue`; `/body` → `public/BodyExplorer3D.vue` (stage); `/organs/:region` → `OrganInfoPage.vue`; `/symptoms` (+ `:slug`); `/conditions` → `ConditionsPage.vue`; `/quiz` → `QuizPage.vue` (**`requiresAuth`**); `/practitioners`(+`:id`), `/doctors`(+`:id`); `/academy`(+`:slug`); `/community`, `/consultations`, `/assistant`; `/donations` (`/donate` redirects here); `/family`, `/book`; `/booking`, `/specialty/:slug` (**`requiresAuth`**); `/contact`; `/login`.

**Auth gate behavior:** routes with `meta.requiresAuth` redirect signed-out users to `/login?redirect=<fullPath>`. Admin routes live under `/admin/*` with permission checks.

## 5. Shared layout components

`App.vue` selects the shell by chrome: admin uses toolbar/drawer; public uses `PublicHeader` + `PublicFooter` (with stage/footer visibility controlled by route meta). Public layout components live under `frontend/src/components/layout/`. The `/start` and `/` gate render without the public chrome (`meta.chrome: 'none'`).

## 6. Localization architecture

- **Library:** `vue-i18n` (Composition API), configured in `frontend/src/plugins/i18n.ts`.
- **Locales:** `frontend/src/locales/{en,fr,ar,id}.json` (English, French, Arabic, Indonesian).
- **Persistence:** `localStorage` key **`orkod.locale`** via `frontend/src/utilities/locale.ts` (`readStoredLocale`/`persistLocale`), read before first render to avoid a locale flash.
- **Parity:** maintain identical key coverage across locale files; `frontend/src/tests/i18n.parity.test.ts` is part of the safe suite.

## 7. Arabic RTL implementation

Arabic (`ar`) runs the site in RTL: `<html lang>` and `dir` are synchronized from the active locale (see `App.vue`/locale utilities). Components and styles must account for RTL (logical/physical overrides where Vuetify or layout requires it). When changing UI, verify Arabic at relevant viewports.

## 8. Body Explorer architecture

- **Route:** `/body` → `frontend/src/views/public/BodyExplorer3D.vue` + `frontend/src/components/body/HumanBody3D.vue`.
- **Model:** Meshopt-compressed GLB at **`frontend/public/models/orkod/orkod-human-body.8521db4e.glb`**, loaded with Three.js `GLTFLoader` + `MeshoptDecoder`.
- **Data:** `frontend/src/data/anatomy.ts` defines selectable regions, colors, and metadata; conditions/wellness data live under `frontend/src/data/`.
- **Behavior:** organs/hands are selectable; camera focus and UI details respond to selection. The stage is dark for readability. Preserve existing anatomy geometry, the 7 organ colors, and L/R hand behavior unless a change is explicitly requested.

## 9. Seven independently selectable organs and two hands

**Independently selectable in the 3D model (9 targets):** 7 organs — **brain, lungs, heart, liver, stomach, intestines, kidneys** — plus **left hand** and **right hand** (`anatomy.ts` `HAND_IDS`/selectable regions).

**Important distinction:** the broader anatomical **Conditions catalogue** (`frontend/src/data/conditions.ts`) contains many more catalogue entries (organized by systems). **Do not claim that all catalogue structures are independently selectable in the 3D model.** The 3D explorer exposes the 9 selectable targets above; other conditions are navigated through catalogue/symptom/organ information routes.

## 10. Existing anatomical model and asset attribution

- Active Body Explorer model: `frontend/public/models/orkod/orkod-human-body.8521db4e.glb`.
- Anatomy/reference assets and notices: `frontend/public/models/anatomy/ATTRIBUTION.md`, `anatomy.json`, packaged bins, and `frontend/public/models/ORKOD-ASSETS.md`.
- **Preserve all licensing and attribution information.** Do not remove or rewrite attribution files without verified rights.

## 11. Conditions catalogue architecture

`/conditions` presents the structured catalogue driven by `frontend/src/data/conditions.ts` (systems/organ entries and localized content). It complements — but is not identical to — the 3D model’s selectable set. Organ/symptom routes (`/organs/:region`, `/symptoms`, `/symptoms/:slug`) provide related navigation.

## 12. Quiz implementation and authentication behavior

The guided questionnaire lives at `/quiz` (`QuizPage.vue`) and uses quiz data/localized strings (e.g., `frontend/src/data/quiz.ts`, locale `Quiz_*` keys). `/quiz` is **auth-gated** (`meta.requiresAuth`); unauthenticated users are redirected to `/login?redirect=/quiz`. Booking routes (`/booking`, `/specialty/:slug`) use the same pattern. No public self-registration flow is implied beyond the actual product behavior.

## 13. Testing structure

- **Location:** `frontend/src/tests/` (Vitest). Helper/auth setup files exist alongside specs (e.g., `testAuth.ts`, `authSetup.ts`).
- **Safe unit suite (`make test`):** 9 non-integration files, **91 tests** in the current tree: `i18n.parity`, `home.presentation`, `body-architecture`, `BodyExplorer.interaction`, `a11y.public`, `PublicFeatures.integrity`, `locale.persistence`, `features`, `Router.unit.test`. No backend, DB, or `TEST_ADMIN_PASSWORD`.
- **Backend/integration tests:** other `*.integration.test.ts` / `*.spec.ts` / service tests may require a reachable Go backend/PostgreSQL and, in some cases, credentials (`Pagination.unit.test.ts` authenticated cases require `TEST_ADMIN_PASSWORD`). Compose does not host-map backend `:9091` by default.

## 14. Development commands

Run from the repository root (preferred, consistent interface):

```sh
make help
make install
make dev          # Vite dev server (frontend/)
make typecheck
make test         # safe unit suite
make lint         # read-only
make lint-fix     # separate, writes files
make build        # non-destructive frontend bundle
make preview
make verify       # typecheck + safe tests + build (fails non-zero)
make docker-status
make docker-logs  # Ctrl+C to stop
make docker-build # images only (no start)
make docker-up
make docker-down
```

Or from `frontend/`: `npm run dev`, `npm run typecheck`, `npm run test` (full Vitest suite — may include integration prerequisites), `npm run build` (plain Vite bundle; deployment copy is separate via `make frontend-deploy`). `npm run lint` applies `--fix` per `package.json` (legacy behavior); root `make lint` is read-only.

## 15. Production build

`make build` (or `make frontend-build`) runs `npx vite build` in `frontend/` and produces `frontend/dist`. It is **non-destructive** and does **not** build Docker images or start containers.

To deploy the built bundle to the Caddy-served site directory, run `make frontend-deploy` (copies `frontend/dist/` to `volumes/sites/phealing/`). This is the step the historical `scripts/postbuild.mjs` performed; it is intentionally separated from `make build`.

## 16. Preview

`make preview` builds the frontend bundle and runs `vite preview` locally (port configured in Makefile). It does not deploy.

## 17. Known limitations and integration prerequisites

- **Backend/integration tests:** require a reachable Go API/PostgreSQL; compose networking is internal by default (backend not host-mapped on `:9091`). `Pagination.unit.test.ts` authenticated cases require `TEST_ADMIN_PASSWORD`.
- **Repo-wide ESLint debt:** pre-existing; `make lint` is read-only and not claimed to pass. Run it for the current count.
- **Auth:** no public self-registration flow is documented beyond the implemented sign-in/redirect behavior.
- **3D/catalogue scope:** 9 independently selectable 3D targets (7 organs + 2 hands); the Conditions catalogue is broader and not fully represented as independent 3D selections.
- **Optional scripts:** `frontend/scripts/*` (visual verification, previews, scans) may require a live stack, specific browsers, or generated output directories; treat outputs as artifacts, not source.

## Medical and wellness disclaimer

Orkod content is for wellness/educational purposes and is **not** medical diagnosis or a substitute for professional medical advice.

