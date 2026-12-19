import { Download, ExternalLink, FileText, Scale } from "lucide-react"
import { useId, useState } from "react"

import type { DatasetDetail } from "@/api/types"
import { Button } from "@/components/ui/button"
import { CodeSnippet } from "@/components/ui/code-snippet"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { buildUsageSnippets } from "@/features/catalog/usage-snippets"
import { formatBytes, formatLicense } from "@/lib/format"

const VISIBLE_FILES = 6

export function DownloadPanel({ dataset }: { dataset: DatasetDetail }) {
  const headingId = useId()
  const snippets = buildUsageSnippets(dataset)
  const [showAllFiles, setShowAllFiles] = useState(false)
  // Hide repo plumbing; the README is already rendered on the page.
  const files = dataset.files.filter((file) => file.path !== ".gitattributes")
  const visibleFiles = showAllFiles ? files : files.slice(0, VISIBLE_FILES)

  return (
    <section
      aria-labelledby={headingId}
      className="rounded-lg border bg-card p-5 shadow-hairline"
    >
      <h2 id={headingId} className="text-base font-semibold tracking-tight">
        Use this dataset
      </h2>
      <p className="mt-1 text-sm leading-6 text-muted-foreground">
        Files are hosted on Hugging Face. Downloads go straight to the Hub.
      </p>

      <Button asChild className="mt-4 w-full">
        <a href={dataset.hf_url} target="_blank" rel="noopener noreferrer">
          <Download aria-hidden="true" />
          Download from Hugging Face
          <ExternalLink className="ml-auto opacity-70" aria-hidden="true" />
        </a>
      </Button>

      <Tabs defaultValue={snippets[0]?.id} className="mt-5">
        <TabsList className="w-full" aria-label="Code snippets">
          {snippets.map((snippet) => (
            <TabsTrigger key={snippet.id} value={snippet.id} className="flex-1">
              {snippet.title}
            </TabsTrigger>
          ))}
        </TabsList>
        {snippets.map((snippet) => (
          <TabsContent key={snippet.id} value={snippet.id} className="mt-3">
            <p className="mb-2 text-xs leading-5 text-muted-foreground">
              {snippet.description}
            </p>
            <CodeSnippet
              code={snippet.code}
              label={`${snippet.title} snippet`}
            />
          </TabsContent>
        ))}
      </Tabs>

      {files.length > 0 && (
        <div className="mt-5 border-t pt-4">
          <h3 className="font-mono text-[10px] font-semibold tracking-[0.16em] text-muted-foreground uppercase">
            Files ({files.length})
          </h3>
          <ul className="mt-2 divide-y">
            {visibleFiles.map((file) => (
              <li key={file.path}>
                <a
                  href={file.download_url}
                  rel="nofollow"
                  className="flex min-h-10 items-center gap-2.5 rounded-xs py-2 text-sm transition-colors hover:text-primary focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
                >
                  <FileText
                    className="size-4 shrink-0 text-muted-foreground"
                    aria-hidden="true"
                  />
                  <span
                    className="min-w-0 flex-1 truncate font-mono text-xs"
                    title={file.path}
                  >
                    {file.path}
                  </span>
                  <span className="shrink-0 font-mono text-[11px] text-muted-foreground tabular-nums">
                    {formatBytes(file.size_bytes)}
                  </span>
                  <span className="sr-only">Download {file.path}</span>
                </a>
              </li>
            ))}
          </ul>
          {files.length > VISIBLE_FILES && (
            <button
              type="button"
              aria-expanded={showAllFiles}
              onClick={() => setShowAllFiles((value) => !value)}
              className="mt-2 rounded-xs text-xs font-medium text-primary underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
            >
              {showAllFiles
                ? "Show fewer files"
                : `Show all ${files.length} files`}
            </button>
          )}
        </div>
      )}

      <div className="mt-5 flex gap-2.5 border-t pt-4 text-xs leading-5 text-muted-foreground">
        <Scale
          className="mt-0.5 size-3.5 shrink-0 text-earth"
          aria-hidden="true"
        />
        <p>
          Licensed under{" "}
          <span className="font-medium text-foreground">
            {formatLicense(dataset.license)}
          </span>
          . Check the dataset card for attribution and usage terms before
          redistributing.
        </p>
      </div>

      {dataset.citation && (
        <div className="mt-4">
          <h3 className="mb-2 font-mono text-[10px] font-semibold tracking-[0.16em] text-muted-foreground uppercase">
            Citation
          </h3>
          <CodeSnippet code={dataset.citation} label="BibTeX citation" />
        </div>
      )}
    </section>
  )
}
