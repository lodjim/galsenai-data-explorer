import { useQuery } from "@tanstack/react-query"
import {
  ArrowLeft,
  CalendarClock,
  ChevronRight,
  Download,
  ExternalLink,
  Heart,
  Link2,
  SearchX,
  Vote,
} from "lucide-react"
import { Link, NavLink, useParams } from "react-router"
import { toast } from "sonner"

import { ApiError } from "@/api/client"
import type { DatasetDetail } from "@/api/types"
import { LanguageBadge } from "@/components/dataset/language-badge"
import { LicenseBadge } from "@/components/dataset/license-badge"
import { TaskBadge } from "@/components/dataset/task-badge"
import { EmptyState } from "@/components/states/empty-state"
import { ErrorState } from "@/components/states/error-state"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { datasetPath, datasetQueryOptions } from "@/features/catalog/api"
import { DatasetExplorerSlot } from "@/features/catalog/dataset-explorer-slot"
import { DatasetQualitySummaryCard } from "@/features/catalog/dataset-quality-summary"
import { DatasetReadme } from "@/features/catalog/dataset-readme"
import { DatasetSchema } from "@/features/catalog/dataset-schema"
import { DownloadPanel } from "@/features/catalog/download-panel"
import { copyToClipboard } from "@/lib/clipboard"
import {
  formatBytes,
  formatCompactNumber,
  formatDate,
  formatModality,
  formatNumber,
  formatSizeCategory,
} from "@/lib/format"
import { cn } from "@/lib/utils"
import { usePageMeta } from "@/lib/use-page-meta"

export const DATASET_TABS = [
  { id: "overview", label: "Overview", segment: "" },
  { id: "explorer", label: "Data Explorer", segment: "explorer" },
  { id: "quality", label: "Quality", segment: "quality" },
] as const

type DatasetTab = (typeof DATASET_TABS)[number]["id"]

function resolveTab(segment: string | undefined): DatasetTab | null {
  if (!segment) {
    return "overview"
  }
  const tab = DATASET_TABS.find(
    (candidate) => candidate.segment !== "" && candidate.segment === segment
  )
  return tab ? tab.id : null
}

export function DatasetDetailPage() {
  const params = useParams()
  const namespace = params.namespace ?? ""
  const name = params.name ?? ""
  const tab = resolveTab(params.tab)
  const query = useQuery(datasetQueryOptions(namespace, name))
  const dataset = query.data

  usePageMeta({
    title: dataset ? dataset.id : `${namespace}/${name}`,
    description:
      dataset?.description ??
      `Explore the ${namespace}/${name} dataset: metadata, splits, files, and community quality.`,
  })

  const isNotFound =
    tab === null ||
    (query.error instanceof ApiError && query.error.status === 404)

  return (
    <>
      <div className="border-b bg-card/60">
        <div className="mx-auto max-w-6xl px-4 pt-6 pb-0 sm:px-6">
          <Breadcrumbs namespace={namespace} name={name} />
          {dataset ? (
            <DatasetHeader dataset={dataset} />
          ) : (
            <HeaderSkeleton namespace={namespace} name={name} />
          )}
          {!isNotFound && (
            <TabNav namespace={namespace} name={name} active={tab} />
          )}
        </div>
      </div>

      <div className="mx-auto max-w-6xl px-4 py-8 sm:px-6 lg:py-10">
        {isNotFound ? (
          <EmptyState
            icon={SearchX}
            title={
              tab === null ? "This page does not exist" : "Dataset not found"
            }
            description={
              tab === null
                ? "This dataset has no such section."
                : `${namespace}/${name} is not in the catalog. It may have been removed from Hugging Face or made private.`
            }
            action={
              <Button asChild variant="outline">
                <Link
                  to={tab === null ? datasetPath(namespace, name) : "/datasets"}
                >
                  <ArrowLeft aria-hidden="true" />
                  {tab === null ? "Back to the dataset" : "Back to the catalog"}
                </Link>
              </Button>
            }
          />
        ) : query.isError ? (
          <ErrorState
            title="This dataset could not be loaded"
            error={query.error}
            onRetry={() => void query.refetch()}
          />
        ) : !dataset ? (
          <BodySkeleton />
        ) : tab === "explorer" ? (
          <DatasetExplorerSlot dataset={dataset} />
        ) : tab === "quality" ? (
          <div className="max-w-2xl">
            <DatasetQualitySummaryCard quality={dataset.quality} detailed />
          </div>
        ) : (
          <Overview dataset={dataset} />
        )}
      </div>
    </>
  )
}

