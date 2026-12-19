import { Check, Copy } from "lucide-react"
import { useEffect, useState } from "react"
import { toast } from "sonner"

import { copyToClipboard } from "@/lib/clipboard"
import { cn } from "@/lib/utils"

interface CodeSnippetProps {
  code: string
  /** Accessible name for the copy button, e.g. "Python snippet". */
  label: string
  className?: string
}

export function CodeSnippet({ code, label, className }: CodeSnippetProps) {
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (!copied) {
      return
    }
    const timer = window.setTimeout(() => setCopied(false), 2000)
    return () => window.clearTimeout(timer)
  }, [copied])

  const handleCopy = async () => {
    try {
      await copyToClipboard(code)
      setCopied(true)
    } catch {
      toast.error("Could not copy to the clipboard")
    }
  }

  return (
    <div
      data-slot="code-snippet"
      className={cn(
        "group relative rounded-md border bg-muted/60 font-mono text-xs leading-5",
        className
      )}
    >
      <pre className="overflow-x-auto py-3 pr-12 pl-3.5 text-foreground">
        <code>{code}</code>
      </pre>
      <button
        type="button"
        onClick={() => void handleCopy()}
        className="absolute top-2 right-2 inline-flex size-7 items-center justify-center rounded-sm border bg-card text-muted-foreground shadow-hairline transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
      >
        {copied ? (
          <Check className="size-3.5 text-success" aria-hidden="true" />
        ) : (
          <Copy className="size-3.5" aria-hidden="true" />
        )}
        <span className="sr-only">
          {copied ? `${label} copied` : `Copy ${label}`}
        </span>
      </button>
      <span className="sr-only" role="status" aria-live="polite">
        {copied ? `${label} copied to the clipboard` : ""}
      </span>
    </div>
  )
}
