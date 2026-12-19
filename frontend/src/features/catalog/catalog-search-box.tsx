import { Search, X } from "lucide-react"
import { useEffect, useId, useState } from "react"

import { Input } from "@/components/ui/input"
import { SEARCH_DEBOUNCE_MS } from "@/features/catalog/catalog-search-params"

interface CatalogSearchBoxProps {
  /** The committed query from the URL. */
  value: string
  /** Called with the trimmed query once typing pauses. */
  onCommit: (value: string) => void
}

export function CatalogSearchBox({ value, onCommit }: CatalogSearchBoxProps) {
  const inputId = useId()
  const [draft, setDraft] = useState(value)
  const [committed, setCommitted] = useState(value)

  // Follow external URL changes (back/forward, "clear all") without
  // overwriting what the user is typing, e.g. a trailing space.
  if (value !== committed) {
    setCommitted(value)
    if (value !== draft.trim()) {
      setDraft(value)
    }
  }

  useEffect(() => {
    const next = draft.trim()
    if (next === value) {
      return
    }
    const timer = window.setTimeout(() => onCommit(next), SEARCH_DEBOUNCE_MS)
    return () => window.clearTimeout(timer)
  }, [draft, value, onCommit])

  return (
    <div className="relative w-full">
      <label htmlFor={inputId} className="sr-only">
        Search datasets
      </label>
      <Search
        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
        aria-hidden="true"
      />
      <Input
        id={inputId}
        type="search"
        value={draft}
        maxLength={200}
        autoComplete="off"
        spellCheck={false}
        placeholder="Search datasets"
        onChange={(event) => setDraft(event.target.value)}
        onKeyDown={(event) => {
          if (event.key === "Enter") {
            onCommit(draft.trim())
          }
        }}
        className="pr-10 pl-9 [&::-webkit-search-cancel-button]:hidden"
      />
      {draft !== "" && (
        <button
          type="button"
          onClick={() => {
            setDraft("")
            onCommit("")
          }}
          className="absolute top-1/2 right-1.5 inline-flex size-7 -translate-y-1/2 items-center justify-center rounded-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
        >
          <X className="size-4" aria-hidden="true" />
          <span className="sr-only">Clear search</span>
        </button>
      )}
    </div>
  )
}
