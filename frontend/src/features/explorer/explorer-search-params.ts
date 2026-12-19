export const PAGE_SIZES = [10, 25, 50] as const
export type PageSize = (typeof PAGE_SIZES)[number]
export const DEFAULT_PAGE_SIZE: PageSize = 25

/** Largest page the API accepts at offset ≤ 100,000,000. */
const MAX_PAGE = 10_000_000

export interface ExplorerState {
  config: string | null
  split: string | null
  page: number
  pageSize: PageSize
}

export interface SplitOption {
  name: string
  rows: number | null
}

export interface ConfigOption {
  name: string
  splits: SplitOption[]
}

export function parseExplorerSearchParams(
  params: URLSearchParams
): ExplorerState {
  const page = Number.parseInt(params.get("page") ?? "", 10)
  const size = Number.parseInt(params.get("rows") ?? "", 10)
  return {
    config: params.get("config") || null,
    split: params.get("split") || null,
    page: Number.isFinite(page) && page >= 1 && page <= MAX_PAGE ? page : 1,
    pageSize: (PAGE_SIZES as readonly number[]).includes(size)
      ? (size as PageSize)
      : DEFAULT_PAGE_SIZE,
  }
}

/** Serializes state, omitting defaults so URLs stay short. */
export function toExplorerSearchParams(state: ExplorerState): URLSearchParams {
  const params = new URLSearchParams()
  if (state.config) params.set("config", state.config)
  if (state.split) params.set("split", state.split)
  if (state.page > 1) params.set("page", String(state.page))
  if (state.pageSize !== DEFAULT_PAGE_SIZE) {
    params.set("rows", String(state.pageSize))
  }
  return params
}

const SPLIT_ORDER = ["train", "validation", "valid", "dev", "test"]

function preferredSplit(splits: SplitOption[]): SplitOption | undefined {
  for (const name of SPLIT_ORDER) {
    const match = splits.find((split) => split.name === name)
    if (match) return match
  }
  return splits[0]
}

/**
 * Resolves the URL's config/split against the dataset's real options, falling
 * back to the first config and its conventional first split.
 */
export function resolveSelection(
  state: ExplorerState,
  configs: ConfigOption[]
): { config: ConfigOption; split: SplitOption } | null {
  const config =
    configs.find((candidate) => candidate.name === state.config) ??
    configs.find((candidate) => candidate.splits.length > 0)
  if (!config) return null
  const split =
    config.splits.find((candidate) => candidate.name === state.split) ??
    preferredSplit(config.splits)
  if (!split) return null
  return { config, split }
}

export function pageCount(totalRows: number | null, pageSize: number): number {
  if (totalRows === null || totalRows <= 0) return 1
  return Math.min(Math.ceil(totalRows / pageSize), MAX_PAGE)
}
