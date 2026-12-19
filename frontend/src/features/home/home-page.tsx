import { useQuery } from "@tanstack/react-query"
import {
  ArrowRight,
  ArrowUpRight,
  AudioLines,
  CheckCircle2,
  Compass,
  Database,
  Download,
  Headphones,
  Languages,
  Rows3,
  ShieldCheck,
  Upload,
  Vote,
  type LucideIcon,
} from "lucide-react"
import { Link } from "react-router"

import { ErrorState } from "@/components/states/error-state"
import { EmptyState } from "@/components/ui/empty-state"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Progress } from "@/components/ui/progress"
import { LanguageBadge } from "@/components/dataset/language-badge"
import { LicenseBadge } from "@/components/dataset/license-badge"
import { QualityBadge } from "@/components/dataset/quality-badge"
import { StatTile } from "@/components/dataset/stat-tile"
import { TaskBadge } from "@/components/dataset/task-badge"
import {
  datasetsQueryOptions,
  type DatasetListParams,
} from "@/features/catalog/api"
import { DatasetCard } from "@/features/catalog/dataset-card"
import { DatasetGridSkeleton } from "@/features/catalog/dataset-grid-skeleton"
import { platformStatsQueryOptions } from "@/features/stats/api"
import { formatCompactNumber, formatDateTime, formatNumber } from "@/lib/format"
import { cn } from "@/lib/utils"

const WAVEFORM_BARS = [
  34, 58, 82, 46, 68, 94, 62, 42, 76, 88, 54, 36, 66, 84, 48, 72, 92, 56, 38,
  64, 78, 44, 30, 52,
]

const FEATURED_QUERY: DatasetListParams = {
  featured: true,
  sort: "updated",
  page: 1,
  per_page: 3,
}

interface WorkflowStep {
  number: string
  title: string
  description: string
  linkLabel: string
  to: string
  icon: LucideIcon
}

const WORKFLOW_STEPS: readonly WorkflowStep[] = [
  {
    number: "01",
    title: "Explore",
    description:
      "Filter open datasets by language, task, modality, license, or quality. Every entry shows its source and community review coverage.",
    linkLabel: "Browse the catalog",
    to: "/datasets",
    icon: Compass,
  },
  {
    number: "02",
    title: "Download",
    description:
      "Inspect configs, splits, features, and files before you download. Media previews stay same-origin and datasets link back to Hugging Face.",
    linkLabel: "Inspect datasets",
    to: "/datasets",
    icon: Download,
  },
  {
    number: "03",
    title: "Validate",
    description:
      "Listen to a clip or compare a translation pair, then vote good, bad, or unsure. Votes roll up into row and dataset quality signals.",
    linkLabel: "Review rows",
    to: "/review",
    icon: Headphones,
  },
  {
    number: "04",
    title: "Contribute",
    description:
      "Submit a public Hugging Face repository. Moderators verify the metadata snapshot, and approved datasets join the shared catalog.",
    linkLabel: "Submit a dataset",
    to: "/contribute",
    icon: Upload,
  },
]

const QUALITY_LEVELS = [
  {
    status: "verified" as const,
    rule: "At least 3 votes and 80% approval or higher.",
  },
  {
    status: "needs_review" as const,
    rule: "At least 3 votes and approval below 50%, outside the disputed band.",
  },
  {
    status: "disputed" as const,
    rule: "At least 4 votes with approval between 40% and 60%.",
  },
  {
    status: "unrated" as const,
    rule: "Not enough evidence yet, or mixed signals from a small sample.",
  },
]

const SUBMISSION_CHECKS = [
  "Public Hugging Face repository",
  "Open license you can list",
  "Accurate languages and metadata",
] as const

