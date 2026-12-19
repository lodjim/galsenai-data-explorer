import { keepPreviousData, queryOptions } from "@tanstack/react-query"

import { ApiError, api, unwrap } from "@/api/client"
import { queryKeys } from "@/api/query-keys"
import type { DatasetRowsResponse, DatasetSplitsResponse } from "@/api/types"
import { env } from "@/config/env"

export interface RowsParams {
  config: string
  split: string
  offset: number
  length: number
}

export async function getDatasetRows(
  namespace: string,
  name: string,
  params: RowsParams
): Promise<DatasetRowsResponse> {
  const result = await api.GET("/api/v1/datasets/{namespace}/{name}/rows", {
    params: { path: { namespace, name }, query: params },
  })

  return unwrap(result)
}

/** Errors that will not change on retry. */
function isPermanent(error: unknown): boolean {
  return (
    error instanceof ApiError &&
    (error.status === 400 ||
      error.status === 404 ||
      error.code === "preview_unsupported")
  )
}

export function rowsQueryOptions(
  namespace: string,
  name: string,
  params: RowsParams
) {
  return queryOptions({
    queryKey: queryKeys.datasets.rows(namespace, name, params),
    queryFn: () => getDatasetRows(namespace, name, params),
    // Keep the current page visible while the next one loads.
    placeholderData: keepPreviousData,
    // Media URLs inside rows are signed upstream; the API refreshes them, so a
    // few minutes of reuse is safe.
    staleTime: 2 * 60_000,
    retry: (failureCount, error) => !isPermanent(error) && failureCount < 2,
  })
}

export async function getDatasetSplits(
  namespace: string,
  name: string
): Promise<DatasetSplitsResponse> {
  const result = await api.GET("/api/v1/datasets/{namespace}/{name}/splits", {
    params: { path: { namespace, name } },
  })

  return unwrap(result)
}

export function splitsQueryOptions(namespace: string, name: string) {
  return queryOptions({
    queryKey: queryKeys.datasets.splits(namespace, name),
    queryFn: () => getDatasetSplits(namespace, name),
    staleTime: 10 * 60_000,
    retry: (failureCount, error) => !isPermanent(error) && failureCount < 2,
  })
}

/** Resolves a same-origin API path (such as RowMedia.url) against the API origin. */
export function apiUrl(path: string): string {
  return `${env.apiOrigin}${path}`
}

export function mediaDownloadUrl(path: string): string {
  return `${apiUrl(path)}${path.includes("?") ? "&" : "?"}download=1`
}
