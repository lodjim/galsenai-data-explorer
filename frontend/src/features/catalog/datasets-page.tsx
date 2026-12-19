import { useQuery } from "@tanstack/react-query"
import { Database, SearchX, SlidersHorizontal, X } from "lucide-react"
import { useCallback, useId, useMemo, useRef, useState } from "react"
import { Link, useSearchParams } from "react-router"

import type { DatasetFacetsResponse, DatasetSort } from "@/api/types"
import { PageHeader } from "@/components/layout/page-header"
import { EmptyState } from "@/components/states/empty-state"
import { ErrorState } from "@/components/states/error-state"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { Pagination } from "@/components/ui/pagination"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  datasetFacetsQueryOptions,
  datasetsQueryOptions,
} from "@/features/catalog/api"
import { CatalogFilters } from "@/features/catalog/catalog-filters"
import { CatalogSearchBox } from "@/features/catalog/catalog-search-box"
import {
  EMPTY_CATALOG_STATE,
  SORT_OPTIONS,
  countActiveFilters,
  hasActiveCriteria,
  parseCatalogSearchParams,
  toCatalogSearchParams,
  toDatasetListParams,
  type CatalogState,
  type MultiFilterKey,
} from "@/features/catalog/catalog-search-params"
import { DatasetCard } from "@/features/catalog/dataset-card"
import { DatasetGridSkeleton } from "@/features/catalog/dataset-grid-skeleton"
import {
  formatLicense,
  formatModality,
  formatNumber,
  formatSizeCategory,
  formatTaskLabel,
} from "@/lib/format"
import { cn } from "@/lib/utils"
import { usePageMeta } from "@/lib/use-page-meta"

const FACET_FOR: Record<MultiFilterKey, keyof DatasetFacetsResponse> = {
  languages: "languages",
  tasks: "tasks",
  modalities: "modalities",
  licenses: "licenses",
}

const FALLBACK_LABEL: Record<MultiFilterKey, (value: string) => string> = {
  languages: (value) => value.toUpperCase(),
  tasks: formatTaskLabel,
  modalities: formatModality,
  licenses: formatLicense,
}

interface ActiveChip {
  key: string
  label: string
  remove: Partial<CatalogState>
}

function buildChips(
  state: CatalogState,
  facets: DatasetFacetsResponse | undefined
): ActiveChip[] {
  const chips: ActiveChip[] = []
  for (const key of Object.keys(FACET_FOR) as MultiFilterKey[]) {
    for (const value of state[key]) {
      const bucket = facets?.[FACET_FOR[key]].find(
        (candidate) => candidate.value === value
      )
      chips.push({
        key: `${key}:${value}`,
        label: bucket?.label ?? FALLBACK_LABEL[key](value),
        remove: {
          [key]: state[key].filter((candidate) => candidate !== value),
        },
      })
    }
  }
  if (state.size) {
    chips.push({
      key: `size:${state.size}`,
      label: formatSizeCategory(state.size),
      remove: { size: null },
    })
  }
  if (state.source) {
    chips.push({
      key: `source:${state.source}`,
      label: state.source === "galsenai" ? "GalsenAI" : "Community",
      remove: { source: null },
    })
  }
  return chips
}

