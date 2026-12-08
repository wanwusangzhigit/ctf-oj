# Contributing

Contributions are welcome. Issues and pull requests may be written in English or
Chinese; code, identifiers and commit messages are English.

This document is the reference for how changes are expected to be structured. If you
disagree with a rule, open an issue about the rule before writing code against it.

## Prerequisites

- Go 1.22 or newer
- Node.js 20 or newer, with npm (the repository locks `package-lock.json`)
- Docker with the Compose v2 plugin
- Linux or macOS. Dynamic challenges require a Docker daemon reachable by the backend
  process; on macOS that means a working `DOCKER_HOST`.

## Getting a development instance up

```bash
cp .env.example .env       # change BACKEND_JWT_SECRET and the Postgres passwords
make up                    # postgres + redis containers
make migrate               # apply SQL migrations
make backend-dev           # http://localhost:8081
make frontend-dev          # http://localhost:5173, proxies /api to 8081
```

For the packaged stack instead:

```bash
make deploy                # pull the CI images (local build only if the pull fails),
                           # migrate, start everything, wait for health
make deploy ARGS="--source build"   # build from this working tree — do this after any
                           # backend change, a pulled `latest` is what CI last published
make deploy-custom         # the same settings through a wizard; --dry-run prints, changes nothing
```

Anything that edits `docker-compose.yml` or `scripts/deploy.sh` should be checked with
`./scripts/deploy.sh --dry-run` first, and against an isolated project rather than the
one you are serving — `--env-file .env.test --project ctfoj-test --port 8091` gives you a
separate set of volumes, network and credentials. Both are documented in the README.

The first registered account is an ordinary user. Promote it with the SQL in the
README's "First administrator" section; there is no built-in account and there will not
be one.

## Migrations

- Plain SQL files in `backend/migrations/`, named `NNNNNN_description.up.sql` and
  `NNNNNN_description.down.sql`, applied in lexicographic order.
- Migrations create structure only. **No sample challenges, users, announcements or
  teams.** The single exception is a structural default for a new catalog table — the
  four default community boards in `000031_community_sections.up.sql` are the only such
  case, and they exist because the feature's shape is defined by those rows.
- Demo content is opt-in, never migrated: `make seed-demo` imports
  `deploy/demo/challenges.json` through the admin API. Keep it that way — do not move
  sample challenges into a migration.
- Nothing migrates on application start. `make migrate` (i.e. `scripts/migrate.sh`) is
  the only path, and it runs each file in its own transaction: a failing file rolls
  back completely and later files are not applied.
- Write the `.down.sql` alongside the `.up.sql` and run it once against a scratch
  database before opening the pull request.
- `--baseline-existing` marks pending migrations as applied **without executing them**.
  It is for adopting an already-migrated external database, never for a normal install.
- Constraints that must change shape (for example a `CHECK` on `discussions`) are
  dropped and re-added in the same transaction, with the backfill ordered before the
  new constraint.

## Backend layout and layering

```
api  ->  service  ->  domain  <-  infrastructure/repository
```

- `internal/api/v1` — handlers. Bind and validate the request, call exactly one
  service, map the result. Handlers never reach for a repository.
- `internal/api/middleware` — authentication, permission gates, rate limiting,
  instance gating.
- `internal/domain` — entities, sentinel errors, repository interfaces. No GORM here.
- `internal/service` — business rules and authorization decisions. This is where a
  permission question gets answered once, in a function you can table-test.
- `internal/repository` — GORM implementations of the domain interfaces.
- `internal/infrastructure` — db, cache, storage, docker, mailer, metrics, realtime,
  logger.
- `internal/pkg` — business-free helpers (crypto, response envelope, totp).

Dependencies only point inward. A service must not import another layer's
implementation, and cross-service wiring happens in `cmd/server/main.go`.

## API conventions

- Prefix `/api/v1`. `GET /api/v1/openapi.json` is generated from Gin's live route
  table and rendered locally at `/api-docs`; a newly mounted route appears
  automatically, so there is no second list to keep in sync. It documents
  methods, paths, path parameters and the shared envelope; detailed body shapes
  still live in the handlers.
- Envelope `{ "code": 0, "data": …, "message": "ok" }`; business errors carry
  `code != 0`. HTTP status stays semantic: `200/201/400/401/403/404/409/429/500`.
- The message a client sees comes from `response.classify`, not from the error you
  wrapped. Write errors for logs; the frontend renders text based on the numeric `code`.
- List endpoints require `?page=1&page_size=20` and return
  `{ items, total, page, page_size }`.
- Sessions are HttpOnly cookies (`ctf_oj_access`, `ctf_oj_refresh`) with
  `Authorization: Bearer <accessToken>` accepted as an equivalent.
- Resource permissions use `permission: view | manage`, where `manage` implies `view`.
  Delegated write operations are audited with `delegated: true` and the exact grant,
  e.g. `challenge:12:manage` or `community_section:3:manage`.
