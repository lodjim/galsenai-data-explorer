import { Check, Copy, Download, ImageOff, RotateCcw } from "lucide-react"
import { useEffect, useLayoutEffect, useRef, useState } from "react"
import { toast } from "sonner"

import type { FeatureSchema, RowData, RowMedia } from "@/api/types"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { apiUrl, mediaDownloadUrl } from "@/features/explorer/api"
import { AudioPlayer } from "@/features/explorer/audio-player"
import { copyToClipboard } from "@/lib/clipboard"
import { cn } from "@/lib/utils"

const TEXT_PREVIEW_CHARS = 180
const TEXT_PREVIEW_LINES = 3

export const FEATURE_TYPE_LABELS: Record<FeatureSchema["type"], string> = {
  string: "text",
  int: "int",
  float: "float",
  bool: "bool",
  audio: "audio",
  image: "image",
  json: "object",
  list: "list",
  class_label: "label",
  timestamp: "time",
  other: "other",
}

/** Plain-text form of a cell, used for copying. */
export function cellText(value: unknown): string {
  if (value === null || value === undefined) return ""
  if (typeof value === "string") return value
  return JSON.stringify(value, null, 2)
}

export function isCopyable(feature: FeatureSchema): boolean {
  return feature.type !== "audio" && feature.type !== "image"
}

interface CellProps {
  feature: FeatureSchema
  row: RowData
}

export function Cell({ feature, row }: CellProps) {
  const value = row.data[feature.name]
  const media = row.media[feature.name]
  const label = `${feature.name}, row ${row.row_idx}`
  const truncated = row.truncated_cells.includes(feature.name)

  if (media) {
    return <MediaCell media={media} label={label} />
  }
  if (value === null || value === undefined) {
    return (
      <span className="text-muted-foreground" aria-label="empty">
        —
      </span>
    )
  }
  switch (feature.type) {
    case "string":
    case "timestamp":
      return typeof value === "string" ? (
        <TextValue text={value} truncated={truncated} />
      ) : (
        <JsonValue value={value} truncated={truncated} />
      )
    case "int":
    case "float":
      return (
        <span className="font-mono text-xs tabular-nums">{String(value)}</span>
      )
    case "bool":
      return <span className="font-mono text-xs">{String(value)}</span>
    case "class_label": {
      const index = typeof value === "number" ? value : Number.NaN
      const labelName = feature.class_names?.[index]
      return labelName ? (
        <span>
          {labelName}{" "}
          <span className="font-mono text-[11px] text-muted-foreground">
            ({index})
          </span>
        </span>
      ) : (
        <span className="font-mono text-xs tabular-nums">{String(value)}</span>
      )
    }
    default:
      return typeof value === "string" ? (
        <TextValue text={value} truncated={truncated} />
      ) : (
        <JsonValue value={value} truncated={truncated} />
      )
  }
}

function TruncatedNote() {
  return (
    <p className="mt-1 text-[11px] text-muted-foreground">
      Shortened in the Hugging Face preview
    </p>
  )
}

export function TextValue({
  text,
  truncated = false,
}: {
  text: string
  truncated?: boolean
}) {
  const ref = useRef<HTMLParagraphElement>(null)
  const [expanded, setExpanded] = useState(false)
  // Without layout (tests, very old browsers) fall back to a length heuristic.
  const heuristic =
    text.length > TEXT_PREVIEW_CHARS ||
    text.split("\n").length > TEXT_PREVIEW_LINES
  const [overflows, setOverflows] = useState<boolean | null>(null)

  useLayoutEffect(() => {
    const element = ref.current
    if (!element || expanded) return
    const measure = () => {
      setOverflows(
        element.clientHeight > 0
          ? element.scrollHeight > element.clientHeight + 1
          : null
      )
    }
    measure()
    if (typeof ResizeObserver === "undefined") return
    const observer = new ResizeObserver(measure)
    observer.observe(element)
    return () => observer.disconnect()
  }, [text, expanded])

  const long = overflows ?? heuristic

  return (
    <div className="min-w-0">
      <p
        ref={ref}
        dir="auto"
        className={cn(
          "leading-6 break-words whitespace-pre-wrap",
          !expanded && "line-clamp-3"
        )}
      >
        {text}
      </p>
      {(long || expanded) && (
        <button
          type="button"
          aria-expanded={expanded}
          onClick={() => setExpanded((value) => !value)}
          className="mt-0.5 rounded-xs text-xs font-medium text-primary underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
        >
          {expanded ? "Show less" : "Show more"}
        </button>
      )}
      {truncated && <TruncatedNote />}
    </div>
  )
}

function summarize(value: unknown): string {
  if (Array.isArray(value)) {
    const count = `${value.length} ${value.length === 1 ? "item" : "items"}`
    const preview = JSON.stringify(value)
    return preview.length <= 48 ? preview : count
  }
  if (typeof value === "object" && value !== null) {
    const keys = Object.keys(value)
    const preview = JSON.stringify(value)
    return preview.length <= 48
      ? preview
      : `{ ${keys.slice(0, 3).join(", ")}${keys.length > 3 ? ", …" : ""} }`
  }
  return String(value)
}

