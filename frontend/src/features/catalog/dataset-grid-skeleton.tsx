import { Skeleton } from "@/components/ui/skeleton"
import { cn } from "@/lib/utils"

interface DatasetGridSkeletonProps {
  count?: number
  className?: string
}

export function DatasetGridSkeleton({
  count = 6,
  className,
}: DatasetGridSkeletonProps) {
  const placeholders = Array.from({ length: count }, (_, index) => index)

  return (
    <div
      className={cn("grid gap-4 sm:grid-cols-2 lg:grid-cols-3", className)}
      aria-busy="true"
      aria-label="Loading datasets"
    >
      {placeholders.map((index) => (
        <div
          key={index}
          className="flex min-h-64 flex-col rounded-lg border bg-card p-5 shadow-hairline"
        >
          <div className="flex items-start justify-between gap-3">
            <div className="flex-1 space-y-2">
              <Skeleton className="h-3 w-20" />
              <Skeleton className="h-5 w-32" />
            </div>
            <Skeleton className="h-5 w-20" />
          </div>
          <div className="mt-4 space-y-2">
            <Skeleton className="h-3.5 w-full" />
            <Skeleton className="h-3.5 w-4/5" />
          </div>
          <div className="mt-4 flex flex-wrap gap-1.5">
            <Skeleton className="h-5 w-16" />
            <Skeleton className="h-5 w-20" />
            <Skeleton className="h-5 w-24" />
          </div>
          <div className="mt-auto grid grid-cols-3 gap-3 border-t pt-4">
            <div className="space-y-1.5">
              <Skeleton className="h-3 w-14" />
              <Skeleton className="h-3 w-10" />
            </div>
            <div className="space-y-1.5">
              <Skeleton className="h-3 w-10" />
              <Skeleton className="h-3 w-8" />
            </div>
            <div className="space-y-1.5">
              <Skeleton className="h-3 w-14" />
              <Skeleton className="h-3 w-8" />
            </div>
          </div>
        </div>
      ))}
    </div>
  )
}
