import { Link } from "react-router"

import type { DatasetSummary } from "@/api/types"
import { LanguageBadge } from "@/components/dataset/language-badge"
import { LicenseBadge } from "@/components/dataset/license-badge"
import { QualityBadge } from "@/components/dataset/quality-badge"
import { TaskBadge } from "@/components/dataset/task-badge"
import { Badge } from "@/components/ui/badge"
import { formatCompactNumber, formatNumber } from "@/lib/format"

export function DatasetCard({ dataset }: { dataset: DatasetSummary }) {
  const href = `/datasets/${encodeURIComponent(dataset.namespace)}/${encodeURIComponent(dataset.name)}`
  const visibleLanguages = dataset.languages.slice(0, 2)
  const extraLanguages = dataset.languages.length - visibleLanguages.length
  const primaryTask = dataset.task_categories[0]
  const coveragePercent = Math.round(dataset.quality.coverage * 100)

  return (
    <article className="group relative flex h-full flex-col rounded-lg border bg-card p-5 shadow-hairline transition-[border-color,box-shadow,translate] duration-[var(--duration-base)] ease-[var(--ease-standard)] focus-within:border-primary/50 hover:-translate-y-0.5 hover:border-primary/50 hover:shadow-card motion-reduce:transform-none motion-reduce:transition-none">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="truncate font-mono text-[11px] text-muted-foreground">
            {dataset.namespace}/
          </p>
          <h3 className="mt-0.5 truncate font-display text-lg font-semibold tracking-tight">
            <Link
              to={href}
              aria-label={`View dataset ${dataset.namespace}/${dataset.name}`}
              className="rounded-xs outline-none after:absolute after:inset-0 focus-visible:underline focus-visible:decoration-primary focus-visible:underline-offset-4"
            >
              {dataset.name}
            </Link>
          </h3>
        </div>
        <QualityBadge status={dataset.quality.status} />
      </div>

      <p className="mt-3 line-clamp-2 min-h-12 text-sm leading-6 text-muted-foreground">
        {dataset.description ??
          "No description has been added for this dataset yet."}
      </p>

      <div className="mt-4 flex flex-wrap gap-1.5">
        {visibleLanguages.map((language) => (
          <LanguageBadge
            key={language.code}
            code={language.code}
            name={language.name}
          />
        ))}
        {extraLanguages > 0 && (
          <Badge variant="outline" className="font-sans tracking-normal">
            +{extraLanguages} more
          </Badge>
        )}
        {primaryTask && <TaskBadge task={primaryTask} />}
        <LicenseBadge license={dataset.license} />
      </div>

      <dl className="mt-auto grid grid-cols-3 gap-3 border-t pt-4 text-xs">
        <div>
          <dt className="text-muted-foreground">Downloads</dt>
          <dd className="mt-1 font-mono text-[11px] text-foreground">
            {formatCompactNumber(dataset.downloads)}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Likes</dt>
          <dd className="mt-1 font-mono text-[11px] text-foreground">
            {formatNumber(dataset.likes)}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Coverage</dt>
          <dd className="mt-1 font-mono text-[11px] text-foreground">
            {coveragePercent}%
          </dd>
        </div>
      </dl>
    </article>
  )
}
