import { isRouteErrorResponse, Link, useRouteError } from "react-router"
import { RefreshCw, TriangleAlert } from "lucide-react"

import { BrandMark } from "@/components/layout/brand-mark"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"

function describeRouteError(error: unknown): string {
  if (isRouteErrorResponse(error)) {
    return typeof error.data === "string" && error.data
      ? error.data
      : `${error.status} ${error.statusText}`
  }

  if (error instanceof Error) {
    return error.message
  }

  return "An unexpected routing error occurred."
}

/** Route-level errorElement: catches render, loader, and action errors in the route tree. */
export function RouteErrorPage() {
  const error = useRouteError()
  const detail = describeRouteError(error)

  return (
    <div className="flex min-h-svh flex-col items-center justify-center bg-background px-4 py-16 text-center text-foreground">
      <BrandMark className="size-10" />
      <Badge variant="danger" className="mt-6">
        <TriangleAlert aria-hidden="true" className="size-3" />
        Route error
      </Badge>
      <h1 className="mt-4 max-w-2xl text-3xl font-semibold tracking-tight text-balance sm:text-4xl">
        This page could not be loaded.
      </h1>
      <p className="mt-3 max-w-lg text-sm leading-6 text-muted-foreground">
        The rest of the explorer is still available. Reload this page, or head
        back home and try again.
      </p>

      {import.meta.env.DEV && (
        <pre className="mt-6 max-w-2xl overflow-x-auto border bg-muted p-4 text-left font-mono text-xs whitespace-pre-wrap text-muted-foreground">
          {detail}
        </pre>
      )}

      <div className="mt-7 flex flex-wrap justify-center gap-2">
        <Button type="button" onClick={() => window.location.reload()}>
          <RefreshCw aria-hidden="true" />
          Reload page
        </Button>
        <Button asChild variant="outline">
          <Link to="/">Back to home</Link>
        </Button>
      </div>
    </div>
  )
}
