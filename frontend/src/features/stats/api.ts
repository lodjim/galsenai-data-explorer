import { queryOptions } from "@tanstack/react-query"

import { api, unwrap } from "@/api/client"
import { queryKeys } from "@/api/query-keys"
import type { PlatformStats } from "@/api/types"

export async function getPlatformStats(): Promise<PlatformStats> {
  const result = await api.GET("/api/v1/stats")

  return unwrap(result)
}

export function platformStatsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.stats(),
    queryFn: getPlatformStats,
    staleTime: 60_000,
  })
}
