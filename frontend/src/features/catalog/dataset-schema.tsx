import { useId } from "react"

import type { DatasetConfig, FeatureSchema } from "@/api/types"
import { Badge } from "@/components/ui/badge"
import { formatBytes, formatNumber } from "@/lib/format"

const FEATURE_TYPE_LABELS: Record<FeatureSchema["type"], string> = {
  string: "Text",
  int: "Integer",
  float: "Float",
  bool: "Boolean",
  audio: "Audio",
  image: "Image",
  json: "Object",
  list: "List",
  class_label: "Class label",
  timestamp: "Timestamp",
  other: "Other",
}

export function DatasetSchema({ configs }: { configs: DatasetConfig[] }) {
  const headingId = useId()

  return (
    <section aria-labelledby={headingId}>
      <h2 id={headingId} className="text-lg font-semibold tracking-tight">
        Configs, splits, and features
      </h2>

      {configs.length === 0 ? (
        <p className="mt-3 rounded-lg border border-dashed bg-card/60 p-5 text-sm leading-6 text-muted-foreground">
          Hugging Face has not published split metadata for this dataset yet.
          The files are still available from the download panel.
        </p>
      ) : (
        <div className="mt-4 space-y-4">
          {configs.map((config) => (
            <ConfigCard
              key={config.name}
              config={config}
              showName={configs.length > 1 || config.name !== "default"}
            />
          ))}
        </div>
      )}
    </section>
  )
}

function ConfigCard({
  config,
  showName,
}: {
  config: DatasetConfig
  showName: boolean
}) {
  const totalRows = config.splits.reduce(
    (sum, split) => sum + split.num_examples,
    0
  )

  return (
    <article className="overflow-hidden rounded-lg border bg-card shadow-hairline">
      <header className="flex flex-wrap items-center justify-between gap-2 border-b bg-muted/40 px-4 py-3">
        <h3 className="font-mono text-sm font-medium">
          {showName ? config.name : "Default config"}
        </h3>
        <span className="font-mono text-[11px] text-muted-foreground tabular-nums">
          {formatNumber(totalRows)} rows · {config.splits.length}{" "}
          {config.splits.length === 1 ? "split" : "splits"}
        </span>
      </header>

      {config.splits.length > 0 && (
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <caption className="sr-only">
              Splits of the {config.name} config
            </caption>
            <thead>
              <tr className="border-b text-left font-mono text-[10px] tracking-[0.14em] text-muted-foreground uppercase">
                <th scope="col" className="px-4 py-2 font-medium">
                  Split
                </th>
                <th scope="col" className="px-4 py-2 text-right font-medium">
                  Rows
                </th>
                <th scope="col" className="px-4 py-2 text-right font-medium">
                  Size
                </th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {config.splits.map((split) => (
                <tr key={split.name}>
                  <th
                    scope="row"
                    className="px-4 py-2.5 text-left font-mono text-xs font-medium"
                  >
                    {split.name}
                  </th>
                  <td className="px-4 py-2.5 text-right font-mono text-xs tabular-nums">
                    {formatNumber(split.num_examples)}
                  </td>
                  <td className="px-4 py-2.5 text-right font-mono text-xs text-muted-foreground tabular-nums">
                    {formatBytes(split.num_bytes)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {config.features.length > 0 && (
        <div className="border-t px-4 py-3">
          <h4 className="font-mono text-[10px] font-semibold tracking-[0.16em] text-muted-foreground uppercase">
            Features
          </h4>
          <ul className="mt-2 flex flex-wrap gap-2">
            {config.features.map((feature) => (
              <li
                key={feature.name}
                className="flex max-w-full items-center gap-2 rounded-sm border bg-background px-2 py-1"
                title={feature.raw_type ?? undefined}
              >
                <span className="truncate font-mono text-xs">
                  {feature.name}
                </span>
                <Badge
                  variant="muted"
                  className="font-sans tracking-normal normal-case"
                >
                  {FEATURE_TYPE_LABELS[feature.type]}
                </Badge>
              </li>
            ))}
          </ul>
        </div>
      )}
    </article>
  )
}
