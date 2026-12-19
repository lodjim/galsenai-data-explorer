import { useQuery } from "@tanstack/react-query"
import { Database } from "lucide-react"
import { Link } from "react-router"

import { PageHeader } from "@/components/layout/page-header"
import { EmptyState } from "@/components/states/empty-state"
import { ErrorState } from "@/components/states/error-state"
import { Button } from "@/components/ui/button"
import {
  datasetsQueryOptions,
  type DatasetListParams,
} from "@/features/catalog/api"
import { DatasetCard } from "@/features/catalog/dataset-card"
import { DatasetGridSkeleton } from "@/features/catalog/dataset-grid-skeleton"
import { formatNumber } from "@/lib/format"

const DEFAULT_DATASET_QUERY: DatasetListParams = {
  page: 1,
  per_page: 12,
  sort: "updated",
}

export function DatasetsPage() {
  const datasetsQuery = useQuery(datasetsQueryOptions(DEFAULT_DATASET_QUERY))

  return (
    <>
      <PageHeader
        eyebrow="Catalog"
        title="Explore language datasets"
        description="Browse open speech, text, and translation datasets for West African languages. Every entry carries its license, source, and community review coverage."
      />

      <section
        aria-labelledby="catalog-results-heading"
        className="mx-auto max-w-6xl px-4 py-10 sm:px-6 lg:py-12"
      >
        <h2 id="catalog-results-heading" className="sr-only">
          Catalog results
        </h2>
        {datasetsQuery.isPending && <DatasetGridSkeleton />}

        {datasetsQuery.isError && (
          <ErrorState
            title="The catalog could not be loaded"
            error={datasetsQuery.error}
            onRetry={() => void datasetsQuery.refetch()}
          />
        )}

        {datasetsQuery.isSuccess && datasetsQuery.data.items.length === 0 && (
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
        )}

        {datasetsQuery.isSuccess && datasetsQuery.data.items.length > 0 && (
          <>
            <div className="mb-5 flex flex-wrap items-center justify-between gap-2 font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
              <span>{formatNumber(datasetsQuery.data.total)} datasets</span>
              <span>
                Page {datasetsQuery.data.page} of{" "}
                {Math.max(datasetsQuery.data.total_pages, 1)}
              </span>
            </div>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {datasetsQuery.data.items.map((dataset) => (
                <DatasetCard key={dataset.id} dataset={dataset} />
              ))}
            </div>
          </>
        )}
      </section>
    </>
  )
}
