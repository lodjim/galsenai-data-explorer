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
│   │   ├── query-keys.ts      # TanStack Query key factory
│   │   ├── schema.d.ts        # GENERATED from ../backend/api/openapi.yaml — do not edit
│   │   └── types.ts           # convenient aliases over generated schema components
│   ├── app/
│   │   ├── app.tsx            # top-level App: error boundary + providers + RouterProvider
│   │   ├── error-boundary.tsx # class error boundary for errors outside route handling
│   │   ├── providers.tsx      # ThemeProvider, QueryClientProvider, Sonner Toaster
│   │   ├── query-client.ts    # query defaults and retry policy (no retry on 4xx)
│   │   ├── route-error-page.tsx # root route errorElement (React Router useRouteError)
│   │   └── router.tsx         # createBrowserRouter route table
│   ├── components/
│   │   ├── layout/            # AppShell, SiteHeader, SiteFooter, PageHeader, ApiStatus, ThemeToggle
│   │   ├── states/            # reusable ErrorState, EmptyState patterns
│   │   ├── theme-provider.tsx # light / dark / system theme with localStorage persistence
│   │   ├── quality-badge.tsx  # quality status badge mapping
│   │   └── ui/                # shadcn-style primitives (Button, Badge, Card, Skeleton)
│   ├── config/
│   │   └── env.ts             # runtime-validated, typed import.meta.env wrapper
│   ├── features/
│   │   ├── catalog/           # datasets page, dataset cards, loading skeleton, API query options
│   │   ├── home/              # landing page
│   │   ├── not-found/         # 404 page
│   │   ├── review/            # review queue foundation page
│   │   └── submissions/       # contribution foundation page
│   ├── lib/
│   │   ├── clipboard.ts       # clipboard helpers for request references
│   │   ├── format.ts          # compact numbers and enum labels
│   │   └── utils.ts           # cn() via clsx + tailwind-merge
│   ├── index.css              # Tailwind v4 entry, design tokens (OKLCH), base styles
│   ├── main.tsx               # React root
│   └── vite-env.d.ts          # Vite and typed env variable declarations
├── .env.example
├── components.json            # shadcn/ui config (Radix, new-york, stone, Tailwind v4 CSS variables)
├── eslint.config.js           # ESLint flat config, zero warnings, no explicit any
├── index.html
├── package.json
├── redocly.yaml               # OpenAPI lint config
├── tsconfig*.json
└── vite.config.ts             # path alias + proxy to Go API
```

Feature work belongs under `src/features/<feature>/` (pages, feature components, query/mutation hooks). Shared presentational primitives go in `src/components/ui/`, shared layout in `src/components/layout/`, and cross-feature state views in `src/components/states/`.

## Scripts

| Command                | What it does                                             |
| ---------------------- | -------------------------------------------------------- |
| `npm run dev`          | Start Vite on `http://localhost:5173` (strict port)      |
| `npm run build`        | Type-check (`tsc -b`) and build the production bundle    |
| `npm run preview`      | Serve the production build locally                       |
| `npm run lint`         | ESLint with `--max-warnings 0`                           |
| `npm run typecheck`    | TypeScript project references check                      |
| `npm run format`       | Prettier write with Tailwind class sorting               |
| `npm run format:check` | Prettier check                                           |
| `npm run api:validate` | Lint `../backend/api/openapi.yaml` with Redocly          |
| `npm run api:generate` | Generate `src/api/schema.d.ts` with `openapi-typescript` |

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

- **Tailwind v4 tokens:** colors, radii, and fonts are defined in `src/index.css` using OKLCH tokens mapped through `@theme inline`. Use semantic classes (`bg-background`, `text-muted-foreground`, `border-border`, `bg-primary`) rather than raw palette values, except for the semantic badge status colors.
- **shadcn/ui (Radix):** primitives live in `src/components/ui/` and use `cn()` from `src/lib/utils.ts`. Add more components with `npx shadcn@latest add <component>`; `components.json` is configured for Radix, the `new-york` style, and the Tailwind v4 CSS entry.
- **Class merging:** always merge conditional classes with `cn()`, never string concatenation.
- **Loading/error/empty states:** use `Skeleton` / feature skeleton grids, `ErrorState` (with retry and optional request-reference copy), and `EmptyState`. Query hooks own loading/error state via TanStack Query; route render errors bubble to the route `errorElement`, and uncaught root errors hit `AppErrorBoundary`.
- **Toasts:** call `toast()` from `sonner`; the configured `<Toaster />` lives in `src/app/providers.tsx` and follows the active theme.
- **Type safety:** TypeScript strict mode is enforced, ESLint rejects explicit `any`, and generated schema types are preferred over hand-written API types.
