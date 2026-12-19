import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu"
import { useQuery } from "@tanstack/react-query"
import {
  Check,
  Columns3,
  ExternalLink,
  Rows3,
  SearchX,
  Vote,
} from "lucide-react"
import { useId, useMemo, useRef, useState, type FormEvent } from "react"
import { Link, useSearchParams } from "react-router"

import { ApiError } from "@/api/client"
import type { DatasetDetail, FeatureSchema, RowData } from "@/api/types"
import { EmptyState } from "@/components/states/empty-state"
import { ErrorState } from "@/components/states/error-state"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { Pagination } from "@/components/ui/pagination"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { datasetQueryOptions } from "@/features/catalog/api"
import { rowsQueryOptions, splitsQueryOptions } from "@/features/explorer/api"
import {
  Cell,
  CopyCellButton,
  FEATURE_TYPE_LABELS,
  isCopyable,
} from "@/features/explorer/cells"
import {
  PAGE_SIZES,
  pageCount,
  parseExplorerSearchParams,
  resolveSelection,
  toExplorerSearchParams,
  type ConfigOption,
  type ExplorerState,
  type PageSize,
} from "@/features/explorer/explorer-search-params"
import { formatNumber } from "@/lib/format"
import { useMediaQuery } from "@/lib/use-media-query"
import { cn } from "@/lib/utils"

const NO_HIDDEN_COLUMNS: ReadonlySet<string> = new Set()

interface DataExplorerProps {
  namespace: string
  name: string
}

function configsFromDetail(dataset: DatasetDetail | undefined): ConfigOption[] {
  return (dataset?.configs ?? []).map((config) => ({
    name: config.name,
    splits: config.splits.map((split) => ({
      name: split.name,
      rows: split.num_examples > 0 ? split.num_examples : null,
    })),
  }))
}

