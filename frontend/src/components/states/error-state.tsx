import { Copy, RotateCcw, TriangleAlert } from "lucide-react"
import { toast } from "sonner"

import { ApiError, getErrorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"
import { copyToClipboard } from "@/lib/clipboard"
import { cn } from "@/lib/utils"

interface ErrorStateProps {
  title?: string
  error: unknown
  onRetry?: () => void
  className?: string
}

function resolveMessage(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message
  }

  if (error instanceof TypeError) {
    return "Could not reach the API. Check that the backend is running, then try again."
  }

  return getErrorMessage(error)
}

export function ErrorState({
  title = "Something went wrong",
  error,
  onRetry,
  className,
}: ErrorStateProps) {
  const apiError = error instanceof ApiError ? error : null
  const requestId = apiError?.requestId ?? null
  const code = apiError?.code ?? null
  const reference = requestId ?? code

  const handleCopyReference = async () => {
    if (!reference) {
      return
    }

    try {
      await copyToClipboard(reference)
      toast.success("Request reference copied")
    } catch {
      toast.error("Could not copy the reference")
    }
  }

  return (
    <div
      role="alert"
      className={cn(
        "flex flex-col gap-4 rounded-lg border border-destructive/30 bg-destructive/5 p-5 sm:flex-row sm:items-start sm:p-6",
        className
      )}
    >
      <span className="flex size-10 shrink-0 items-center justify-center rounded-md border border-destructive/30 bg-background text-destructive">
        <TriangleAlert className="size-5" aria-hidden="true" />
      </span>

      <div className="min-w-0 flex-1">
        <h2 className="text-base font-semibold tracking-tight">{title}</h2>
        <p className="mt-1 text-sm leading-6 text-muted-foreground">
          {resolveMessage(error)}
        </p>

        {(code || requestId) && (
          <dl className="mt-3 flex flex-wrap gap-x-5 gap-y-1 font-mono text-[11px] text-muted-foreground">
            {code && (
              <div className="flex gap-1.5">
                <dt>code</dt>
                <dd className="text-foreground">{code}</dd>
              </div>
            )}
            {requestId && (
              <div className="flex min-w-0 gap-1.5">
                <dt>request</dt>
                <dd className="truncate text-foreground">{requestId}</dd>
              </div>
            )}
          </dl>
        )}

        {(onRetry || reference) && (
          <div className="mt-4 flex flex-wrap gap-2">
            {onRetry && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={onRetry}
              >
                <RotateCcw aria-hidden="true" />
                Try again
              </Button>
            )}
            {reference && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onClick={() => void handleCopyReference()}
              >
                <Copy aria-hidden="true" />
                Copy reference
              </Button>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
