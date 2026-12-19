# GalsenAI Data Explorer — Frontend

Single-page app for the GalsenAI Data Explorer, built with **Vite 7**, **React 19**, **TypeScript strict mode**, **React Router v7**, **TanStack Query v5**, **Tailwind CSS v4**, **shadcn/ui** primitives on Radix, **Lucide** icons, and **Sonner** toasts.

## Folder structure

```text
frontend/
├── public/
│   └── favicon.svg
├── src/
│   ├── api/
│   │   ├── client.ts          # openapi-fetch client, request-id/CSRF middleware, ApiError, unwrap helper
│   │   ├── health.ts          # typed /healthz request used by the footer status
│   │   ├── query-keys.ts      # TanStack Query key factory (health, stats, datasets)
│   │   ├── schema.d.ts        # GENERATED from ../backend/api/openapi.yaml — do not edit
│   │   └── types.ts           # convenient aliases over generated schema components
│   ├── app/
│   │   ├── app.tsx            # top-level App: error boundary + providers + RouterProvider
│   │   ├── error-boundary.tsx # class error boundary for errors outside route handling
│   │   ├── providers.tsx      # ThemeProvider, QueryClientProvider, TooltipProvider, tokenized Toaster
│   │   ├── query-client.ts    # query defaults and retry policy (no retry on 4xx)
│   │   ├── route-error-page.tsx # root route errorElement (React Router useRouteError)
│   │   └── router.tsx         # createBrowserRouter route table
│   ├── components/
│   │   ├── dataset/           # LanguageBadge, TaskBadge, LicenseBadge, QualityBadge, StatTile
│   │   ├── layout/            # AppShell, SiteHeader, MobileNav, SiteFooter, PageHeader, ApiStatus, ThemeToggle, BrandMark
│   │   ├── states/            # ErrorState and EmptyState re-export over ui/empty-state
│   │   ├── theme-provider.tsx # light / dark / system theme with localStorage persistence
│   │   └── ui/                # tokens-first primitives: Button, Badge, Card, Input, Label, Checkbox,
│   │                          # Textarea, Select, Tabs, Dialog, DropdownMenu, Tooltip, Toast, Skeleton,
│   │                          # EmptyState, Pagination, Progress, Avatar
│   ├── config/
│   │   └── env.ts             # runtime-validated, typed import.meta.env wrapper
│   ├── features/
│   │   ├── catalog/           # datasets page, dataset cards, loading skeleton, API query options, detail placeholder
│   │   ├── design/            # /design showcase: tokens, typography, motion, primitives, dataset components
│   │   ├── home/              # landing page: hero, live stats, featured datasets, workflow, CTAs
│   │   ├── leaderboard/       # /leaderboard points rules and standings placeholder
│   │   ├── not-found/         # 404 page
│   │   ├── review/            # review queue foundation page
│   │   ├── stats/             # typed /api/v1/stats query for the landing page
│   │   └── submissions/       # contribution foundation page
│   ├── lib/
│   │   ├── clipboard.ts       # clipboard helpers for request references and dataset names
│   │   ├── format.ts          # compact numbers, dates, and enum labels
│   │   └── utils.ts           # cn() via clsx + tailwind-merge
│   ├── index.css              # Tailwind v4 entry, light/dark OKLCH tokens, typography, motion, base styles
│   ├── main.tsx               # React root
│   └── vite-env.d.ts          # Vite and typed env variable declarations
├── .env.example
├── components.json            # shadcn/ui config (Radix, new-york, stone, Tailwind v4 CSS variables)
├── eslint.config.js           # ESLint flat config, zero warnings, no explicit any
├── vitest.config.ts           # Vitest (jsdom) on top of vite.config.ts; setup in src/test
├── index.html
├── package.json
├── redocly.yaml               # OpenAPI lint config
├── tsconfig*.json
└── vite.config.ts             # path alias + proxy to Go API
```