export function DatasetsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const state = useMemo(
    () => parseCatalogSearchParams(searchParams),
    [searchParams]
  )
  const [filtersOpen, setFiltersOpen] = useState(false)
  const resultsRef = useRef<HTMLDivElement>(null)
  const sortId = useId()

  usePageMeta({
    title: state.q ? `“${state.q}” · Datasets` : "Datasets",
    description:
      "Browse, search, and filter open speech, text, and translation datasets for West African languages.",
  })

  const datasetsQuery = useQuery(
    datasetsQueryOptions(toDatasetListParams(state))
  )
  const facetsQuery = useQuery(datasetFacetsQueryOptions())

  const update = useCallback(
    (patch: Partial<CatalogState>, options: { replace?: boolean } = {}) => {
      const current = parseCatalogSearchParams(searchParams)
      const next: CatalogState = {
        ...current,
        ...patch,
        // Any change other than paging starts again from the first page.
        page: patch.page ?? 1,
      }
      setSearchParams(toCatalogSearchParams(next), {
        replace: options.replace,
        preventScrollReset: true,
      })
    },
    [searchParams, setSearchParams]
  )

  const commitSearch = useCallback(
    (q: string) => update({ q }, { replace: true }),
    [update]
  )

  const goToPage = (page: number) => {
    update({ page })
    const reduceMotion = window.matchMedia(
      "(prefers-reduced-motion: reduce)"
    ).matches
    resultsRef.current?.scrollIntoView({
      behavior: reduceMotion ? "auto" : "smooth",
      block: "start",
    })
  }

  const clearAll = () =>
    update({ ...EMPTY_CATALOG_STATE, sort: state.sort, q: "" })

  const activeFilterCount = countActiveFilters(state)
  const chips = buildChips(state, facetsQuery.data)
  const data = datasetsQuery.data
  const isUpdating = datasetsQuery.isFetching && datasetsQuery.isPlaceholderData

  const filters = (
    <CatalogFilters
      state={state}
      facets={facetsQuery.data}
      isLoading={facetsQuery.isPending}
      isError={facetsQuery.isError}
      onChange={(patch) => update(patch)}
    />
  )

  return (
    <>
      <PageHeader
        eyebrow="Catalog"
        title="Explore language datasets"
        description="Browse open speech, text, and translation datasets for West African languages. Every entry carries its license, source, and community review coverage."
      />

      <section
        aria-labelledby="catalog-results-heading"
        className="mx-auto max-w-6xl px-4 py-8 sm:px-6 lg:py-10"
      >
        <h2 id="catalog-results-heading" className="sr-only">
          Catalog results
        </h2>

        <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
          <div className="min-w-0 flex-1">
            <CatalogSearchBox value={state.q} onCommit={commitSearch} />
          </div>
          <div className="flex items-center gap-2">
            <Dialog open={filtersOpen} onOpenChange={setFiltersOpen}>
              <DialogTrigger asChild>
                <Button
                  type="button"
                  variant="outline"
                  className="h-10 lg:hidden"
                >
                  <SlidersHorizontal aria-hidden="true" />
                  Filters
                  {activeFilterCount > 0 && (
                    <Badge className="ml-0.5 px-1.5">{activeFilterCount}</Badge>
                  )}
                </Button>
              </DialogTrigger>
              <DialogContent className="top-0 right-0 left-auto flex h-dvh max-h-dvh w-full max-w-sm translate-x-0 translate-y-0 flex-col gap-0 overflow-hidden rounded-none p-0 data-[state=closed]:zoom-out-100 data-[state=closed]:slide-out-to-right data-[state=open]:zoom-in-100 data-[state=open]:slide-in-from-right sm:max-w-sm">
                <DialogHeader className="border-b px-5 py-4">
                  <DialogTitle>Filters</DialogTitle>
                  <DialogDescription>
                    Narrow the catalog by language, task, and more.
                  </DialogDescription>
                </DialogHeader>
                <div className="flex-1 overflow-y-auto px-5 py-5">
                  {filters}
                </div>
                <DialogFooter className="border-t px-5 py-4 sm:justify-between">
                  <Button
                    type="button"
                    variant="ghost"
                    onClick={clearAll}
                    disabled={!hasActiveCriteria(state)}
                  >
                    Clear all
                  </Button>
                  <Button type="button" onClick={() => setFiltersOpen(false)}>
                    {data
                      ? `Show ${formatNumber(data.total)} ${data.total === 1 ? "dataset" : "datasets"}`
                      : "Show results"}
                  </Button>
                </DialogFooter>
              </DialogContent>
            </Dialog>

            <label htmlFor={sortId} className="sr-only">
              Sort datasets
            </label>
            <Select
              value={state.sort}
              onValueChange={(sort) => update({ sort: sort as DatasetSort })}
            >
              <SelectTrigger id={sortId} className="h-10 w-full sm:w-48">
                <SelectValue />
              </SelectTrigger>
              <SelectContent align="end">
                {SORT_OPTIONS.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>

        <div className="mt-6 grid gap-8 lg:grid-cols-[14.5rem_minmax(0,1fr)]">
          <aside aria-label="Filters" className="hidden lg:block">
            <div className="sticky top-24 space-y-5">
              <div className="flex items-center justify-between">
                <p className="text-sm font-semibold">Filters</p>
                {hasActiveCriteria(state) && (
                  <button
                    type="button"
                    onClick={clearAll}
                    className="rounded-xs text-xs font-medium text-primary underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
                  >
                    Clear all
                  </button>
                )}
              </div>
              {filters}
            </div>
          </aside>

          <div ref={resultsRef} className="min-w-0 scroll-mt-24">
            <div className="mb-4 flex min-h-6 flex-wrap items-center justify-between gap-2 font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
              <p role="status" aria-live="polite" aria-atomic="true">
                {data
                  ? `${formatNumber(data.total)} ${data.total === 1 ? "dataset" : "datasets"}${state.q ? ` for “${state.q}”` : ""}`
                  : datasetsQuery.isPending
                    ? "Loading datasets"
                    : ""}
              </p>
              {data && data.total_pages > 1 && (
                <span>
                  Page {data.page} of {data.total_pages}
                </span>
              )}
            </div>

            {chips.length > 0 && (
              <ul
                aria-label="Active filters"
                className="mb-5 flex flex-wrap gap-2"
              >
                {chips.map((chip) => (
                  <li key={chip.key}>
                    <button
                      type="button"
                      onClick={() => update(chip.remove)}
                      className="inline-flex h-7 items-center gap-1.5 rounded-sm border bg-secondary px-2.5 text-xs font-medium text-secondary-foreground transition-colors hover:border-primary/50 focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
                    >
                      {chip.label}
                      <X className="size-3" aria-hidden="true" />
                      <span className="sr-only">Remove filter</span>
                    </button>
                  </li>
                ))}
                <li>
                  <button
                    type="button"
                    onClick={clearAll}
                    className="inline-flex h-7 items-center rounded-sm px-2 text-xs font-medium text-primary underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
                  >
                    Clear all
                  </button>
                </li>
              </ul>
            )}

            {datasetsQuery.isPending && (
              <DatasetGridSkeleton
                count={6}
                className="sm:grid-cols-2 lg:grid-cols-2 xl:grid-cols-3"
              />
            )}

            {datasetsQuery.isError && !data && (
              <ErrorState
                title="The catalog could not be loaded"
                error={datasetsQuery.error}
                onRetry={() => void datasetsQuery.refetch()}
              />
            )}

            {data && data.items.length === 0 && (
              <EmptyResults
                filtered={hasActiveCriteria(state)}
                pastEnd={data.total > 0}
                onClear={clearAll}
                onFirstPage={() => goToPage(1)}
              />
            )}

            {data && data.items.length > 0 && (
              <>
                <div
                  aria-busy={isUpdating || undefined}
                  className={cn(
                    "grid gap-4 transition-opacity duration-[var(--duration-base)] sm:grid-cols-2 xl:grid-cols-3",
                    isUpdating && "opacity-60"
                  )}
                >
                  {data.items.map((dataset) => (
                    <DatasetCard key={dataset.id} dataset={dataset} />
                  ))}
                </div>
                <Pagination
                  className="mt-8"
                  page={data.page}
                  totalPages={data.total_pages}
                  onPageChange={goToPage}
                />
              </>
            )}
          </div>
        </div>
      </section>
    </>
  )
}