function HeroVisual() {
  return (
    <div className="relative mx-auto w-full max-w-md lg:mr-0 lg:ml-auto">
      <div
        aria-hidden="true"
        className="absolute -inset-3 -z-10 rounded-2xl border border-primary/20 bg-primary/8"
      />
      <div className="rounded-xl border bg-card p-5 shadow-lift sm:p-6">
        <div className="flex items-center justify-between gap-3">
          <p className="font-mono text-[10px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
            Catalog entry · illustrative
          </p>
          <QualityBadge status="verified" />
        </div>

        <div className="mt-5 flex items-start gap-3">
          <span className="flex size-11 shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground">
            <AudioLines className="size-5" aria-hidden="true" />
          </span>
          <div className="min-w-0">
            <p className="font-mono text-[11px] text-muted-foreground">
              galsenai/
            </p>
            <h2 className="truncate font-display text-xl font-semibold tracking-tight">
              wolof-asr
            </h2>
            <p className="mt-1 text-sm leading-6 text-muted-foreground">
              Spoken Wolof clips paired with community-reviewed transcripts.
            </p>
          </div>
        </div>

        <div className="mt-4 flex flex-wrap gap-1.5">
          <LanguageBadge code="wo" name="Wolof" />
          <TaskBadge task="automatic-speech-recognition" />
          <LicenseBadge license="cc-by-4.0" />
        </div>

        <div className="mt-5 rounded-lg border bg-background p-4">
          <div className="flex items-center justify-between gap-3 font-mono text-[10px] tracking-[0.12em] text-muted-foreground uppercase">
            <span>Audio column · row 014</span>
            <span>Wolof</span>
          </div>
          <div
            className="mt-3 flex h-16 items-center gap-[3px]"
            aria-hidden="true"
          >
            {WAVEFORM_BARS.map((height, index) => (
              <span
                key={index}
                className={cn(
                  "flex-1 rounded-full",
                  index > 5 && index < 14 ? "bg-primary" : "bg-foreground/20"
                )}
                style={{ height: `${height}%` }}
              />
            ))}
          </div>
          <div className="mt-3 flex flex-wrap gap-2">
            <Badge variant="success">Good 24</Badge>
            <Badge variant="danger">Bad 3</Badge>
            <Badge variant="muted">Unsure 4</Badge>
          </div>
        </div>

        <div className="mt-5">
          <div className="flex items-center justify-between text-xs">
            <span className="text-muted-foreground">Review coverage</span>
            <span className="font-mono text-foreground">68%</span>
          </div>
          <Progress
            value={68}
            className="mt-2"
            aria-label="Example review coverage"
          />
        </div>

        <div className="mt-4 flex items-start gap-2 text-xs leading-5 text-muted-foreground">
          <ShieldCheck
            className="mt-0.5 size-3.5 shrink-0 text-primary"
            aria-hidden="true"
          />
          Votes stay tied to the dataset revision and row hash.
        </div>
      </div>
    </div>
  )
}

function PlatformStatsSection() {
  const statsQuery = useQuery(platformStatsQueryOptions())
  const stats = statsQuery.isSuccess ? statsQuery.data : undefined
  const isLoading = statsQuery.isPending

  const tiles = [
    {
      label: "Datasets",
      icon: Database,
      value: stats ? formatNumber(stats.total_datasets) : "—",
      hint: stats
        ? "Open catalog entries"
        : statsQuery.isError
          ? "Unavailable right now"
          : undefined,
    },
    {
      label: "Rows",
      icon: Rows3,
      value: stats ? formatCompactNumber(stats.total_rows) : "—",
      hint: stats
        ? "Across all dataset splits"
        : statsQuery.isError
          ? "Unavailable right now"
          : undefined,
    },
    {
      label: "Languages",
      icon: Languages,
      value: stats ? formatNumber(stats.total_languages) : "—",
      hint: stats
        ? "Represented in the catalog"
        : statsQuery.isError
          ? "Unavailable right now"
          : undefined,
    },
    {
      label: "Reviews",
      icon: Vote,
      value: stats ? formatCompactNumber(stats.total_reviews) : "—",
      hint: stats
        ? `${formatNumber(stats.total_contributors)} contributors`
        : statsQuery.isError
          ? "Unavailable right now"
          : undefined,
    },
  ]

  return (
    <section
      id="platform-stats"
      aria-labelledby="platform-stats-heading"
      className="border-b bg-card/40"
    >
      <div className="mx-auto max-w-6xl px-4 py-10 sm:px-6 lg:py-12">
        <div className="flex flex-col justify-between gap-4 lg:flex-row lg:items-end">
          <div>
            <p className="font-mono text-[11px] font-medium tracking-[0.18em] text-primary uppercase">
              Platform, right now
            </p>
            <h2
              id="platform-stats-heading"
              className="mt-2 max-w-xl text-2xl font-semibold tracking-[-0.03em] text-balance sm:text-3xl"
            >
              A living catalog of West African language data.
            </h2>
          </div>
          <p className="max-w-sm text-sm leading-6 text-muted-foreground">
            Totals update as datasets sync and community reviews come in.
          </p>
        </div>

        <div className="mt-7 grid gap-px overflow-hidden rounded-lg border bg-border shadow-hairline sm:grid-cols-2 lg:grid-cols-4">
          {tiles.map((tile) => (
            <StatTile
              key={tile.label}
              label={tile.label}
              value={tile.value}
              hint={tile.hint}
              icon={tile.icon}
              isLoading={isLoading}
            />
          ))}
        </div>

        <div className="mt-4 flex min-h-6 flex-wrap items-center justify-between gap-x-4 gap-y-2 text-xs text-muted-foreground">
          {statsQuery.isError ? (
            <p className="flex flex-wrap items-center gap-2">
              <span>Live stats are unavailable right now.</span>
              <button
                type="button"
                onClick={() => void statsQuery.refetch()}
                className="inline-flex items-center gap-1 rounded-sm font-medium text-primary underline-offset-4 outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
              >
                Retry
              </button>
            </p>
          ) : stats ? (
            <p>
              {stats.last_sync_at
                ? `Last sync ${formatDateTime(stats.last_sync_at)} · `
                : null}
              {formatNumber(stats.total_contributors)} contributors
            </p>
          ) : (
            <p>Loading live platform totals…</p>
          )}
          <p className="font-mono text-[10px] tracking-[0.12em] uppercase">
            From /api/v1/stats
          </p>
        </div>
      </div>
    </section>
  )
}

