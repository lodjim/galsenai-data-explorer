import type { LucideIcon } from "lucide-react"

import { Skeleton } from "@/components/ui/skeleton"
import { cn } from "@/lib/utils"

interface StatTileProps {
  label: string
  value: string
  hint?: string
  icon?: LucideIcon
  isLoading?: boolean
  className?: string
}

export function StatTile({
  label,
  value,
  hint,
  icon: Icon,
  isLoading = false,
  className,
}: StatTileProps) {
  return (
    <div
      data-slot="stat-tile"
      className={cn(
        "flex min-h-36 flex-col justify-between bg-card p-5",
        className
      )}
    >
      <div className="flex items-center justify-between gap-3">
        <p className="font-mono text-[10px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
          {label}
        </p>
        {Icon && (
          <span className="flex size-8 shrink-0 items-center justify-center rounded-sm border bg-secondary text-primary">
            <Icon className="size-4" aria-hidden="true" />
          </span>
        )}
      </div>

      <div className="mt-4" aria-busy={isLoading || undefined}>
        {isLoading ? (
          <>
            <Skeleton className="h-7.5 w-24 sm:h-9" />
            <Skeleton className="mt-2.5 h-5 w-32" />
          </>
        ) : (
          <>
            <p className="font-display text-3xl leading-none font-semibold tracking-[-0.04em] text-foreground tabular-nums sm:text-4xl">
              {value}
            </p>
            {hint && (
              <p className="mt-2.5 line-clamp-1 text-xs leading-5 text-muted-foreground">
                {hint}
              </p>
            )}
          </>
        )}
      </div>
    </div>
  )
}
