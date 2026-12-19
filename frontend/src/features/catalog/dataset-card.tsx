import { Link } from "react-router"

import type { DatasetSummary } from "@/api/types"
import { QualityBadge } from "@/components/quality-badge"
import { Badge } from "@/components/ui/badge"
import { formatCompactNumber, formatTaskLabel } from "@/lib/format"

export function DatasetCard({ dataset }: { dataset: DatasetSummary }) {
  const href = `/datasets/${encodeURIComponent(dataset.namespace)}/${encodeURIComponent(dataset.name)}`
  const visibleLanguages = dataset.languages.slice(0, 3)
  const extraLanguages = dataset.languages.length - visibleLanguages.length
  const primaryTask = dataset.task_categories[0]

  return (
    <article className="relative flex h-full flex-col border bg-card p-5 transition-colors focus-within:border-primary/60 hover:border-primary/60">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="truncate font-mono text-[11px] text-muted-foreground">
            {dataset.namespace}/
          </p>
          <h2 className="mt-0.5 truncate text-lg font-semibold tracking-tight">
            <Link
              to={href}
              aria-label={`View dataset ${dataset.namespace}/${dataset.name}`}
              className="outline-none after:absolute after:inset-0 focus-visible:underline focus-visible:decoration-primary focus-visible:underline-offset-4"
            >
              {dataset.name}
            </Link>
          </h2>
        </div>
        <QualityBadge status={dataset.quality.status} />
      </div>

      <p className="mt-3 line-clamp-2 min-h-12 text-sm leading-6 text-muted-foreground">
        {dataset.description ??
          "No description has been added for this dataset yet."}
      </p>

      <div className="mt-4 flex flex-wrap gap-1.5">
        {visibleLanguages.map((language) => (
          <Badge key={language.code} variant="outline">
            {language.name}
          </Badge>
        ))}
        {extraLanguages > 0 && (
          <Badge variant="muted">+{extraLanguages} more</Badge>
        )}
        {primaryTask && (
          <Badge variant="secondary">{formatTaskLabel(primaryTask)}</Badge>
        )}
      </div>

      <dl className="mt-auto grid grid-cols-3 gap-3 border-t pt-4 text-xs">
        <div>
          <dt className="text-muted-foreground">License</dt>
          <dd className="mt-1 truncate font-mono text-[11px] uppercase">
            {dataset.license}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Downloads</dt>
          <dd className="mt-1 font-mono text-[11px]">
            {formatCompactNumber(dataset.downloads)}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Coverage</dt>
          <dd className="mt-1 font-mono text-[11px]">
            {Math.round(dataset.quality.coverage * 100)}%
          </dd>
        </div>
      </dl>
    </article>
  )
}