export function DataExplorer({ namespace, name }: DataExplorerProps) {
  const [searchParams, setSearchParams] = useSearchParams()
  const state = useMemo(
    () => parseExplorerSearchParams(searchParams),
    [searchParams]
  )
  const isDesktop = useMediaQuery("(min-width: 768px)")
  const rootRef = useRef<HTMLDivElement>(null)

  const datasetQuery = useQuery(datasetQueryOptions(namespace, name))
  const storedConfigs = configsFromDetail(datasetQuery.data)
  const needsUpstreamSplits =
    datasetQuery.isSuccess &&
    !storedConfigs.some((config) => config.splits.length > 0)
  const splitsQuery = useQuery({
    ...splitsQueryOptions(namespace, name),
    enabled: needsUpstreamSplits,
  })
  const configs: ConfigOption[] = needsUpstreamSplits
    ? (splitsQuery.data?.configs ?? []).map((config) => ({
        name: config.config,
        splits: config.splits.map((split) => ({
          name: split.split,
          rows: split.num_examples > 0 ? split.num_examples : null,
        })),
      }))
    : storedConfigs

  const selection = resolveSelection(state, configs)
  const offset = (state.page - 1) * state.pageSize
  const rowsQuery = useQuery({
    ...rowsQueryOptions(namespace, name, {
      config: selection?.config.name ?? "",
      split: selection?.split.name ?? "",
      offset,
      length: state.pageSize,
    }),
    enabled: selection !== null,
  })

  const update = (patch: Partial<ExplorerState>, scroll = false) => {
    const next: ExplorerState = { ...state, page: 1, ...patch }
    setSearchParams(toExplorerSearchParams(next), { preventScrollReset: true })
    if (scroll) {
      const reduceMotion = window.matchMedia?.(
        "(prefers-reduced-motion: reduce)"
      ).matches
      rootRef.current?.scrollIntoView({
        behavior: reduceMotion ? "auto" : "smooth",
        block: "start",
      })
    }
  }

  // Column visibility belongs to one split; switching splits starts fresh.
  const schemaKey = `${selection?.config.name}\u0000${selection?.split.name}`
  const [hiddenState, setHiddenState] = useState<{
    key: string
    columns: ReadonlySet<string>
  }>({ key: schemaKey, columns: new Set() })
  const hidden =
    hiddenState.key === schemaKey ? hiddenState.columns : NO_HIDDEN_COLUMNS
  const setHidden = (columns: ReadonlySet<string>) =>
    setHiddenState({ key: schemaKey, columns })

  const dataset = datasetQuery.data
  const hfViewerUrl = `https://huggingface.co/datasets/${namespace}/${name}/viewer`

  if (
    datasetQuery.isPending ||
    (needsUpstreamSplits && splitsQuery.isPending)
  ) {
    return <ExplorerSkeleton />
  }
  if (datasetQuery.isError || splitsQuery.isError) {
    return (
      <PreviewError
        error={datasetQuery.error ?? splitsQuery.error}
        viewerUrl={hfViewerUrl}
        onRetry={() =>
          void (datasetQuery.isError
            ? datasetQuery.refetch()
            : splitsQuery.refetch())
        }
      />
    )
  }
  if (!selection) {
    return (
      <EmptyState
        icon={Rows3}
        title="No splits to preview"
        description="Hugging Face has not published configs or splits for this dataset yet."
        action={<ViewerLink href={hfViewerUrl} />}
      />
    )
  }

  const data = rowsQuery.data
  const features = data?.features ?? []
  const visible = features.filter((feature) => !hidden.has(feature.name))
  const total = data?.total_rows ?? selection.split.rows
  const totalPages = pageCount(total, state.pageSize)
  const review: ReviewTarget | null =
    dataset && dataset.review_kind !== "none"
      ? {
          dataset: dataset.id,
          config: selection.config.name,
          split: selection.split.name,
        }
      : null
  const isUpdating = rowsQuery.isFetching && rowsQuery.isPlaceholderData
  const first = offset + 1
  const last = offset + (data?.rows.length ?? 0)

  return (
    <div ref={rootRef} className="scroll-mt-24 space-y-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-end sm:justify-between">
        <div className="flex flex-wrap gap-3">
          {configs.length > 1 && (
            <LabeledSelect
              label="Config"
              value={selection.config.name}
              options={configs.map((config) => ({
                value: config.name,
                label: config.name,
              }))}
              onChange={(config) => update({ config, split: null })}
            />
          )}
          <LabeledSelect
            label="Split"
            value={selection.split.name}
            options={selection.config.splits.map((split) => ({
              value: split.name,
              label:
                split.rows === null
                  ? split.name
                  : `${split.name} · ${formatNumber(split.rows)}`,
            }))}
            onChange={(split) =>
              update({ config: selection.config.name, split })
            }
          />
        </div>
        <div className="flex flex-wrap items-end gap-3">
          <ColumnMenu
            features={features}
            hidden={hidden}
            onChange={setHidden}
          />
          <LabeledSelect
            label="Rows per page"
            value={String(state.pageSize)}
            options={PAGE_SIZES.map((size) => ({
              value: String(size),
              label: String(size),
            }))}
            onChange={(size) => update({ pageSize: Number(size) as PageSize })}
            className="w-24"
          />
        </div>
      </div>

      <p
        role="status"
        aria-live="polite"
        aria-atomic="true"
        className="min-h-5 font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase"
      >
        {data && data.rows.length > 0
          ? `Rows ${formatNumber(first)}–${formatNumber(last)}${total !== null ? ` of ${formatNumber(total)}` : ""}`
          : rowsQuery.isPending
            ? "Loading rows"
            : ""}
      </p>

      {rowsQuery.isPending ? (
        <RowsSkeleton count={Math.min(state.pageSize, 8)} />
      ) : rowsQuery.isError && !data ? (
        <PreviewError
          error={rowsQuery.error}
          viewerUrl={hfViewerUrl}
          onRetry={() => void rowsQuery.refetch()}
        />
      ) : data && data.rows.length === 0 ? (
        <EmptyState
          icon={SearchX}
          title={
            state.page > 1
              ? "This page is past the last row"
              : "This split has no rows"
          }
          description={
            state.page > 1
              ? "The split has fewer rows than this page expects."
              : "Hugging Face returned no rows for this split."
          }
          action={
            state.page > 1 ? (
              <Button
                type="button"
                variant="outline"
                onClick={() => update({ page: 1 })}
              >
                Go to the first page
              </Button>
            ) : undefined
          }
        />
      ) : data ? (
        <div
          aria-busy={isUpdating || undefined}
          className={cn(
            "transition-opacity duration-[var(--duration-base)]",
            isUpdating && "opacity-60"
          )}
        >
          {isDesktop ? (
            <RowsTable
              rows={data.rows}
              features={visible}
              caption={`Rows ${formatNumber(first)} to ${formatNumber(last)} of the ${selection.split.name} split${configs.length > 1 ? ` (${selection.config.name} config)` : ""}`}
              review={review}
            />
          ) : (
            <RowCards rows={data.rows} features={visible} review={review} />
          )}
        </div>
      ) : null}

      {data && totalPages > 1 && (
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <Pagination
            className="flex-1"
            page={state.page}
            totalPages={totalPages}
            onPageChange={(page) => update({ page }, true)}
          />
          <JumpToPage
            key={state.page}
            page={state.page}
            totalPages={totalPages}
            onJump={(page) => update({ page }, true)}
          />
        </div>
      )}
    </div>
  )
}

