import { FileText } from "lucide-react"
import { useId } from "react"

import { EmptyState } from "@/components/states/empty-state"

interface DatasetReadmeProps {
  /** Server-sanitized HTML (see backend internal/catalog/readme.go). */
  html: string
  hfUrl: string
}

export function DatasetReadme({ html, hfUrl }: DatasetReadmeProps) {
  const headingId = useId()

  return (
    <section aria-labelledby={headingId}>
      <h2 id={headingId} className="sr-only">
        Dataset card
      </h2>
      {html.trim() === "" ? (
        <EmptyState
          icon={FileText}
          title="No dataset card yet"
          description="The authors have not written a README for this dataset on Hugging Face."
          action={
            <a
              href={hfUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="text-sm font-medium text-primary underline-offset-4 hover:underline"
            >
              Open it on Hugging Face
            </a>
          }
        />
      ) : (
        <div
          className="readme rounded-lg border bg-card px-5 py-6 shadow-hairline sm:px-8 sm:py-8"
          // The API sanitizes this HTML with an allowlist (no scripts, event
          // handlers, iframes, or unsafe URLs) before it leaves the server.
          dangerouslySetInnerHTML={{ __html: html }}
        />
      )}
    </section>
  )
}