function FeaturedDatasetsSection() {
  const featuredQuery = useQuery(datasetsQueryOptions(FEATURED_QUERY))

  return (
    <section
      aria-labelledby="featured-heading"
      className="mx-auto max-w-6xl px-4 py-16 sm:px-6 lg:py-20"
    >
      <div className="flex flex-col justify-between gap-5 md:flex-row md:items-end">
        <div>
          <p className="font-mono text-[11px] font-medium tracking-[0.18em] text-primary uppercase">
            Featured
          </p>
          <h2
            id="featured-heading"
            className="mt-2 max-w-xl text-2xl font-semibold tracking-[-0.03em] text-balance sm:text-3xl"
          >
            Start with datasets the community is checking.
          </h2>
        </div>
        <Link
          to="/datasets"
          className="inline-flex w-fit items-center gap-1.5 rounded-sm text-sm font-medium text-primary underline-offset-4 outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        >
          Browse all datasets
          <ArrowRight className="size-4" aria-hidden="true" />
        </Link>
      </div>

      <div className="mt-8">
        {featuredQuery.isPending && <DatasetGridSkeleton count={3} />}

        {featuredQuery.isError && (
          <ErrorState
            title="Featured datasets could not be loaded"
            error={featuredQuery.error}
            onRetry={() => void featuredQuery.refetch()}
          />
        )}

        {featuredQuery.isSuccess && featuredQuery.data.items.length === 0 && (
          <EmptyState
            icon={Database}
            title="No featured datasets yet"
            description="The catalog is being prepared. You can browse all entries or submit a public Hugging Face dataset for review."
            action={
              <div className="flex flex-wrap justify-center gap-2">
                <Button asChild variant="outline">
                  <Link to="/datasets">Browse catalog</Link>
                </Button>
                <Button asChild>
                  <Link to="/contribute">Contribute a dataset</Link>
                </Button>
              </div>
            }
          />
        )}

        {featuredQuery.isSuccess && featuredQuery.data.items.length > 0 && (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {featuredQuery.data.items.map((dataset) => (
              <DatasetCard key={dataset.id} dataset={dataset} />
            ))}
          </div>
        )}
      </div>
    </section>
  )
}

