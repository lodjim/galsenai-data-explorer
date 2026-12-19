import { ChevronLeft, ChevronRight } from "lucide-react"

import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

type PageToken = number | "ellipsis-start" | "ellipsis-end"

function buildPageTokens(page: number, totalPages: number): PageToken[] {
  if (totalPages <= 7) {
    return Array.from({ length: totalPages }, (_, index) => index + 1)
  }

  const currentPage = Math.min(Math.max(page, 1), totalPages)
  const left = Math.max(2, Math.min(currentPage - 1, totalPages - 4))
  const right = Math.min(totalPages - 1, Math.max(currentPage + 1, 5))
  const tokens: PageToken[] = [1]

  if (left > 2) {
    tokens.push("ellipsis-start")
  }

  for (let value = left; value <= right; value += 1) {
    tokens.push(value)
  }

  if (right < totalPages - 1) {
    tokens.push("ellipsis-end")
  }

  tokens.push(totalPages)
  return tokens
}

interface PaginationProps {
  page: number
  totalPages: number
  onPageChange: (page: number) => void
  className?: string
}

export function Pagination({
  page,
  totalPages,
  onPageChange,
  className,
}: PaginationProps) {
  const safeTotal = Math.max(1, Math.floor(totalPages))
  const currentPage = Math.min(Math.max(1, Math.floor(page)), safeTotal)

  if (safeTotal <= 1) {
    return null
  }

  const tokens = buildPageTokens(currentPage, safeTotal)

  return (
    <nav
      aria-label="Pagination"
      data-slot="pagination"
      className={cn("flex items-center justify-between gap-3", className)}
    >
      <Button
        type="button"
        variant="outline"
        size="sm"
        disabled={currentPage <= 1}
        onClick={() => onPageChange(currentPage - 1)}
        aria-label="Previous page"
      >
        <ChevronLeft aria-hidden="true" />
        <span className="hidden sm:inline">Previous</span>
      </Button>

      <ol className="hidden items-center gap-1 sm:flex">
        {tokens.map((token) => {
          if (typeof token !== "number") {
            return (
              <li
                key={token}
                aria-hidden="true"
                className="px-1.5 font-mono text-xs text-muted-foreground"
              >
                …
              </li>
            )
          }

          const isCurrent = token === currentPage

          return (
            <li key={token}>
              <Button
                type="button"
                variant={isCurrent ? "default" : "ghost"}
                size="icon-sm"
                onClick={() => onPageChange(token)}
                aria-label={`Page ${token}`}
                aria-current={isCurrent ? "page" : undefined}
                className="font-mono text-xs tabular-nums"
              >
                {token}
              </Button>
            </li>
          )
        })}
      </ol>

      <p
        className="font-mono text-xs text-muted-foreground tabular-nums sm:hidden"
        aria-live="polite"
      >
        Page {currentPage} of {safeTotal}
      </p>

      <Button
        type="button"
        variant="outline"
        size="sm"
        disabled={currentPage >= safeTotal}
        onClick={() => onPageChange(currentPage + 1)}
        aria-label="Next page"
      >
        <span className="hidden sm:inline">Next</span>
        <ChevronRight aria-hidden="true" />
      </Button>
    </nav>
  )
}