function Breadcrumbs({ namespace, name }: { namespace: string; name: string }) {
  return (
    <nav aria-label="Breadcrumb">
      <ol className="flex min-w-0 items-center gap-1.5 font-mono text-[11px] text-muted-foreground">
        <li>
          <Link
            to="/datasets"
            className="rounded-xs hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
          >
            Datasets
          </Link>
        </li>
        <li aria-hidden="true">
          <ChevronRight className="size-3" />
        </li>
        <li className="truncate">{namespace}</li>
        <li aria-hidden="true">
          <ChevronRight className="size-3" />
        </li>
        <li aria-current="page" className="truncate text-foreground">
          {name}
        </li>
      </ol>
    </nav>
  )
}

function DatasetHeader({ dataset }: { dataset: DatasetDetail }) {
  const canReview = dataset.review_kind !== "none"

  const share = async () => {
    try {
      await copyToClipboard(
        window.location.origin + datasetPath(dataset.namespace, dataset.name)
      )
      toast.success("Link copied")
    } catch {
      toast.error("Could not copy the link")
    }
  }

  return (
    <div className="mt-5 flex flex-col gap-6 lg:flex-row lg:items-end lg:justify-between">
      <div className="min-w-0">
        <p className="font-mono text-xs text-muted-foreground">
          {dataset.namespace}/
        </p>
        <h1 className="mt-1 text-3xl font-semibold tracking-[-0.035em] break-words sm:text-4xl">
          {dataset.name}
        </h1>
        {dataset.description && (
          <p className="mt-3 max-w-3xl text-base leading-7 text-pretty text-muted-foreground">
            {dataset.description}
          </p>
        )}
        <div className="mt-4 flex flex-wrap gap-1.5">
          <Badge variant={dataset.source === "galsenai" ? "default" : "earth"}>
            {dataset.source === "galsenai" ? "GalsenAI" : "Community"}
          </Badge>
          {dataset.languages.map((language) => (
            <LanguageBadge
              key={language.code}
              code={language.code}
              name={language.name}
            />
          ))}
          {dataset.task_categories.map((task) => (
            <TaskBadge key={task} task={task} />
          ))}
          {dataset.modalities.map((modality) => (
            <Badge
              key={modality}
              variant="outline"
              className="font-sans tracking-normal normal-case"
            >
              {formatModality(modality)}
            </Badge>
          ))}
          <LicenseBadge license={dataset.license} />
        </div>
        <dl className="mt-4 flex flex-wrap gap-x-5 gap-y-2 text-xs text-muted-foreground">
          <div className="flex items-center gap-1.5">
            <dt>
              <Download className="size-3.5" aria-hidden="true" />
              <span className="sr-only">Downloads</span>
            </dt>
            <dd className="font-mono text-foreground tabular-nums">
              {formatCompactNumber(dataset.downloads)}
              <span className="font-sans text-muted-foreground">
                {" "}
                downloads
              </span>
            </dd>
          </div>
          <div className="flex items-center gap-1.5">
            <dt>
              <Heart className="size-3.5" aria-hidden="true" />
              <span className="sr-only">Likes</span>
            </dt>
            <dd className="font-mono text-foreground tabular-nums">
              {formatNumber(dataset.likes)}
              <span className="font-sans text-muted-foreground"> likes</span>
            </dd>
          </div>
          <div className="flex items-center gap-1.5">
            <dt>
              <CalendarClock className="size-3.5" aria-hidden="true" />
              <span className="sr-only">Last updated</span>
            </dt>
            <dd>
              Updated {formatDate(dataset.last_modified ?? dataset.updated_at)}
            </dd>
          </div>
        </dl>
      </div>

      <div className="flex shrink-0 flex-wrap gap-2">
        <Button asChild variant="outline" size="sm">
          <a href={dataset.hf_url} target="_blank" rel="noopener noreferrer">
            <ExternalLink aria-hidden="true" />
            Hugging Face
          </a>
        </Button>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => void share()}
        >
          <Link2 aria-hidden="true" />
          Share
        </Button>
        {canReview && (
          <Button asChild size="sm">
            <Link to={`/review?dataset=${encodeURIComponent(dataset.id)}`}>
              <Vote aria-hidden="true" />
              Review this dataset
            </Link>
          </Button>
        )}
      </div>
    </div>
  )
}

