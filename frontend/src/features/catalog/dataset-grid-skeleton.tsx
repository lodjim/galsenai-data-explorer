import { Skeleton } from "@/components/ui/skeleton"

const PLACEHOLDER_CARDS = Array.from({ length: 6 }, (_, index) => index)

export function DatasetGridSkeleton() {
  return (
    <div
      className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
      aria-busy="true"
      aria-label="Loading datasets"
    >
      {PLACEHOLDER_CARDS.map((index) => (
        <div key={index} className="flex flex-col border bg-card p-5">
          <div className="flex items-start justify-between gap-3">
            <div className="flex-1 space-y-2">
              <Skeleton className="h-3 w-20" />
              <Skeleton className="h-5 w-32" />
            </div>
            <Skeleton className="h-5 w-20" />
          </div>
          <div className="mt-5 space-y-2">
            <Skeleton className="h-3.5 w-full" />
            <Skeleton className="h-3.5 w-4/5" />
          </div>
          <div className="mt-5 flex gap-1.5">
            <Skeleton className="h-5 w-16" />
            <Skeleton className="h-5 w-24" />
          </div>
          <div className="mt-6 grid grid-cols-3 gap-3 border-t pt-4">
            <Skeleton className="h-7 w-full" />
            <Skeleton className="h-7 w-full" />
            <Skeleton className="h-7 w-full" />
          </div>
        </div>
      ))}
    </div>
  )
}
