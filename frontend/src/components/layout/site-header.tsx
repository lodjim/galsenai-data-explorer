import { Link, NavLink } from "react-router"

import { BrandMark } from "@/components/layout/brand-mark"
import { MobileNav, type NavItem } from "@/components/layout/mobile-nav"
import { ThemeToggle } from "@/components/layout/theme-toggle"
import { env } from "@/config/env"
import { cn } from "@/lib/utils"

const NAV_ITEMS: readonly NavItem[] = [
  {
    to: "/datasets",
    label: "Explore",
    end: false,
    description: "Browse open language datasets",
  },
  {
    to: "/review",
    label: "Review",
    end: false,
    description: "Validate rows and earn points",
  },
  {
    to: "/contribute",
    label: "Contribute",
    end: false,
    description: "Submit a Hugging Face dataset",
  },
  {
    to: "/leaderboard",
    label: "Leaderboard",
    end: false,
    description: "See how contributors rank",
  },
]

function navLinkClass({ isActive }: { isActive: boolean }): string {
  return cn(
    "rounded-md px-3 py-2 text-sm whitespace-nowrap transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background",
    isActive
      ? "bg-secondary font-medium text-foreground"
      : "text-muted-foreground hover:bg-secondary/60 hover:text-foreground"
  )
}

export function SiteHeader() {
  return (
    <header className="sticky top-0 z-40 border-b bg-background/88 backdrop-blur-md supports-[backdrop-filter]:bg-background/78">
      <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6">
        <Link
          to="/"
          className="flex min-w-0 items-center gap-3 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        >
          <BrandMark />
          <span className="flex min-w-0 flex-col leading-none">
            <span className="truncate text-sm font-semibold tracking-tight">
              {env.appName}
            </span>
            <span
              aria-hidden="true"
              className="mt-1 hidden font-mono text-[9px] tracking-[0.16em] text-muted-foreground uppercase sm:block"
            >
              Language data, reviewed
            </span>
          </span>
        </Link>

        <nav aria-label="Primary" className="hidden items-center gap-1 md:flex">
          {NAV_ITEMS.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              className={navLinkClass}
            >
              {item.label}
            </NavLink>
          ))}
        </nav>

        <div className="flex items-center gap-1">
          <ThemeToggle />
          <MobileNav items={NAV_ITEMS} />
        </div>
      </div>
    </header>
  )
}