interface ReviewTarget {
  dataset: string
  config: string
  split: string
}

function reviewHref(target: ReviewTarget, rowIdx: number): string {
  const params = new URLSearchParams({
    dataset: target.dataset,
    config: target.config,
    split: target.split,
    row: String(rowIdx),
  })
  return `/review?${params.toString()}`
}

function ReviewLink({ target, row }: { target: ReviewTarget; row: RowData }) {
  return (
    <Link
      to={reviewHref(target, row.row_idx)}
      aria-label={`Review row ${row.row_idx}`}
      className="inline-flex h-7 items-center gap-1.5 rounded-sm border bg-card px-2 text-xs font-medium whitespace-nowrap transition-colors hover:border-primary/50 hover:text-primary focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
    >
      <Vote className="size-3.5" aria-hidden="true" />
      Review
    </Link>
  )
}

function ColumnHeader({ feature }: { feature: FeatureSchema }) {
  return (
    <span
      className="flex items-baseline gap-1.5"
      title={feature.raw_type ?? undefined}
    >
      <span className="font-mono text-xs font-medium text-foreground normal-case">
        {feature.name}
      </span>
      <span className="font-mono text-[10px] tracking-[0.08em] text-muted-foreground uppercase">
        {FEATURE_TYPE_LABELS[feature.type]}
      </span>
    </span>
  )
}