- Community boards (`community_sections`) carry their own copy and may override the
  site-wide visibility/posting policy with `''` meaning "inherit". Board grants live in
  `community_section_grants` and are deliberately **not** part of `delegations`.
  Deleting a board means archiving it (`archived_at`, via the existing `DELETE`
  route); topics keep their `section_id` because the FK is `ON DELETE RESTRICT`.
  An archived board is hidden from `Views` and rejected by `accessFor`; restore
  with `POST /admin/community/sections/:id/restore`. Both operations are idempotent.

## Frontend conventions

```
frontend/src/
  api/          one module per resource
  components/   business components, ui/ primitives
  hooks/        custom hooks
  locales/      zh/en dictionaries (Chinese source text as key), i18n init,
                browser-language detection
  pages/        route pages (public + admin)
  stores/       Zustand stores
  lib/          helpers (formatting follows the active locale)
  types/        global types + i18next key augmentation
  styles/       design tokens
```

- Strict TypeScript. Prefer `type` over `interface` unless the type is merged. No `any`;
  use `unknown` at boundaries.
- Colors, radii and spacing come from `src/styles/tokens.css` and the Tailwind preset.
  No hex literals inside components.
- Fonts are bundled (`frontend/public/fonts`, Inter + JetBrains Mono, OFL licensed).
  No CDN, no Google Fonts, no remote scripts or images.
- Rich text renders through the `Markdown` component (react-markdown +
  rehype-sanitize). `dangerouslySetInnerHTML` is not acceptable. The plugin
  order is intentional: `rehype-sanitize` runs **before** `rehype-highlight`
  and `rehype-katex`; running it last strips their class names and MathML.
  KaTeX fonts live in `public/fonts/katex/` and are referenced by the local
  `src/styles/katex.css` — never a CDN. Keep the `katex` override in
  `package.json` (the plugin's `^0.16.0` range carries a known advisory).
- UI copy goes through `i18n.t(...)`; dictionaries live in
  `src/locales/{zh,en}/` and use the Chinese source text as the key. Never
  hardcode Chinese in components. Dictionaries are bundled locally, so the
  production bundle never fetches translations from a third-party origin.
  Keep the `zh` and `en` key sets identical — the TypeScript augmentation in
  `src/types/i18next.d.ts` makes a missing key a compile error.
- Adding UI copy: add the Chinese text as a key to both
  `src/locales/zh/natural.ts` and `src/locales/en/natural.ts` (the English value
  is the translation), then use `i18n.t('中文')` in the component. Interpolate with
  `i18n.t('共 {{v0}} 项', { v0: count })` instead of concatenating fragments.
  `npm run typecheck` rejects any key missing from the dictionaries.
- New frontend dependencies must be installed with `npm i --save-exact` and
  committed together with `package-lock.json`. They must be GPL-3.0 compatible
  (MIT/Apache/BSD), have no known advisories, and never require a CDN or remote
  runtime asset. Third-party license texts live in `frontend/public/licenses/`.
- Overlays use `components/ui/Modal`; destructive confirmations use `useConfirm()`.
  `window.confirm`, `alert` and `prompt` are banned.
- Forms use `react-hook-form` + `zod`, with the same limits as the backend validator.
- Server data goes through TanStack Query, local UI state through Zustand. Reuse an
  existing query key rather than adding a parallel one, and invalidate everything the
  mutation can affect.
- Admin write operations get their own route
  (`/admin/challenges/new`, `/admin/competitions/:id/edit`, …). Modals are for read-only
  detail and for genuinely tiny inputs.
- **Never ship an entry point to something that is not implemented.** No placeholder
  buttons, no disabled "coming soon" features without a real roadmap entry, no UI that
  implies a capability the API does not have.
- Global errors are surfaced as toasts; do not reimplement business-error handling per
  page.

## Style

- Go: [Effective Go](https://go.dev/doc/effective_go). Wrap errors with context
  (`fmt.Errorf("%w: …", domain.ErrX)`), keep comments sparse and only where the *why*
  is not obvious.
- Table-driven tests are the default in Go. There is no frontend test framework;
  page-level regressions are performed against a running instance.
- CI runs `make vet`, `make test`, `npm run typecheck` and `npm run build` on every
  push and pull request, and image publishing waits for those checks. Run the same
  commands locally before opening a pull request.
- Run `make fmt` before committing Go changes.

## Commits and pull requests

- [Conventional Commits](https://www.conventionalcommits.org/):
  `feat(community): section tabs and per-section grants`,
  `fix(instance): release port on early stop`, `docs`, `refactor`, `test`, `chore`.
- One logical change per commit. Do not mix a migration with a UI restyle.
- Fill in the pull request template, including the verification block with the commands
  you actually ran.
- Keep the README's screenshots current when the UI changes materially; they live in
  `.github/assets/` and are captured from a local build.
- Do not commit `.env`, `backups/*.dump`, or anything produced by `make backup`. These
  paths are ignored for a reason: a dump contains every account, flag and submission.

## Reporting problems

Security vulnerabilities: see [SECURITY.md](SECURITY.md). Everything else: use the
issue forms.

## License

By contributing you agree that your contribution is licensed under the
GPL-3.0-only terms of this repository.
