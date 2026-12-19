import { api, unwrap } from "./client"
import type { HealthResponse } from "./types"

export async function fetchHealth(): Promise<HealthResponse> {
  const result = await api.GET("/healthz")
  return unwrap(result)
}
