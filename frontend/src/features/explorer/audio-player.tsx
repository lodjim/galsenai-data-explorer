import { Download, LoaderCircle, Pause, Play, RotateCcw } from "lucide-react"
import { useEffect, useRef, useState } from "react"

import { cn } from "@/lib/utils"

/** Only one clip plays at a time across the explorer. */
let activeAudio: HTMLAudioElement | null = null

export function formatClock(seconds: number | null): string {
  if (seconds === null || !Number.isFinite(seconds) || seconds < 0) {
    return "–:––"
  }
  const whole = Math.floor(seconds)
  const minutes = Math.floor(whole / 60)
  const rest = String(whole % 60).padStart(2, "0")
  return `${minutes}:${rest}`
}

type Status = "idle" | "loading" | "playing" | "paused" | "error"

interface AudioPlayerProps {
  src: string
  downloadUrl: string
  /** Accessible description of the clip, e.g. "audio, row 12". */
  label: string
  className?: string
}

export function AudioPlayer({
  src,
  downloadUrl,
  label,
  className,
}: AudioPlayerProps) {
  const audioRef = useRef<HTMLAudioElement>(null)
  const [status, setStatus] = useState<Status>("idle")
  const [current, setCurrent] = useState(0)
  const [duration, setDuration] = useState<number | null>(null)
  const [attempt, setAttempt] = useState(0)
  // Retries add a throwaway parameter so the browser does not reuse the
  // failed response.
  const source = attempt === 0 ? src : `${src}&retry=${attempt}`

  useEffect(() => {
    const audio = audioRef.current
    return () => {
      if (audio && activeAudio === audio) {
        audio.pause()
        activeAudio = null
      }
    }
  }, [])

  const toggle = () => {
    const audio = audioRef.current
    if (!audio) return
    if (!audio.paused) {
      audio.pause()
      return
    }
    if (activeAudio && activeAudio !== audio) {
      activeAudio.pause()
    }
    activeAudio = audio
    setStatus("loading")
    // play() rejects when the source fails; onError reports that case.
    audio.play().catch(() => undefined)
  }

  const retry = () => {
    setStatus("idle")
    setCurrent(0)
    setAttempt((value) => value + 1)
  }

  if (status === "error") {
    return (
      <div
        className={cn(
          "flex h-9 items-center gap-2 text-xs text-muted-foreground",
          className
        )}
      >
        <span>Audio unavailable</span>
        <button
          type="button"
          onClick={retry}
          aria-label={`Retry loading ${label}`}
          className="inline-flex h-7 items-center gap-1 rounded-sm border bg-card px-2 font-medium text-foreground transition-colors hover:border-primary/50 focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
        >
          <RotateCcw className="size-3" aria-hidden="true" />
          Retry
        </button>
      </div>
    )
  }

  const playing = status === "playing"
  const known = duration !== null && Number.isFinite(duration)

  return (
    <div
      className={cn("flex h-9 min-w-56 items-center gap-2", className)}
      data-slot="audio-player"
    >
      <audio
        key={source}
        ref={audioRef}
        src={source}
        preload="none"
        onLoadedMetadata={(event) =>
          setDuration(event.currentTarget.duration || null)
        }
        onDurationChange={(event) =>
          setDuration(event.currentTarget.duration || null)
        }
        onTimeUpdate={(event) => setCurrent(event.currentTarget.currentTime)}
        onWaiting={() => setStatus("loading")}
        onPlaying={() => setStatus("playing")}
        onPause={() => setStatus("paused")}
        onEnded={(event) => {
          setStatus("paused")
          event.currentTarget.currentTime = 0
        }}
        onError={() => setStatus("error")}
      />
      <button
        type="button"
        onClick={toggle}
        aria-label={playing ? `Pause ${label}` : `Play ${label}`}
        className="inline-flex size-8 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground transition-[background-color,scale] duration-[var(--duration-fast)] hover:bg-primary/90 focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:ring-offset-1 focus-visible:ring-offset-background focus-visible:outline-none active:scale-95"
      >
        {status === "loading" ? (
          <LoaderCircle
            className="size-3.5 animate-spin motion-reduce:animate-none"
            aria-hidden="true"
          />
        ) : playing ? (
          <Pause className="size-3.5" aria-hidden="true" />
        ) : (
          <Play className="ml-0.5 size-3.5" aria-hidden="true" />
        )}
      </button>
      <input
        type="range"
        min={0}
        max={known ? duration : 0}
        step={0.1}
        value={known ? Math.min(current, duration) : 0}
        disabled={!known}
        aria-label={`Seek ${label}`}
        aria-valuetext={`${formatClock(current)} of ${formatClock(duration)}`}
        onChange={(event) => {
          const audio = audioRef.current
          if (audio) audio.currentTime = Number(event.target.value)
        }}
        className="h-1 min-w-0 flex-1 cursor-pointer accent-primary disabled:cursor-default disabled:opacity-40"
      />
      <span className="shrink-0 font-mono text-[11px] text-muted-foreground tabular-nums">
        {formatClock(current)} / {formatClock(duration)}
      </span>
      <a
        href={downloadUrl}
        download
        aria-label={`Download ${label}`}
        className="inline-flex size-7 shrink-0 items-center justify-center rounded-sm text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
      >
        <Download className="size-3.5" aria-hidden="true" />
      </a>
    </div>
  )
}
