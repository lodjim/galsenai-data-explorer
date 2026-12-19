import { useId } from "react"

import type { DatasetQualitySummary } from "@/api/types"
import { QualityBadge } from "@/components/dataset/quality-badge"
import { Progress } from "@/components/ui/progress"
import { formatNumber } from "@/lib/format"

function percent(value: number | null | undefined): string {
  return value === null || value === undefined
    ? "—"
    : `${Math.round(value * 100)}%`
}

export function DatasetQualitySummaryCard({
  quality,
  detailed = false,
}: {
  quality: DatasetQualitySummary
  detailed?: boolean
}) {
  const headingId = useId()
  const totalVotes =
    quality.votes_good + quality.votes_bad + quality.votes_unsure

  return (
    <section
      aria-labelledby={headingId}
      className="rounded-lg border bg-card p-5 shadow-hairline"
    >
      <div className="flex items-center justify-between gap-3">
        <h2 id={headingId} className="text-base font-semibold tracking-tight">
          Community quality
        </h2>
        <QualityBadge status={quality.status} />
      </div>

      <div className="mt-4">
        <div className="flex items-baseline justify-between text-xs">
          <span className="text-muted-foreground">Review coverage</span>
          <span className="font-mono tabular-nums">
            {percent(quality.coverage)}
          </span>
        </div>
        <Progress
          value={Math.round(quality.coverage * 100)}
          className="mt-1.5"
          aria-label="Review coverage"
        />
        <p className="mt-1.5 font-mono text-[11px] text-muted-foreground tabular-nums">
          {formatNumber(quality.reviewed_rows)} of{" "}
          {formatNumber(quality.total_rows)} rows reviewed
        </p>
      </div>

      <dl className="mt-4 grid grid-cols-2 gap-3 border-t pt-4 text-xs">
        <div>
          <dt className="text-muted-foreground">Approval</dt>
          <dd className="mt-1 font-mono text-sm tabular-nums">
            {percent(quality.approval_rate)}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Votes</dt>
          <dd className="mt-1 font-mono text-sm tabular-nums">
            {formatNumber(totalVotes)}
          </dd>
        </div>
        {detailed && (
          <>
            <div>
              <dt className="text-muted-foreground">Good / bad / unsure</dt>
              <dd className="mt-1 font-mono text-sm tabular-nums">
                {formatNumber(quality.votes_good)} /{" "}
                {formatNumber(quality.votes_bad)} /{" "}
                {formatNumber(quality.votes_unsure)}
              </dd>
            </div>
            <div>
              <dt className="text-muted-foreground">
                Score (Wilson lower bound)
              </dt>
              <dd className="mt-1 font-mono text-sm tabular-nums">
                {percent(quality.wilson_lower_bound)}
              </dd>
            </div>
          </>
        )}
      </dl>

      {totalVotes === 0 && (
        <p className="mt-4 text-xs leading-5 text-muted-foreground">
          Nobody has reviewed rows of this dataset yet. Community review opens
          with accounts.
        </p>
      )}
    </section>
  )
}
