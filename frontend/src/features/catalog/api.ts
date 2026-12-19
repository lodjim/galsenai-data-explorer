import { queryOptions } from "@tanstack/react-query"

import { api, unwrap } from "@/api/client"
import { queryKeys } from "@/api/query-keys"
import type { operations } from "@/api/schema"
import type { PaginatedDatasets } from "@/api/types"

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
  })
}
