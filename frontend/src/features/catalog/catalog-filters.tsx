import { useId, useState } from "react"

import type {
  DatasetFacetsResponse,
  DatasetSource,
  FacetBucket,
  SizeCategory,
} from "@/api/types"
import { Checkbox } from "@/components/ui/checkbox"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import {
  toggleValue,
  type CatalogState,
  type MultiFilterKey,
} from "@/features/catalog/catalog-search-params"
import { formatNumber } from "@/lib/format"

const ANY = "any"
const COLLAPSED_COUNT = 6

interface CatalogFiltersProps {
  state: CatalogState
  facets: DatasetFacetsResponse | undefined
  isLoading: boolean
  isError: boolean
  onChange: (patch: Partial<CatalogState>) => void
}

const MULTI_GROUPS: ReadonlyArray<{
  key: MultiFilterKey
  facet: keyof DatasetFacetsResponse
  title: string
}> = [
  { key: "languages", facet: "languages", title: "Language" },
  { key: "tasks", facet: "tasks", title: "Task" },
  { key: "modalities", facet: "modalities", title: "Modality" },
  { key: "licenses", facet: "licenses", title: "License" },
]

export function CatalogFilters({
  state,
  facets,
  isLoading,
  isError,
  onChange,
}: CatalogFiltersProps) {
  if (isLoading) {
    return (
      <div className="space-y-6" aria-busy="true" aria-label="Loading filters">
        {MULTI_GROUPS.map((group) => (
          <div key={group.key} className="space-y-2.5">
            <Skeleton className="h-3 w-20" />
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-4/5" />
            <Skeleton className="h-4 w-3/5" />
          </div>
        ))}
      </div>
    )
  }

  if (isError || !facets) {
    return (
      <p className="text-sm leading-6 text-muted-foreground">
        Filters are unavailable right now. Search and sorting still work.
      </p>
    )
  }

  return (
    <div className="space-y-6">
      {MULTI_GROUPS.map((group) => {
        const buckets = facets[group.facet]
        if (buckets.length === 0) {
          return null
        }
        return (
          <CheckboxGroup
            key={group.key}
            title={group.title}
            buckets={buckets}
            selected={state[group.key]}
            onToggle={(value) =>
              onChange({
                [group.key]: toggleValue<string>(state[group.key], value),
              })
            }
          />
        )
      })}

      {facets.sizes.length > 0 && (
        <SingleSelect
          title="Size"
          anyLabel="Any size"
          buckets={facets.sizes}
          value={state.size}
          onChange={(value) => onChange({ size: value as SizeCategory | null })}
        />
      )}

      {facets.sources.length > 1 && (
        <SingleSelect
          title="Source"
          anyLabel="All sources"
          buckets={facets.sources}
          value={state.source}
          onChange={(value) =>
            onChange({ source: value as DatasetSource | null })
          }
        />
      )}
    </div>
  )
}

interface CheckboxGroupProps {
  title: string
  buckets: FacetBucket[]
  selected: string[]
  onToggle: (value: string) => void
}

function CheckboxGroup({
  title,
  buckets,
  selected,
  onToggle,
}: CheckboxGroupProps) {
  const groupId = useId()
  const [expanded, setExpanded] = useState(false)
  // Selected values always stay visible, even when the list is collapsed.
  const visible =
    expanded || buckets.length <= COLLAPSED_COUNT + 1
      ? buckets
      : buckets.filter(
          (bucket, index) =>
            index < COLLAPSED_COUNT || selected.includes(bucket.value)
        )
  const hiddenCount = buckets.length - visible.length

  return (
    <fieldset>
      <legend className="mb-2.5 font-mono text-[10px] font-semibold tracking-[0.16em] text-muted-foreground uppercase">
        {title}
      </legend>
      <ul className="space-y-1">
        {visible.map((bucket) => {
          const id = `${groupId}-${bucket.value}`
          const checked = selected.includes(bucket.value)
          return (
            <li key={bucket.value}>
              <div className="flex min-h-8 items-center gap-2.5 rounded-sm px-1 hover:bg-secondary/60">
                <Checkbox
                  id={id}
                  checked={checked}
                  onCheckedChange={() => onToggle(bucket.value)}
                />
                <Label
                  htmlFor={id}
                  className="flex min-w-0 flex-1 cursor-pointer items-center justify-between gap-2 py-1 text-sm font-normal"
                >
                  <span className="truncate">{bucket.label}</span>
                  <span className="font-mono text-[11px] text-muted-foreground tabular-nums">
                    {formatNumber(bucket.count)}
                  </span>
                </Label>
              </div>
            </li>
          )
        })}
      </ul>
      {(hiddenCount > 0 || expanded) && (
        <button
          type="button"
          onClick={() => setExpanded((value) => !value)}
          aria-expanded={expanded}
          className="mt-1.5 rounded-xs px-1 text-xs font-medium text-primary underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
        >
          {expanded ? "Show fewer" : `Show ${hiddenCount} more`}
        </button>
      )}
    </fieldset>
  )
}

interface SingleSelectProps {
  title: string
  anyLabel: string
  buckets: FacetBucket[]
  value: string | null
  onChange: (value: string | null) => void
}

function SingleSelect({
  title,
  anyLabel,
  buckets,
  value,
  onChange,
}: SingleSelectProps) {
  const triggerId = useId()

  return (
    <div>
      <Label
        htmlFor={triggerId}
        className="mb-2.5 block font-mono text-[10px] font-semibold tracking-[0.16em] text-muted-foreground uppercase"
      >
        {title}
      </Label>
      <Select
        value={value ?? ANY}
        onValueChange={(next) => onChange(next === ANY ? null : next)}
      >
        <SelectTrigger id={triggerId}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ANY}>{anyLabel}</SelectItem>
          {buckets.map((bucket) => (
            <SelectItem key={bucket.value} value={bucket.value}>
              {bucket.label} ({formatNumber(bucket.count)})
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )
}
