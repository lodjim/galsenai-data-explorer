import {
  ArrowRight,
  BadgeCheck,
  CalendarClock,
  CircleCheck,
  Database,
  Headphones,
  ListChecks,
  ShieldCheck,
  Sparkles,
  Trophy,
} from "lucide-react"
import { Link } from "react-router"

import { PageHeader } from "@/components/layout/page-header"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

const AWARDS = [
  {
    points: "+1",
    title: "Each counted review",
    description:
      "One point for every row vote recorded against the current dataset revision.",
    icon: Headphones,
  },
  {
    points: "+2",
    title: "First review of a row",
    description:
      "A bonus when you are the first reviewer of a row revision. Voting on a row again replaces your verdict instead of double-counting.",
    icon: Sparkles,
  },
  {
    points: "+10",
    title: "Approved submission",
    description:
      "When a dataset you submitted passes moderation and enters the catalog with a verified snapshot.",
    icon: BadgeCheck,
  },
  {
    points: "Weekly",
    title: "Review streak",
    description:
      "Extra points for reviewing in consecutive weeks. Voided votes and suspended accounts never count.",
    icon: CalendarClock,
  },
] as const

const RULES = [
  "Voided votes are removed from row quality, dataset quality, and leaderboards.",
  "Only votes on the current revision count; stale submissions are rejected.",
  "Suspended accounts are excluded from public rankings.",
  "Public rows expose only display name, avatar, and aggregate contribution stats.",
] as const

export function LeaderboardPage() {
  return (
    <>
      <PageHeader
        eyebrow="Community"
        title="Contributors who check the data."
        description="The leaderboard recognizes reviewers who validate rows and contributors who bring trusted datasets into the catalog. Points are reproducible from the contribution ledger."
      >
        <div className="flex flex-wrap gap-3">
          <Button asChild>
            <Link to="/review">
              <Headphones aria-hidden="true" />
              Start reviewing
            </Link>
          </Button>
          <Button asChild variant="outline">
            <Link to="/datasets">
              <Database aria-hidden="true" />
              Browse datasets
            </Link>
          </Button>
        </div>
      </PageHeader>

      <section
        aria-labelledby="scoring-heading"
        className="mx-auto max-w-6xl px-4 py-12 sm:px-6 lg:py-16"
      >
        <div className="flex flex-col justify-between gap-5 md:flex-row md:items-end">
          <div>
            <p className="font-mono text-[11px] font-medium tracking-[0.18em] text-primary uppercase">
              How points add up
            </p>
            <h2
              id="scoring-heading"
              className="mt-2 max-w-xl text-2xl font-semibold tracking-[-0.03em] text-balance sm:text-3xl"
            >
              Effort you can trace back to specific rows.
            </h2>
          </div>
          <p className="max-w-md text-sm leading-6 text-muted-foreground">
            Every award is an entry in the contribution ledger with an
            idempotency key, so retries or recomputations never duplicate
            points.
          </p>
        </div>

        <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {AWARDS.map((award) => {
            const Icon = award.icon

            return (
              <article
                key={award.title}
                className="flex flex-col rounded-lg border bg-card p-5 shadow-hairline"
              >
                <div className="flex items-center justify-between gap-3">
                  <span className="font-display text-3xl font-semibold tracking-[-0.04em] text-primary">
                    {award.points}
                  </span>
                  <span className="flex size-9 items-center justify-center rounded-md border bg-secondary text-primary">
                    <Icon className="size-4" aria-hidden="true" />
                  </span>
                </div>
                <h3 className="mt-5 font-display text-base font-semibold tracking-tight">
                  {award.title}
                </h3>
                <p className="mt-2 text-sm leading-6 text-muted-foreground">
                  {award.description}
                </p>
              </article>
            )
          })}
        </div>
      </section>

      <section className="border-y bg-card/40">
        <div className="mx-auto grid max-w-6xl gap-8 px-4 py-12 sm:px-6 lg:grid-cols-[1fr_1fr] lg:py-16">
          <div>
            <Badge variant="earth">
              <Trophy className="size-3" aria-hidden="true" />
              Live standings
            </Badge>
            <h2 className="mt-4 max-w-xl text-2xl font-semibold tracking-[-0.03em] text-balance sm:text-3xl">
              Rankings arrive with the review workflow.
            </h2>
            <p className="mt-3 max-w-lg text-sm leading-6 text-muted-foreground">
              The ledger, leaderboard query, and points rules are already in the
              database schema. This page will list ranked contributors as soon
              as authentication and review endpoints ship.
            </p>
            <Button asChild variant="outline" className="mt-6">
              <Link to="/review">
                See how review works
                <ArrowRight aria-hidden="true" />
              </Link>
            </Button>
          </div>

          <Card>
            <CardHeader>
              <div className="flex items-center gap-2">
                <ShieldCheck
                  className="size-4 text-primary"
                  aria-hidden="true"
                />
                <CardTitle className="text-sm">Fair ranking rules</CardTitle>
              </div>
              <CardDescription>
                What counts toward public standings — and what never does.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <ul className="grid gap-3">
                {RULES.map((rule) => (
                  <li
                    key={rule}
                    className="flex items-start gap-2.5 text-sm leading-6 text-muted-foreground"
                  >
                    <CircleCheck
                      className="mt-0.5 size-4 shrink-0 text-primary"
                      aria-hidden="true"
                    />
                    {rule}
                  </li>
                ))}
              </ul>
            </CardContent>
          </Card>
        </div>
      </section>

      <section className="mx-auto max-w-6xl px-4 py-12 sm:px-6">
        <div className="flex flex-col gap-4 rounded-lg border bg-card p-6 shadow-hairline sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-start gap-3">
            <ListChecks
              className="mt-0.5 size-5 shrink-0 text-primary"
              aria-hidden="true"
            />
            <div>
              <h2 className="text-sm font-semibold">
                One vote per row and revision
              </h2>
              <p className="mt-1 max-w-xl text-sm leading-6 text-muted-foreground">
                Voting again updates your existing verdict. Bad verdicts need an
                issue tag so contributors know exactly what to fix.
              </p>
            </div>
          </div>
          <Button asChild variant="secondary" className="shrink-0">
            <Link to="/review">Open the review queue</Link>
          </Button>
        </div>
      </section>
    </>
  )
}