function EmptyResults({
  filtered,
  pastEnd,
  onClear,
  onFirstPage,
}: {
  filtered: boolean
  pastEnd: boolean
  onClear: () => void
  onFirstPage: () => void
}) {
  if (pastEnd) {
    return (
      <EmptyState
        icon={SearchX}
        title="This page is past the end of the results"
        description="The catalog has fewer pages than this link expects."
        action={
          <Button type="button" variant="outline" onClick={onFirstPage}>
            Go to the first page
          </Button>
        }
      />
    )
  }

  if (filtered) {
    return (
      <EmptyState
        icon={SearchX}
        title="No datasets match these filters"
        description="Try a shorter search or remove a filter. If the data you need is missing, you can propose it."
        action={
          <div className="flex flex-wrap justify-center gap-2">
            <Button type="button" variant="outline" onClick={onClear}>
              Clear filters
            </Button>
            <Button asChild variant="ghost">
              <Link to="/contribute">Contribute a dataset</Link>
            </Button>
          </div>
        }
      />
    )
  }

  return (
    <EmptyState
      icon={Database}
      title="No datasets to show yet"
      description="Catalog entries will appear here after the Hugging Face sync completes. You can also submit a public dataset for review."
      action={
        <Button asChild variant="outline">
          <Link to="/contribute">Contribute a dataset</Link>
        </Button>
      }
    />
  )
}