function RowsTable({
  rows,
  features,
  caption,
  review,
}: {
  rows: RowData[]
  features: FeatureSchema[]
  caption: string
  review: ReviewTarget | null
}) {
  const captionId = useId()

  return (
    <div
      role="region"
      aria-labelledby={captionId}
      // Focusable so keyboard users can scroll it horizontally and vertically.
      tabIndex={0}
      className="max-h-[70vh] overflow-auto rounded-lg border bg-card shadow-hairline focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none"
    >
      <table className="w-full min-w-max border-separate border-spacing-0 text-sm">
        <caption id={captionId} className="sr-only">
          {caption}
        </caption>
        <thead>
          <tr className="text-left">
            <th
              scope="col"
              className="sticky top-0 left-0 z-20 border-b bg-muted px-3 py-2.5 font-mono text-[10px] font-medium tracking-[0.12em] text-muted-foreground uppercase"
            >
              #<span className="sr-only">Row index</span>
            </th>
            {features.map((feature) => (
              <th
                key={feature.name}
                scope="col"
                className="sticky top-0 z-10 border-b bg-muted px-3 py-2.5 font-normal"
              >
                <ColumnHeader feature={feature} />
              </th>
            ))}
            {review && (
              <th
                scope="col"
                className="sticky top-0 z-10 border-b bg-muted px-3 py-2.5"
              >
                <span className="sr-only">Actions</span>
              </th>
            )}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.row_idx} className="group/row">
              <th
                scope="row"
                className="sticky left-0 z-[1] border-b bg-card px-3 py-3 text-left align-top font-mono text-xs font-normal text-muted-foreground tabular-nums group-hover/row:bg-muted"
              >
                {row.row_idx}
              </th>
              {features.map((feature) => (
                <td
                  key={feature.name}
                  className="group/cell relative max-w-[28rem] min-w-32 border-b px-3 py-3 align-top group-hover/row:bg-muted/40"
                >
                  <div className="flex items-start gap-2">
                    <div className="min-w-0 flex-1">
                      <Cell feature={feature} row={row} />
                    </div>
                    {isCopyable(feature) && row.data[feature.name] !== null && (
                      <CopyCellButton
                        value={row.data[feature.name]}
                        label={`${feature.name} of row ${row.row_idx}`}
                        className="opacity-0 group-focus-within/cell:opacity-100 group-hover/cell:opacity-100"
                      />
                    )}
                  </div>
                </td>
              ))}
              {review && (
                <td className="border-b px-3 py-3 align-top group-hover/row:bg-muted/40">
                  <ReviewLink target={review} row={row} />
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function RowCards({
  rows,
  features,
  review,
}: {
  rows: RowData[]
  features: FeatureSchema[]
  review: ReviewTarget | null
}) {
  return (
    <ol className="space-y-3" aria-label="Rows">
      {rows.map((row) => (
        <li
          key={row.row_idx}
          className="rounded-lg border bg-card p-4 shadow-hairline"
        >
          <div className="flex items-center justify-between gap-2">
            <h3 className="font-mono text-xs text-muted-foreground tabular-nums">
              Row {row.row_idx}
            </h3>
            {review && <ReviewLink target={review} row={row} />}
          </div>
          <dl className="mt-3 space-y-3">
            {features.map((feature) => (
              <div key={feature.name} className="min-w-0">
                <dt className="flex items-center justify-between gap-2">
                  <ColumnHeader feature={feature} />
                  {isCopyable(feature) && row.data[feature.name] !== null && (
                    <CopyCellButton
                      value={row.data[feature.name]}
                      label={`${feature.name} of row ${row.row_idx}`}
                    />
                  )}
                </dt>
                <dd className="mt-1 min-w-0 text-sm">
                  <Cell feature={feature} row={row} />
                </dd>
              </div>
            ))}
          </dl>
        </li>
      ))}
    </ol>
  )
}

function LabeledSelect({
  label,
  value,
  options,
  onChange,
  className,
}: {
  label: string
  value: string
  options: { value: string; label: string }[]
  onChange: (value: string) => void
  className?: string
}) {
  const id = useId()
  return (
    <div className="flex flex-col gap-1.5">
      <label
        htmlFor={id}
        className="font-mono text-[10px] font-semibold tracking-[0.16em] text-muted-foreground uppercase"
      >
        {label}
      </label>
      <Select value={value} onValueChange={onChange}>
        <SelectTrigger id={id} className={cn("h-9 min-w-36", className)}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {options.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )
}

function ColumnMenu({
  features,
  hidden,
  onChange,
}: {
  features: FeatureSchema[]
  hidden: ReadonlySet<string>
  onChange: (hidden: ReadonlySet<string>) => void
}) {
  if (features.length === 0) return null
  const shown = features.length - hidden.size

  const toggle = (column: string, checked: boolean) => {
    const next = new Set(hidden)
    if (checked) {
      next.delete(column)
    } else if (shown > 1) {
      // Keep at least one column visible.
      next.add(column)
    }
    onChange(next)
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button type="button" variant="outline" className="h-9">
          <Columns3 aria-hidden="true" />
          Columns
          <span className="font-mono text-[11px] text-muted-foreground tabular-nums">
            {shown}/{features.length}
          </span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent
        align="end"
        className="max-h-80 min-w-56 overflow-y-auto"
      >
        <DropdownMenuLabel>Visible columns</DropdownMenuLabel>
        <DropdownMenuSeparator />
        {features.map((feature) => {
          const checked = !hidden.has(feature.name)
          return (
            <DropdownMenuPrimitive.CheckboxItem
              key={feature.name}
              checked={checked}
              disabled={checked && shown === 1}
              onCheckedChange={(value) => toggle(feature.name, value === true)}
              // Keep the menu open while toggling several columns.
              onSelect={(event) => event.preventDefault()}
              className="relative flex cursor-default items-center gap-2 rounded-sm py-1.5 pr-2 pl-8 text-sm outline-none select-none data-[disabled]:opacity-50 data-[highlighted]:bg-secondary"
            >
              <span className="absolute left-2 flex size-4 items-center justify-center">
                <DropdownMenuPrimitive.ItemIndicator>
                  <Check className="size-3.5" aria-hidden="true" />
                </DropdownMenuPrimitive.ItemIndicator>
              </span>
              <span className="truncate font-mono text-xs">{feature.name}</span>
            </DropdownMenuPrimitive.CheckboxItem>
          )
        })}
        {hidden.size > 0 && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuPrimitive.Item
              onSelect={() => onChange(new Set())}
              className="rounded-sm px-2 py-1.5 text-sm font-medium text-primary outline-none data-[highlighted]:bg-secondary"
            >
              Show all columns
            </DropdownMenuPrimitive.Item>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function JumpToPage({
  page,
  totalPages,
  onJump,
}: {
  page: number
  totalPages: number
  onJump: (page: number) => void
}) {
  const id = useId()
  // Remounted (keyed) on page changes, so the field always starts in sync.
  const [value, setValue] = useState(String(page))

  const submit = (event: FormEvent) => {
    event.preventDefault()
    const target = Number.parseInt(value, 10)
    if (Number.isFinite(target)) {
      onJump(Math.min(Math.max(target, 1), totalPages))
    }
  }

  return (
    <form onSubmit={submit} className="flex items-center gap-2">
      <label
        htmlFor={id}
        className="text-xs whitespace-nowrap text-muted-foreground"
      >
        Go to page
      </label>
      <Input
        id={id}
        type="number"
        inputMode="numeric"
        // No min/max: out-of-range pages are clamped on submit rather than
        // blocked by native validation.
        value={value}
        onChange={(event) => setValue(event.target.value)}
        className="h-9 w-24 font-mono tabular-nums"
      />
      <Button type="submit" variant="outline" className="h-9">
        Go
      </Button>
    </form>
  )
}

function ViewerLink({ href }: { href: string }) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      className="inline-flex items-center gap-1.5 text-sm font-medium text-primary underline-offset-4 hover:underline"
    >
      Open the viewer on Hugging Face
      <ExternalLink className="size-3.5" aria-hidden="true" />
    </a>
  )
}

function PreviewError({
  error,
  viewerUrl,
  onRetry,
}: {
  error: unknown
  viewerUrl: string
  onRetry: () => void
}) {
  if (
    error instanceof ApiError &&
    (error.code === "preview_unsupported" || error.code === "preview_not_found")
  ) {
    return (
      <EmptyState
        icon={Rows3}
        title="Hugging Face cannot preview this split"
        description="The dataset viewer has no rows for it, often because the data needs a loading script or is still being processed."
        action={<ViewerLink href={viewerUrl} />}
      />
    )
  }
  return (
    <ErrorState
      title="Rows could not be loaded"
      error={error}
      onRetry={onRetry}
    />
  )
}

function RowsSkeleton({ count }: { count: number }) {
  return (
    <div
      aria-hidden="true"
      className="overflow-hidden rounded-lg border bg-card shadow-hairline"
    >
      <div className="flex gap-6 border-b bg-muted px-3 py-3">
        <Skeleton className="h-3 w-6" />
        <Skeleton className="h-3 w-24" />
        <Skeleton className="h-3 w-40" />
      </div>
      {Array.from({ length: count }, (_, index) => (
        <div
          key={index}
          className="flex items-center gap-6 border-b px-3 py-4 last:border-b-0"
        >
          <Skeleton className="h-3 w-6" />
          <Skeleton className="h-8 w-56 rounded-full" />
          <Skeleton className="h-3 flex-1" />
        </div>
      ))}
    </div>
  )
}

function ExplorerSkeleton() {
  return (
    <div
      className="space-y-4"
      aria-busy="true"
      aria-label="Loading the data explorer"
    >
      <div className="flex gap-3">
        <Skeleton className="h-9 w-36" />
        <Skeleton className="h-9 w-36" />
      </div>
      <RowsSkeleton count={6} />
    </div>
  )
}
