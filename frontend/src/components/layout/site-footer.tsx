import { Link } from "react-router"

import { ApiStatus } from "@/components/layout/api-status"
import { BrandMark } from "@/components/layout/brand-mark"
import { env } from "@/config/env"

const FOOTER_LINKS = [
  { to: "/datasets", label: "Explore datasets" },
  { to: "/review", label: "Review queue" },
  { to: "/contribute", label: "Contribute a dataset" },
  { to: "/leaderboard", label: "Leaderboard" },
] as const

export function SiteFooter() {
  const year = new Date().getFullYear()

  return (
    <footer className="border-t bg-card/50">
      <div className="mx-auto grid max-w-6xl gap-10 px-4 py-12 sm:px-6 md:grid-cols-[1.4fr_0.8fr_1.2fr]">
        <div>
          <Link
            to="/"
            className="inline-flex items-center gap-3 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
          >
            <BrandMark className="size-8" />
            <span className="text-sm font-semibold tracking-tight">
              {env.appName}
            </span>
          </Link>
          <p className="mt-4 max-w-sm text-sm leading-6 text-muted-foreground">
            A shared workspace for open West African language datasets: discover
            what exists, verify it row by row, and help good data reach the
            people who need it.
          </p>
        </div>

        <div>
          <h2 className="font-mono text-[10px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
            Navigate
          </h2>
          <ul className="mt-4 space-y-2.5 text-sm">
            {FOOTER_LINKS.map((link) => (
              <li key={link.to}>
                <Link
                  to={link.to}
                  className="rounded-sm text-muted-foreground transition-colors outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
                >
                  {link.label}
                </Link>
              </li>
            ))}
          </ul>
        </div>

        <div>
          <h2 className="font-mono text-[10px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
            Licensing
          </h2>
          <p className="mt-4 text-sm leading-6 text-muted-foreground">
            Every dataset keeps its own license — for example CC BY 4.0, MIT, or
            CC0. The catalog never relicenses third-party data; check each
            dataset&apos;s license before reuse.
          </p>
          <p className="mt-3 text-xs leading-5 text-muted-foreground">
            Only submit public Hugging Face repositories you have permission to
            list.
          </p>
        </div>
      </div>

      <div className="border-t">
        <div className="mx-auto flex max-w-6xl flex-col gap-3 px-4 py-4 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <p>© {year} GalsenAI. Built for open language data.</p>
            <span aria-hidden="true" className="hidden sm:inline">
              ·
            </span>
            <Link
              to="/design"
              className="rounded-sm transition-colors outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
            >
              Design system
            </Link>
          </div>
          <ApiStatus />
        </div>
      </div>
    </footer>
  )
}