Feature work belongs under `src/features/<feature>/` (pages, feature components, query/mutation hooks). Shared presentational primitives go in `src/components/ui/`, dataset presentational pieces in `src/components/dataset/`, shared layout in `src/components/layout/`, and cross-feature state views in `src/components/states/`.

## Routes

| Path                         | Screen                                                                                           |
| ---------------------------- | ------------------------------------------------------------------------------------------------ |
| `/`                          | Landing page: hero, live platform stats, featured datasets, workflow, review and contribute CTAs |
| `/datasets`                  | Catalog explorer backed by `GET /api/v1/datasets`                                                |
| `/datasets/:namespace/:name` | Dataset detail foundation route (workspace UI lands with the dataset endpoints)                  |
| `/review`                    | Review workflow overview and quality signal rules                                                |
| `/contribute`                | Dataset submission overview and community checks                                                 |
| `/leaderboard`               | Contribution points rules and fair-ranking policy; standings wait on the review API              |
| `/design`                    | Design system reference showing every token and UI primitive in light/dark themes                |
| `*`                          | Not found page                                                                                   |

The landing page works without authentication. Public reads go through TanStack Query hooks with explicit pending, error, empty, and retry states; review and contribution actions remain behind the authentication and mutation endpoints described in `backend/api/openapi.yaml`.

## Scripts

| Command                 | What it does                                             |
| ----------------------- | -------------------------------------------------------- |
| `npm run dev`           | Start Vite on `http://localhost:5173` (strict port)      |
| `npm run build`         | Type-check (`tsc -b`) and build the production bundle    |
| `npm run preview`       | Serve the production build locally                       |
| `npm run lint`          | ESLint with `--max-warnings 0`                           |
| `npm run typecheck`     | TypeScript project references check                      |
| `npm run format`        | Prettier write with Tailwind class sorting               |
| `npm run format:check`  | Prettier check                                           |
| `npm test`              | Vitest + Testing Library (jsdom); `*.test.ts(x)` in src  |
| `npm run test:coverage` | Vitest with v8 coverage (`coverage/`)                    |
| `npm run api:validate`  | Lint `../backend/api/openapi.yaml` with Redocly          |
| `npm run api:generate`  | Generate `src/api/schema.d.ts` with `openapi-typescript` |

## API client and contract

The typed client is generated from the shared contract:

```bash
npm run api:validate
npm run api:generate
```

`src/api/schema.d.ts` is generated code and is ignored by ESLint and Prettier. Call endpoints through the shared `api` client from `src/api/client.ts` and pass the result through `unwrap()`:

```ts
import { api, unwrap } from "@/api/client"

const result = await api.GET("/api/v1/datasets", {
  params: { query: { page: 1, per_page: 12 } },
})
const page = unwrap(result) // PaginatedDatasets, or throws ApiError
```

- `unwrap` throws an `ApiError` carrying `status`, `code`, `message`, `details`, and `requestId` from the standard error envelope.
- The middleware attaches `X-Request-ID` to every request and `X-CSRF-Token` to state-changing requests once a session CSRF token is stored in memory via `setCsrfToken` (never web storage).
- `credentials: "include"` is enabled for the opaque session cookie.
- Each endpoint has a typed query-options helper (`datasetsQueryOptions`, `platformStatsQueryOptions`) with a key in `queryKeys` so cache invalidation stays consistent.
- The API contract currently implements `/healthz`, `/readyz`, `/api/v1/datasets`, `/api/v1/datasets/facets`, and `/api/v1/stats`; feature endpoints return `404` until their handlers ship, and the UI degrades to its error/retry states.

## Environment variables

Copy `.env.example` to `.env` if you need to override defaults. Only `VITE_`-prefixed values are exposed to the app; they are validated at module load in `src/config/env.ts`.

