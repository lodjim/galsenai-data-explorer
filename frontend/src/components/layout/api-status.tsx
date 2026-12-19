import { useQuery } from "@tanstack/react-query"

import { fetchHealth } from "@/api/health"
import { queryKeys } from "@/api/query-keys"
import { Skeleton } from "@/components/ui/skeleton"
import { cn } from "@/lib/utils"

export function ApiStatus() {
  const healthQuery = useQuery({
    queryKey: queryKeys.health(),
    queryFn: fetchHealth,
    retry: false,
    staleTime: 30_000,
    refetchInterval: 60_000,
  })

  if (healthQuery.isPending) {
    return (
      <span
        className="inline-flex items-center gap-2"
        aria-label="Checking API status"
      >
        <Skeleton className="size-1.5 rounded-full" />
        <Skeleton className="h-4 w-24" />
      </span>
    )
  }

  const isOnline = healthQuery.isSuccess

  return (
    <button
      type="button"
      onClick={() => void healthQuery.refetch()}
      className="inline-flex items-center gap-2 font-mono text-[11px] text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background focus-visible:outline-none"
      title="API health from /healthz. Click to check again."
      aria-live="polite"
    >
      <span
        aria-hidden="true"
        className={cn(
          "size-1.5 rounded-full",
          isOnline ? "bg-emerald-500" : "bg-destructive",
          healthQuery.isFetching && "animate-pulse motion-reduce:animate-none"
        )}
      />
      {isOnline
        ? `API online · v${healthQuery.data.version}`
        : "API offline · click to retry"}
    </button>
  )
}