function HowItWorksSection() {
  return (
    <section
      aria-labelledby="how-it-works-heading"
      className="border-y bg-card/40"
    >
      <div className="mx-auto max-w-6xl px-4 py-16 sm:px-6 lg:py-24">
        <div className="flex flex-col justify-between gap-5 md:flex-row md:items-end">
          <div>
            <p className="font-mono text-[11px] font-medium tracking-[0.18em] text-primary uppercase">
              How it works
            </p>
            <h2
              id="how-it-works-heading"
              className="mt-2 max-w-2xl text-2xl font-semibold tracking-[-0.03em] text-balance sm:text-3xl"
            >
              Explore, download, validate, contribute.
            </h2>
          </div>
          <p className="max-w-sm text-sm leading-6 text-muted-foreground">
            Discovery, review, and contribution all point at the same dataset
            record, so every contribution improves what the next person finds.
          </p>
        </div>

        <ol className="mt-10 grid gap-px overflow-hidden rounded-lg border bg-border sm:grid-cols-2 lg:grid-cols-4">
          {WORKFLOW_STEPS.map((step) => {
            const Icon = step.icon

            return (
              <li
                key={step.number}
                className="flex flex-col bg-background p-6 transition-colors hover:bg-card"
              >
                <div className="flex items-center justify-between">
                  <span className="font-mono text-xs text-muted-foreground">
                    {step.number}
                  </span>
                  <span className="flex size-9 items-center justify-center rounded-md border bg-card text-primary">
                    <Icon className="size-4" aria-hidden="true" />
                  </span>
                </div>
                <h3 className="mt-8 font-display text-xl font-semibold tracking-tight">
                  {step.title}
                </h3>
                <p className="mt-2 flex-1 text-sm leading-6 text-muted-foreground">
                  {step.description}
                </p>
                <Link
                  to={step.to}
                  className="mt-5 inline-flex w-fit items-center gap-1.5 rounded-sm text-sm font-medium text-primary underline-offset-4 outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
                >
                  {step.linkLabel}
                  <ArrowRight className="size-4" aria-hidden="true" />
                </Link>
              </li>
            )
          })}
        </ol>
      </div>
    </section>
  )
}

function ReviewCtaSection() {
  return (
    <section
      aria-labelledby="review-cta-heading"
      className="mx-auto max-w-6xl px-4 py-16 sm:px-6 lg:py-20"
    >
      <div className="grid gap-10 lg:grid-cols-[0.95fr_1.05fr] lg:items-center lg:gap-14">
        <div>
          <p className="font-mono text-[11px] font-medium tracking-[0.18em] text-primary uppercase">
            Community review
          </p>
          <h2
            id="review-cta-heading"
            className="mt-2 max-w-xl text-3xl font-semibold tracking-[-0.035em] text-balance sm:text-4xl"
          >
            A badge is a summary, not a verdict.
          </h2>
          <p className="mt-4 max-w-lg text-sm leading-6 text-muted-foreground sm:text-base">
            Dataset quality comes from community votes on current rows. Unsure
            votes count toward quorum without changing the approval rate, and
            coverage is always shown next to the badge.
          </p>

          <ul className="mt-6 grid gap-2 text-sm leading-6 text-muted-foreground">
            {[
              "One vote per reviewer, row, and revision",
              "Bad verdicts carry an issue tag so fixes are clear",
              "Points and quality recompute in the same transaction",
            ].map((item) => (
              <li key={item} className="flex items-start gap-2.5">
                <CheckCircle2
                  className="mt-1 size-4 shrink-0 text-primary"
                  aria-hidden="true"
                />
                {item}
              </li>
            ))}
          </ul>

          <div className="mt-7 flex flex-wrap gap-3">
            <Button asChild size="lg">
              <Link to="/review">
                <Headphones aria-hidden="true" />
                Start reviewing
              </Link>
            </Button>
            <Button asChild size="lg" variant="outline">
              <Link to="/leaderboard">
                View leaderboard
                <ArrowUpRight aria-hidden="true" />
              </Link>
            </Button>
          </div>
        </div>

        <div className="rounded-xl border bg-card p-5 shadow-card sm:p-6">
          <div className="flex items-center justify-between gap-4 border-b pb-4">
            <p className="font-mono text-[10px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
              Quality signals
            </p>
            <Badge variant="outline">Precedence order</Badge>
          </div>
          <dl className="mt-2 divide-y">
            {QUALITY_LEVELS.map((level) => (
              <div
                key={level.status}
                className="flex flex-col gap-2 py-4 sm:flex-row sm:items-start sm:gap-4"
              >
                <dt className="sm:w-36 sm:shrink-0">
                  <QualityBadge status={level.status} />
                </dt>
                <dd className="text-sm leading-6 text-muted-foreground">
                  {level.rule}
                </dd>
              </div>
            ))}
          </dl>
          <p className="border-t pt-4 text-xs leading-5 text-muted-foreground">
            Quality is computed from non-voided votes on the current dataset
            revision.
          </p>
        </div>
      </div>
    </section>
  )
}

