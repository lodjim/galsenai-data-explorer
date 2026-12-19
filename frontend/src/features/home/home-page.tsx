import {
  ArrowRight,
  CheckCircle2,
  Database,
  Headphones,
  Upload,
  type LucideIcon,
} from "lucide-react"
import { Link } from "react-router"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

interface Workflow {
  number: string
  title: string
  description: string
  linkLabel: string
  to: string
  icon: LucideIcon
}

const WORKFLOWS: readonly Workflow[] = [
  {
    number: "01",
    title: "Browse the catalog",
    description:
      "Find speech, text, and translation datasets by language, task, modality, license, or community quality status.",
    linkLabel: "Explore datasets",
    to: "/datasets",
    icon: Database,
  },
  {
    number: "02",
    title: "Review a row",
    description:
      "Listen to a clip or read a translation pair, then vote good, bad, or unsure. Issue tags tell contributors exactly what needs fixing.",
    linkLabel: "Open the review queue",
    to: "/review",
    icon: Headphones,
  },
  {
    number: "03",
    title: "Contribute a dataset",
    description:
      "Share a public Hugging Face repository. Moderators compare your metadata against the live snapshot before it enters the catalog.",
    linkLabel: "Submit a dataset",
    to: "/contribute",
    icon: Upload,
  },
]

const QUALITY_LEVELS = [
  {
    status: "Verified",
    variant: "success" as const,
    rule: "At least 3 votes and 80% approval or higher.",
  },
  {
    status: "Disputed",
    variant: "danger" as const,
    rule: "At least 4 votes with approval between 40% and 60%.",
  },
  {
    status: "Needs review",
    variant: "warning" as const,
    rule: "At least 3 votes and approval below 50%, outside the disputed band.",
  },
  {
    status: "Unrated",
    variant: "muted" as const,
    rule: "Not enough evidence yet, or mixed signals from a small sample.",
  },
]

const WAVEFORM_BARS = [
  34, 58, 82, 46, 68, 94, 62, 42, 76, 88, 54, 36, 66, 84, 48, 72, 92, 56, 38,
  64, 78, 44, 30, 52,
]

function ReviewLoopPreview() {
  return (
    <div className="relative mx-auto w-full max-w-md lg:mr-0 lg:ml-auto">
      <div
        aria-hidden="true"
        className="absolute -inset-3 -z-10 border border-primary/25 bg-primary/10"
      />
      <div className="border bg-card shadow-[6px_6px_0_0_var(--color-primary)]">
        <div className="flex items-center justify-between gap-4 border-b px-5 py-4">
          <p className="font-mono text-[10px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
            The review loop
          </p>
          <Badge variant="outline">Preview</Badge>
        </div>

        <div className="p-5 sm:p-6">
          <div className="border bg-secondary/60 p-4">
            <div
              className="flex h-16 items-center gap-[3px]"
              aria-hidden="true"
            >
              {WAVEFORM_BARS.map((height, index) => (
                <span
                  key={index}
                  className={cn(
                    "flex-1",
                    index > 7 && index < 17 ? "bg-primary" : "bg-foreground/25"
                  )}
                  style={{ height: `${height}%` }}
                />
              ))}
            </div>
            <div className="mt-3 flex items-center justify-between font-mono text-[10px] tracking-[0.12em] text-muted-foreground uppercase">
              <span>Audio column</span>
              <span>Row preview</span>
            </div>
          </div>

          <ol className="mt-6 space-y-5">
            <li className="flex gap-4">
              <span className="font-mono text-xs text-primary">01</span>
              <div>
                <h2 className="text-sm font-semibold">Listen or read</h2>
                <p className="mt-1 text-sm leading-6 text-muted-foreground">
                  Play the row&apos;s audio clip or compare its translation
                  pair.
                </p>
              </div>
            </li>
            <li className="flex gap-4">
              <span className="font-mono text-xs text-primary">02</span>
              <div>
                <h2 className="text-sm font-semibold">Check the content</h2>
                <p className="mt-1 text-sm leading-6 text-muted-foreground">
                  Look for wrong language, cut-offs, noise, spelling, or
                  translation mistakes.
                </p>
              </div>
            </li>
            <li className="flex gap-4">
              <span className="font-mono text-xs text-primary">03</span>
              <div>
                <h2 className="text-sm font-semibold">Cast a verdict</h2>
                <p className="mt-1 text-sm leading-6 text-muted-foreground">
                  Vote good, bad, or unsure. Votes roll up into row and dataset
                  quality signals.
                </p>
              </div>
            </li>
          </ol>
        </div>
      </div>
    </div>
  )
}

