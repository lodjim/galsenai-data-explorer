import {
  CheckCircle2,
  Database,
  GitPullRequest,
  ShieldCheck,
} from "lucide-react"
import { Link } from "react-router"

import { PageHeader } from "@/components/layout/page-header"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"

const SUBMISSION_STEPS = [
  {
    number: "01",
    icon: GitPullRequest,
    title: "Share the repository",
    description:
      "Send a public Hugging Face dataset URL with its languages, task categories, modalities, license, and size band.",
  },
  {
    number: "02",
    icon: ShieldCheck,
    title: "Moderators check the details",
    description:
      "We compare your metadata against the live Hugging Face snapshot, look for duplicates, and confirm the dataset is public and openly licensed.",
  },
  {
    number: "03",
    icon: CheckCircle2,
    title: "Approved datasets go live",
    description:
      "Once approved, the dataset appears in the catalog with a metadata snapshot. Requested changes can be edited and resubmitted.",
  },
]

export function ContributePage() {
  return (
    <>
      <PageHeader
        eyebrow="Contribute"
        title="Share a dataset that deserves to be found."
        description="Know an open West African language dataset? Submit it for review. Every approved entry becomes part of the shared catalog, ready for discovery and community quality checks."
      >
        <Button asChild variant="outline" size="sm">
          <Link to="/datasets">
            <Database aria-hidden="true" />
            See what is already listed
          </Link>
        </Button>
      </PageHeader>

      <section className="mx-auto max-w-6xl px-4 py-10 sm:px-6 lg:py-12">
        <div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-center">
          <Badge variant="muted">Foundation stage</Badge>
          <p className="text-sm leading-6 text-muted-foreground">
            Submission endpoints and moderation states are part of the API
            contract. The public form and account flow connect in a later
            milestone.
          </p>
        </div>

        <ol className="grid gap-px overflow-hidden rounded-lg border bg-border md:grid-cols-3">
          {SUBMISSION_STEPS.map((step) => {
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

        <div className="mt-6 rounded-lg border bg-card p-5 shadow-hairline">
          <h2 className="text-sm font-semibold">What we look for</h2>
          <ul className="mt-3 grid gap-2 text-sm leading-6 text-muted-foreground sm:grid-cols-2">
            {[
              "Publicly accessible repository on Hugging Face",
              "Clear open license and permission to list the dataset",
              "No unredacted personal or sensitive information",
              "Accurate language, task, modality, and size metadata",
            ].map((item) => (
              <li key={item} className="flex items-start gap-2">
                <span
                  className="mt-2 size-1 shrink-0 bg-primary"
                  aria-hidden="true"
                />
                {item}
              </li>
            ))}
          </ul>
        </div>
      </section>
    </>
  )
}