function ContributeCtaSection() {
  return (
    <section
      aria-labelledby="contribute-cta-heading"
      className="mx-auto max-w-6xl px-4 pb-16 sm:px-6 lg:pb-24"
    >
      <div className="relative overflow-hidden rounded-xl border border-primary/20 bg-primary px-6 py-10 text-primary-foreground shadow-solid-earth sm:px-10 lg:px-12 lg:py-12">
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -top-20 -right-16 size-64 rounded-full border-[28px] border-primary-foreground/10"
        />
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -bottom-24 -left-12 size-56 rounded-full border-[20px] border-primary-foreground/10"
        />

        <div className="relative grid gap-8 lg:grid-cols-[1fr_auto] lg:items-center">
          <div>
            <p className="font-mono text-[11px] font-medium tracking-[0.18em] text-primary-foreground/80 uppercase">
              Contribute
            </p>
            <h2
              id="contribute-cta-heading"
              className="mt-2 max-w-2xl text-2xl font-semibold tracking-[-0.03em] text-balance sm:text-3xl"
            >
              Know a dataset that belongs in the catalog?
            </h2>
            <p className="mt-3 max-w-xl text-sm leading-6 text-primary-foreground/85">
              Share a public Hugging Face repository. Moderators compare your
              metadata with the live snapshot before it enters the catalog.
            </p>
            <ul className="mt-5 flex flex-wrap gap-x-5 gap-y-2 text-xs text-primary-foreground/85">
              {SUBMISSION_CHECKS.map((check) => (
                <li key={check} className="inline-flex items-center gap-1.5">
                  <CheckCircle2
                    className="size-3.5 shrink-0 text-primary-foreground"
                    aria-hidden="true"
                  />
                  {check}
                </li>
              ))}
            </ul>
          </div>

          <div className="flex flex-wrap gap-3 lg:flex-col">
            <Button
              asChild
              size="lg"
              variant="secondary"
              className="bg-background text-foreground hover:bg-background/90"
            >
              <Link to="/contribute">
                <Upload aria-hidden="true" />
                Contribute a dataset
              </Link>
            </Button>
            <Button
              asChild
              size="lg"
              variant="outline"
              className="border-primary-foreground/35 bg-transparent text-primary-foreground hover:border-primary-foreground/60 hover:bg-primary-foreground/10 hover:text-primary-foreground"
            >
              <Link to="/datasets">
                Explore the catalog
                <ArrowRight aria-hidden="true" />
              </Link>
            </Button>
          </div>
        </div>
      </div>
    </section>
  )
}

export function HomePage() {
  return (
    <>
      <section className="relative overflow-hidden border-b">
        <div
          aria-hidden="true"
          className="bg-grid pointer-events-none absolute inset-0 [mask-image:linear-gradient(to_bottom,black,transparent_92%)] opacity-60"
        />
        <div
          aria-hidden="true"
          className="bg-hero-wash pointer-events-none absolute inset-0"
        />
        <div className="relative mx-auto grid max-w-6xl gap-14 px-4 pt-14 pb-16 sm:px-6 lg:grid-cols-[1.05fr_0.95fr] lg:items-center lg:gap-12 lg:pt-20 lg:pb-24">
          <div>
            <p className="inline-flex items-center gap-2 rounded-full border bg-background/80 px-3 py-1.5 font-mono text-[10px] font-medium tracking-[0.16em] text-muted-foreground uppercase shadow-hairline backdrop-blur">
              <span className="relative flex size-1.5" aria-hidden="true">
                <span className="absolute inline-flex size-full animate-ping rounded-full bg-success opacity-60 motion-reduce:hidden" />
                <span className="relative inline-flex size-1.5 rounded-full bg-success" />
              </span>
              Open language data · West Africa
            </p>

            <h1 className="mt-6 font-display text-display-2xl text-balance text-foreground">
              Language data, checked by the people who{" "}
              <span className="relative inline-block text-primary after:absolute after:inset-x-0 after:-bottom-1 after:h-1 after:rounded-full after:bg-earth/80">
                speak it.
              </span>
            </h1>

            <p className="mt-6 max-w-xl text-body-lg text-pretty text-muted-foreground">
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

          <HeroVisual />
        </div>
      </section>

      <PlatformStatsSection />
      <FeaturedDatasetsSection />
      <HowItWorksSection />
      <ReviewCtaSection />
      <ContributeCtaSection />
    </>
  )
}