export function HomePage() {
  return (
    <>
      <section className="relative overflow-hidden border-b">
        <div
          aria-hidden="true"
          className="bg-grid pointer-events-none absolute inset-0 [mask-image:linear-gradient(to_bottom,black,transparent_92%)] opacity-70"
        />
        <div className="relative mx-auto grid max-w-6xl gap-14 px-4 pt-16 pb-20 sm:px-6 lg:grid-cols-[1.08fr_0.92fr] lg:items-center lg:pt-24 lg:pb-28">
          <div>
            <p className="inline-flex items-center gap-2 border bg-background/80 px-3 py-1.5 font-mono text-[10px] font-medium tracking-[0.16em] text-muted-foreground uppercase backdrop-blur">
              <span className="size-1.5 bg-primary" aria-hidden="true" />
              Open language data · West Africa
            </p>
            <h1 className="mt-6 text-4xl leading-[1.04] font-semibold tracking-[-0.045em] text-balance sm:text-5xl lg:text-6xl">
              Language data, checked by the people who{" "}
              <span className="text-primary">speak it.</span>
            </h1>
            <p className="mt-6 max-w-xl text-base leading-7 text-pretty text-muted-foreground sm:text-lg">
              Explore open datasets for West African languages, review
              individual rows, and help communities trust the data they build
              with.
            </p>

            <div className="mt-8 flex flex-wrap gap-3">
              <Button asChild size="lg">
                <Link to="/datasets">
                  <Database aria-hidden="true" />
                  Explore datasets
                </Link>
              </Button>
              <Button asChild size="lg" variant="outline">
                <Link to="/review">
                  <Headphones aria-hidden="true" />
                  Start reviewing
                </Link>
              </Button>
            </div>

            <ul className="mt-8 flex flex-wrap gap-x-6 gap-y-2 text-xs text-muted-foreground">
              {[
                "Hugging Face catalog",
                "Row-level community review",
                "Open API contract",
              ].map((item) => (
                <li key={item} className="inline-flex items-center gap-1.5">
                  <CheckCircle2
                    className="size-3.5 text-primary"
                    aria-hidden="true"
                  />
                  {item}
                </li>
              ))}
            </ul>
          </div>

          <ReviewLoopPreview />
        </div>
      </section>

      <section className="mx-auto max-w-6xl px-4 py-16 sm:px-6 lg:py-24">
        <div className="flex flex-col justify-between gap-5 md:flex-row md:items-end">
          <div>
            <p className="font-mono text-[11px] font-medium tracking-[0.18em] text-primary uppercase">
              What you can do
            </p>
            <h2 className="mt-3 max-w-xl text-3xl font-semibold tracking-[-0.035em] text-balance sm:text-4xl">
              One catalog. Three loops.
            </h2>
          </div>
          <p className="max-w-md text-sm leading-6 text-muted-foreground">
            Discovery, review, and contribution all point at the same dataset
            record, so every contribution improves what the next person finds.
          </p>
        </div>

        <div className="mt-10 grid gap-px border bg-border md:grid-cols-3">
          {WORKFLOWS.map((workflow) => {
            const Icon = workflow.icon

            return (
              <article
                key={workflow.number}
                className="group flex flex-col bg-background p-6 transition-colors hover:bg-card lg:p-8"
              >
                <div className="flex items-center justify-between">
                  <span className="font-mono text-xs text-muted-foreground">
                    {workflow.number}
                  </span>
                  <Icon className="size-5 text-primary" aria-hidden="true" />
                </div>
                <h3 className="mt-8 text-xl font-semibold tracking-tight">
                  {workflow.title}
                </h3>
                <p className="mt-3 flex-1 text-sm leading-6 text-muted-foreground">
                  {workflow.description}
                </p>
                <Link
                  to={workflow.to}
                  className="mt-6 inline-flex w-fit items-center gap-1.5 text-sm font-medium underline-offset-4 transition-colors group-hover:text-primary group-hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
                >
                  {workflow.linkLabel}
                  <ArrowRight className="size-4" aria-hidden="true" />
                </Link>
              </article>
            )
          })}
        </div>
      </section>

      <section className="border-y bg-card/40">
        <div className="mx-auto grid max-w-6xl gap-10 px-4 py-16 sm:px-6 lg:grid-cols-[0.82fr_1.18fr] lg:gap-16 lg:py-20">
          <div>
            <p className="font-mono text-[11px] font-medium tracking-[0.18em] text-primary uppercase">
              Quality, in the open
            </p>
            <h2 className="mt-3 text-3xl font-semibold tracking-[-0.035em] text-balance sm:text-4xl">
              A badge is a summary, not a verdict.
            </h2>
            <p className="mt-4 max-w-md text-sm leading-6 text-muted-foreground">
              Dataset quality comes from community votes on current rows. Unsure
              votes count toward quorum without changing the approval rate, and
              coverage is always shown next to the badge.
            </p>
          </div>

          <dl className="grid gap-px border bg-border sm:grid-cols-2">
            {QUALITY_LEVELS.map((level) => (
              <div key={level.status} className="bg-background p-5 sm:p-6">
                <dt>
                  <Badge variant={level.variant}>{level.status}</Badge>
                </dt>
                <dd className="mt-3 text-sm leading-6 text-muted-foreground">
                  {level.rule}
                </dd>
              </div>
            ))}
          </dl>
        </div>
      </section>

      <section className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
        <div className="flex flex-col gap-6 border bg-foreground px-6 py-8 text-background sm:flex-row sm:items-center sm:justify-between sm:px-10">
          <div>
            <p className="font-mono text-[10px] tracking-[0.16em] text-background/60 uppercase">
              Know a dataset that should be here?
            </p>
            <h2 className="mt-2 max-w-xl text-2xl font-semibold tracking-tight text-balance">
              Help more West African language data get found and trusted.
            </h2>
          </div>
          <Button
            asChild
            variant="secondary"
            size="lg"
            className="shrink-0 bg-background text-foreground hover:bg-background/90"
          >
            <Link to="/contribute">
              Contribute a dataset
              <ArrowRight aria-hidden="true" />
            </Link>
          </Button>
        </div>
      </section>
    </>
  )
}
