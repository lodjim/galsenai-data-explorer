import { keepPreviousData, queryOptions } from "@tanstack/react-query"

import { ApiError, api, unwrap } from "@/api/client"
import { queryKeys } from "@/api/query-keys"
import type { operations } from "@/api/schema"
import type {
  DatasetDetail,
  DatasetFacetsResponse,
  PaginatedDatasets,
} from "@/api/types"

export type DatasetListParams = NonNullable<
  operations["listDatasets"]["parameters"]["query"]
>

export async function listDatasets(
  params: DatasetListParams
): Promise<PaginatedDatasets> {
  const result = await api.GET("/api/v1/datasets", {
    params: { query: params },
  })

  return unwrap(result)
}

export function datasetsQueryOptions(params: DatasetListParams) {
  return queryOptions({
    queryKey: queryKeys.datasets.list(params),
    queryFn: () => listDatasets(params),
    // Keep the previous page on screen while the next one loads, so filter
    // and page changes never collapse the grid (no layout shift).
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  })
}

export async function getDatasetFacets(): Promise<DatasetFacetsResponse> {
  const result = await api.GET("/api/v1/datasets/facets")

  return unwrap(result)
}

export function datasetFacetsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.datasets.facets(),
    queryFn: getDatasetFacets,
    staleTime: 5 * 60_000,
  })
}

export async function getDataset(
  namespace: string,
  name: string
): Promise<DatasetDetail> {
  const result = await api.GET("/api/v1/datasets/{namespace}/{name}", {
    params: { path: { namespace, name } },
  })

  return unwrap(result)
}

export function datasetQueryOptions(namespace: string, name: string) {
  return queryOptions({
    queryKey: queryKeys.datasets.detail(namespace, name),
    queryFn: () => getDataset(namespace, name),
    staleTime: 60_000,
    // A missing dataset will not appear on retry.
    retry: (failureCount, error) =>
      !(error instanceof ApiError && error.status === 404) && failureCount < 2,
  })
}

export function datasetPath(namespace: string, name: string): string {
  return `/datasets/${encodeURIComponent(namespace)}/${encodeURIComponent(name)}`
}