export function JsonValue({
  value,
  truncated = false,
}: {
  value: unknown
  truncated?: boolean
}) {
  if (typeof value !== "object" || value === null) {
    return <span className="font-mono text-xs">{String(value)}</span>
  }
  return (
    <div className="min-w-0">
      <details className="group/json">
        <summary className="cursor-pointer rounded-xs font-mono text-xs break-all marker:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none">
          {summarize(value)}
        </summary>
        <pre
          dir="auto"
          className="mt-2 max-h-64 overflow-auto rounded-sm border bg-muted/60 p-2 font-mono text-[11px] leading-5"
        >
          {JSON.stringify(value, null, 2)}
        </pre>
      </details>
      {truncated && <TruncatedNote />}
    </div>
  )
}

function MediaCell({ media, label }: { media: RowMedia; label: string }) {
  if (media.kind === "audio") {
    return (
      <AudioPlayer
        src={apiUrl(media.url)}
        downloadUrl={mediaDownloadUrl(media.url)}
        label={label}
      />
    )
  }
  if (media.kind === "image") {
    return <ImageThumbnail media={media} label={label} />
  }
  return (
    <video
      src={apiUrl(media.url)}
      controls
      preload="none"
      aria-label={label}
      className="h-24 max-w-56 rounded-sm bg-muted"
    />
  )
}

function ImageThumbnail({ media, label }: { media: RowMedia; label: string }) {
  const [attempt, setAttempt] = useState(0)
  const [failed, setFailed] = useState(false)
  const src =
    attempt === 0 ? apiUrl(media.url) : `${apiUrl(media.url)}&retry=${attempt}`

  if (failed) {
    return (
      <div className="flex items-center gap-2 text-xs text-muted-foreground">
        <ImageOff className="size-4" aria-hidden="true" />
        <span>Image unavailable</span>
        <button
          type="button"
          aria-label={`Retry loading ${label}`}
          onClick={() => {
            setFailed(false)
            setAttempt((value) => value + 1)
          }}
          className="inline-flex h-7 items-center gap-1 rounded-sm border bg-card px-2 font-medium text-foreground hover:border-primary/50 focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
        >
          <RotateCcw className="size-3" aria-hidden="true" />
          Retry
        </button>
      </div>
    )
  }

  const size =
    media.width && media.height ? `${media.width} × ${media.height}px` : null

  return (
    <Dialog>
      <DialogTrigger asChild>
        <button
          type="button"
          aria-label={`Enlarge image: ${label}`}
          className="block overflow-hidden rounded-sm border bg-muted transition-[border-color] hover:border-primary/50 focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
        >
          <img
            src={src}
            alt=""
            loading="lazy"
            width={media.width ?? undefined}
            height={media.height ?? undefined}
            onError={() => setFailed(true)}
            className="h-16 w-auto max-w-32 object-cover"
          />
        </button>
      </DialogTrigger>
      <DialogContent className="max-w-[calc(100%-2rem)] gap-3 sm:max-w-3xl">
        <DialogTitle className="pr-8 font-mono text-sm">{label}</DialogTitle>
        <DialogDescription className="sr-only">
          Full-size image{size ? `, ${size}` : ""}
        </DialogDescription>
        <img
          src={src}
          alt={label}
          className="max-h-[70vh] w-full rounded-sm bg-muted object-contain"
        />
        <div className="flex items-center justify-between text-xs text-muted-foreground">
          <span className="font-mono tabular-nums">{size}</span>
          <a
            href={mediaDownloadUrl(media.url)}
            download
            className="inline-flex items-center gap-1.5 font-medium text-primary underline-offset-4 hover:underline"
          >
            <Download className="size-3.5" aria-hidden="true" />
            Download
          </a>
        </div>
      </DialogContent>
    </Dialog>
  )
}

export function CopyCellButton({
  value,
  label,
  className,
}: {
  value: unknown
  label: string
  className?: string
}) {
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (!copied) return
    const timer = window.setTimeout(() => setCopied(false), 1500)
    return () => window.clearTimeout(timer)
  }, [copied])

  return (
    <button
      type="button"
      onClick={() => {
        copyToClipboard(cellText(value)).then(
          () => setCopied(true),
          () => toast.error("Could not copy to the clipboard")
        )
      }}
      aria-label={copied ? `Copied ${label}` : `Copy ${label}`}
      className={cn(
        "inline-flex size-6 shrink-0 items-center justify-center rounded-sm border bg-card text-muted-foreground shadow-hairline transition-[color,opacity] hover:text-foreground focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none",
        className
      )}
    >
      {copied ? (
        <Check className="size-3 text-success" aria-hidden="true" />
      ) : (
        <Copy className="size-3" aria-hidden="true" />
      )}
    </button>
  )
}
