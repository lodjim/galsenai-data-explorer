import {
  Database,
  FileCheck2,
  Headphones,
  ListChecks,
  Vote,
} from "lucide-react"
import { Link } from "react-router"

import { PageHeader } from "@/components/layout/page-header"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"

const REVIEW_STEPS = [
  {
    number: "01",
    icon: Headphones,
    title: "Get a candidate row",
    description:
      "The queue picks a classified dataset and a row you have not reviewed in its current revision.",
  },
  {
    number: "02",
    icon: FileCheck2,
    title: "Check the content",
    description:
      "Listen to the clip or compare a translation pair. Flag bad audio, wrong language, cut-offs, noise, spelling, or PII.",
  },
  {
    number: "03",
    icon: Vote,
    title: "Vote with context",
    description:
      "Submit good, bad, or unsure with the revision and row hash you saw. A bad verdict needs at least one issue tag.",
  },
]

export function ReviewPage() {
  return (
    <>
      <PageHeader
        eyebrow="Review queue"
        title="Put language data to the test."
        description="Community reviewers check audio, transcripts, and translations row by row. Votes stay tied to the exact dataset revision and row hash, so stale content never skews quality."
      >
        <Button asChild variant="outline" size="sm">
          <Link to="/datasets">
            <Database aria-hidden="true" />
            Browse the catalog
          </Link>
        </Button>
      </PageHeader>

      <section className="mx-auto max-w-6xl px-4 py-10 sm:px-6 lg:py-12">
        <div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-center">
          <Badge variant="muted">Foundation stage</Badge>
          <p className="text-sm leading-6 text-muted-foreground">
            The queue endpoints are defined in the API contract. Authentication
            and review workflows connect to this page in the next milestone.
          </p>
        </div>

        <ol className="grid gap-px overflow-hidden rounded-lg border bg-border md:grid-cols-3">
          {REVIEW_STEPS.map((step) => {
            const Icon = step.icon

            return (
              <li key={step.number} className="bg-background p-6 lg:p-8">
                <div className="flex items-center justify-between">
                  <span className="font-mono text-xs text-muted-foreground">
                    {step.number}
                  </span>
                  <Icon className="size-5 text-primary" aria-hidden="true" />
                </div>
                <h2 className="mt-8 font-display text-lg font-semibold tracking-tight">
                  {step.title}
                </h2>
                <p className="mt-2 text-sm leading-6 text-muted-foreground">
                  {step.description}
                </p>
              </li>
            )
          })}
        </ol>

        <div className="mt-6 flex items-start gap-3 rounded-lg border bg-card p-5 shadow-hairline">
          <ListChecks
            className="mt-0.5 size-5 shrink-0 text-primary"
            aria-hidden="true"
          />
          <div>
            <h2 className="text-sm font-semibold">
              One vote per row and revision
            </h2>
            <p className="mt-1 max-w-3xl text-sm leading-6 text-muted-foreground">
              Voting again updates your existing verdict instead of counting
              twice. Voided votes are excluded from row quality, dispute lists,
              and contributor leaderboards.
            </p>
          </div>
        </div>
      </section>
    </>
  )
}