function TabNav({
  namespace,
  name,
  active,
}: {
  namespace: string
  name: string
  active: DatasetTab | null
}) {
  const base = datasetPath(namespace, name)

  return (
    <nav aria-label="Dataset sections" className="mt-6 -mb-px overflow-x-auto">
      <ul className="flex min-w-max gap-1">
        {DATASET_TABS.map((tab) => (
          <li key={tab.id}>
            <NavLink
              to={tab.segment ? `${base}/${tab.segment}` : base}
              end
              preventScrollReset
              aria-current={active === tab.id ? "page" : undefined}
              className={cn(
                "inline-flex h-10 items-center border-b-2 px-3 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none",
                active === tab.id
                  ? "border-primary text-foreground"
                  : "border-transparent text-muted-foreground hover:text-foreground"
              )}
            >
              {tab.label}
            </NavLink>
          </li>
        ))}
      </ul>
    </nav>
  )
}

function Overview({ dataset }: { dataset: DatasetDetail }) {
  const totalRows = dataset.configs.reduce(
    (sum, config) =>
      sum +
      config.splits.reduce((inner, split) => inner + split.num_examples, 0),
    0
  )

  return (
    <div className="grid grid-cols-1 gap-8 lg:grid-cols-[minmax(0,1fr)_21rem]">
      {/* The sidebar comes first in the DOM so phones see how to use the data
          before a long README; on large screens it sits on the right. */}
      <aside className="space-y-5 lg:order-last">
        <DownloadPanel dataset={dataset} />
        <section
          aria-labelledby="dataset-facts-heading"
          className="rounded-lg border bg-card p-5 shadow-hairline"
        >
          <h2
            id="dataset-facts-heading"
            className="text-base font-semibold tracking-tight"
          >
            Details
          </h2>
          <dl className="mt-3 divide-y text-sm">
            <Fact
              label="Rows"
              value={
                totalRows > 0
                  ? formatNumber(totalRows)
                  : formatSizeCategory(dataset.size_category)
              }
            />
            <Fact label="Size" value={formatBytes(dataset.size_bytes)} />
            <Fact label="Files" value={formatNumber(dataset.files.length)} />
            <Fact
              label="Configs"
              value={formatNumber(dataset.configs.length)}
            />
            <Fact
              label="Last modified"
              value={formatDate(dataset.last_modified)}
            />
            <Fact
              label="In catalog since"
              value={formatDate(dataset.created_at)}
            />
          </dl>
          {dataset.tags.length > 0 && (
            <ul className="mt-3 flex flex-wrap gap-1.5 border-t pt-3">
              {dataset.tags.slice(0, 12).map((tag) => (
                <li key={tag}>
                  <Badge
                    variant="muted"
                    className="font-sans tracking-normal normal-case"
                  >
                    {tag}
                  </Badge>
                </li>
              ))}
            </ul>
          )}
        </section>
        <DatasetQualitySummaryCard quality={dataset.quality} />
      </aside>

      <div className="min-w-0 space-y-10">
        <DatasetReadme html={dataset.readme_html} hfUrl={dataset.hf_url} />
        <DatasetSchema configs={dataset.configs} />
      </div>
    </div>
  )
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-center justify-between gap-3 py-2">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="text-right font-mono text-xs tabular-nums">{value}</dd>
    </div>
  )
}

function HeaderSkeleton({
  namespace,
  name,
}: {
  namespace: string
  name: string
}) {
  // Real identifiers from the URL keep the header height stable while loading.
  return (
    <div className="mt-5" aria-busy="true">
      <p className="font-mono text-xs text-muted-foreground">{namespace}/</p>
      <h1 className="mt-1 text-3xl font-semibold tracking-[-0.035em] break-words sm:text-4xl">
        {name}
      </h1>
      <Skeleton className="mt-4 h-5 w-full max-w-xl" />
      <div className="mt-4 flex gap-1.5">
        <Skeleton className="h-5 w-20" />
        <Skeleton className="h-5 w-16" />
        <Skeleton className="h-5 w-24" />
      </div>
      <Skeleton className="mt-4 h-4 w-64" />
    </div>
  )
}

function BodySkeleton() {
  return (
    <div
      className="grid grid-cols-1 gap-8 lg:grid-cols-[minmax(0,1fr)_21rem]"
      aria-busy="true"
      aria-label="Loading dataset"
    >
      <div className="space-y-5 lg:order-last">
        <Skeleton className="h-72 w-full" />
        <Skeleton className="h-56 w-full" />
      </div>
      <Skeleton className="h-[32rem] w-full" />
    </div>
  )
}