| Variable           | Default                                   | Purpose                                                                                                                                                |
| ------------------ | ----------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `VITE_APP_NAME`    | `GalsenAI Data Explorer`                  | Brand name shown in the header and footer                                                                                                              |
| `VITE_APP_ENV`     | `development` (or `production` in builds) | One of `development`, `staging`, `production`                                                                                                          |
| `VITE_API_ORIGIN`  | empty (same origin)                       | Optional absolute `http(s)` API origin, no path or trailing slash. Leave empty to call `/api/v1/*` on the current origin and let the proxy forward it. |
| `API_PROXY_TARGET` | `http://localhost:8080`                   | Dev server only; Vite proxy target for `/api`, `/healthz`, and `/readyz`                                                                               |

`VITE_API_ORIGIN` must not include `/api/v1` because the OpenAPI paths already do. Invalid values fail early with a clear error.

## Dev proxy

Vite proxies `/api`, `/healthz`, and `/readyz` to the Go API so the SPA stays same-origin in development:

```ts
server: {
  port: 5173,
  strictPort: true,
  proxy: {
    "/api": { target: "http://localhost:8080", changeOrigin: false },
    // /healthz and /readyz use the same target
  },
}
```

Run the backend from `../backend` with `go run ./cmd/api`, then `npm run dev`. The footer API status pill calls `/healthz` through the typed client and turns from “API online” to “API offline” if the backend is unreachable.

## UI conventions

- **Design tokens:** colors, fonts, type scale, spacing, radii, shadows, and motion are defined in `src/index.css`. Semantic colors resolve from light and dark OKLCH palettes through `@theme inline`; components use semantic classes (`bg-background`, `text-muted-foreground`, `border-border`, `bg-primary`, `bg-earth`) instead of raw palette values, hex, or rgb/hsl. The palette is forest green, leaf, clay, and warm sand.
- **Type and elevation:** Bricolage Grotesque for display/headings, Inter for body copy, JetBrains Mono for metadata, labels, and numbers. Use the scale tokens (`text-display-2xl`, `text-heading`, `text-body`, `text-small`, `text-label`) and elevation tokens (`shadow-hairline`, `shadow-card`, `shadow-lift`, `shadow-solid`, `shadow-solid-earth`). Controls, cards, and overlays use the subtle radius scale (`rounded-md`, `rounded-lg`, `rounded-xl`).
- **Motion:** use `--duration-fast/base/slow` and `--ease-standard/emphasized/spring`; transitions should be short, interruptible, and paired with `motion-reduce:` fallbacks. All motion respects `prefers-reduced-motion`.
- **shadcn/ui (Radix):** primitives live in `src/components/ui/`, use `cn()` from `src/lib/utils.ts`, and expose variants through `class-variance-authority`. Add more components with `npx shadcn@latest add <component>`; `components.json` is configured for Radix, the `new-york` style, and the Tailwind v4 CSS entry.
- **Dataset components:** badges and tiles in `src/components/dataset/` keep status icons with text (never color alone): `LanguageBadge`, `TaskBadge`, `LicenseBadge`, `QualityBadge`, and reserved-height `StatTile`.
- **Class merging:** always merge conditional classes with `cn()`, never string concatenation.
- **Accessibility:** keyboard flows cover skip link, mobile navigation focus trap, tabs, menus, tooltips, dialogs, pagination, and theme toggle. Use semantic headings in descending order and visible focus rings (`focus-visible:ring-2`). Verify new UI in both themes at 360–1440px with `prefers-reduced-motion` enabled.
- **Loading/error/empty states:** use `Skeleton` / feature skeleton grids, `ErrorState` (with retry and optional request-reference copy), and the canonical `EmptyState` in `src/components/ui/empty-state.tsx`. Reserve layout height in skeletons (for example `StatTile` tiles keep the same height while loading and after data or errors arrive) to avoid layout shift. Query hooks own loading/error state via TanStack Query; route render errors bubble to the route `errorElement`, and uncaught root errors hit `AppErrorBoundary`.
- **Toasts:** call `toast()` from `sonner`; the configured `<Toaster />` lives in `src/app/providers.tsx` and uses the same semantic tokens and Lucide icons as the rest of the UI.
- **Type safety:** TypeScript strict mode is enforced, ESLint rejects explicit `any` and fails on any warning, and generated schema types are preferred over hand-written API types.
