import { Component, type ReactNode } from "react"
import { RefreshCw, TriangleAlert } from "lucide-react"

import { BrandMark } from "@/components/layout/brand-mark"
import { Button } from "@/components/ui/button"

interface AppErrorBoundaryProps {
  children: ReactNode
}

interface AppErrorBoundaryState {
  error: Error | null
}

function reloadPage(): void {
  window.location.reload()
}

function FatalErrorFallback({ error }: { error: Error }) {
  return (
    <div className="flex min-h-svh flex-col items-center justify-center bg-background px-4 py-16 text-center text-foreground">
      <BrandMark className="size-10" />
      <p className="mt-6 font-mono text-[11px] tracking-[0.18em] text-destructive uppercase">
        Application error
      </p>
      <h1 className="mt-3 max-w-xl text-3xl font-semibold tracking-tight text-balance">
        The explorer hit an unexpected problem.
      </h1>
      <p className="mt-3 max-w-md text-sm leading-6 text-muted-foreground">
        Reload the page to start again. If the problem continues, share the
        details below with the team.
      </p>

      {import.meta.env.DEV && (
        <pre className="mt-6 max-w-2xl overflow-x-auto border bg-muted p-4 text-left font-mono text-xs text-muted-foreground">
          {error.message}
        </pre>
      )}

      <div className="mt-7 flex flex-wrap justify-center gap-2">
        <Button type="button" onClick={reloadPage}>
          <RefreshCw aria-hidden="true" />
          Reload page
        </Button>
        <Button asChild variant="outline">
          <a href="/">Back to home</a>
        </Button>
      </div>

      <TriangleAlert
        className="mt-10 size-4 text-muted-foreground"
        aria-hidden="true"
      />
    </div>
  )
}

/** Last-resort boundary for errors thrown outside the router's own error handling. */
export class AppErrorBoundary extends Component<
  AppErrorBoundaryProps,
  AppErrorBoundaryState
> {
  state: AppErrorBoundaryState = { error: null }

  static getDerivedStateFromError(error: Error): AppErrorBoundaryState {
    return { error }
  }

  render() {
    if (this.state.error) {
      return <FatalErrorFallback error={this.state.error} />
    }

    return this.props.children
  }
}
