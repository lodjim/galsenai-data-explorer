import type {
  DatasetSort,
  DatasetSource,
  Modality,
  SizeCategory,
  TaskCategory,
} from "@/api/types"
import type { DatasetListParams } from "@/features/catalog/api"

export const CATALOG_PER_PAGE = 24
export const SEARCH_DEBOUNCE_MS = 300

export const SORT_OPTIONS: ReadonlyArray<{
  value: DatasetSort
  label: string
}> = [
  { value: "updated", label: "Recently updated" },
  { value: "downloads", label: "Most downloaded" },
  { value: "likes", label: "Most liked" },
  { value: "name", label: "Name (A–Z)" },
]

const SORTS: readonly DatasetSort[] = SORT_OPTIONS.map((option) => option.value)
const TASKS: readonly TaskCategory[] = [
  "automatic-speech-recognition",
  "text-to-speech",
  "translation",
  "text-generation",
  "text-classification",
  "token-classification",
  "sentence-similarity",
  "summarization",
  "question-answering",
  "other",
]
const MODALITIES: readonly Modality[] = [
  "text",
  "audio",
  "image",
  "video",
  "tabular",
  "multimodal",
]
const SIZES: readonly SizeCategory[] = [
  "lt_1k",
  "1k_10k",
  "10k_100k",
  "100k_1m",
  "gt_1m",
]
const SOURCES: readonly DatasetSource[] = ["galsenai", "community"]
const LANGUAGE_CODE = /^[a-z]{2,3}$/
const MAX_VALUES = 20

/** Browse state kept in the URL so every filter, sort, and page is shareable. */
export interface CatalogState {
  q: string
  languages: string[]
  tasks: TaskCategory[]
  modalities: Modality[]
  licenses: string[]
  size: SizeCategory | null
  source: DatasetSource | null
  sort: DatasetSort
  page: number
}

export type MultiFilterKey = "languages" | "tasks" | "modalities" | "licenses"

export const EMPTY_CATALOG_STATE: CatalogState = {
  q: "",
  languages: [],
  tasks: [],
  modalities: [],
  licenses: [],
  size: null,
  source: null,
  sort: "updated",
  page: 1,
}

function isOneOf<T extends string>(
  allowed: readonly T[],
  value: string
): value is T {
  return allowed.some((candidate) => candidate === value)
}

function readList<T extends string>(
  params: URLSearchParams,
  key: string,
  accept: (value: string) => value is T
): T[] {
  const values = new Set<T>()
  for (const raw of params.getAll(key)) {
    for (const part of raw.split(",")) {
      const value = part.trim().toLowerCase()
      if (value && accept(value) && values.size < MAX_VALUES) {
        values.add(value)
      }
    }
  }
  return [...values]
}

/** Parses the browse URL, silently dropping values the API would reject. */
export function parseCatalogSearchParams(
  params: URLSearchParams
): CatalogState {
  const page = Number.parseInt(params.get("page") ?? "", 10)
  const sort = params.get("sort") ?? ""
  const size = params.get("size") ?? ""
  const source = params.get("source") ?? ""

  return {
    q: (params.get("q") ?? "").trim().slice(0, 200),
    languages: readList(params, "language", (value): value is string =>
      LANGUAGE_CODE.test(value)
    ),
    tasks: readList(params, "task", (value): value is TaskCategory =>
      isOneOf(TASKS, value)
    ),
    modalities: readList(params, "modality", (value): value is Modality =>
      isOneOf(MODALITIES, value)
    ),
    licenses: readList(
      params,
      "license",
      (value): value is string => value.length <= 64
    ),
    size: isOneOf(SIZES, size) ? size : null,
    source: isOneOf(SOURCES, source) ? source : null,
    sort: isOneOf(SORTS, sort) ? sort : "updated",
    page: Number.isFinite(page) && page >= 1 ? Math.min(page, 10_000) : 1,
  }
}

/** Serializes browse state, omitting defaults to keep links short. */
export function toCatalogSearchParams(state: CatalogState): URLSearchParams {
  const params = new URLSearchParams()
  if (state.q) params.set("q", state.q)
  for (const value of state.languages) params.append("language", value)
  for (const value of state.tasks) params.append("task", value)
  for (const value of state.modalities) params.append("modality", value)
  for (const value of state.licenses) params.append("license", value)
  if (state.size) params.set("size", state.size)
  if (state.source) params.set("source", state.source)
  if (state.sort !== "updated") params.set("sort", state.sort)
  if (state.page > 1) params.set("page", String(state.page))
  return params
}

/** Maps browse state to the typed listDatasets query. */
export function toDatasetListParams(state: CatalogState): DatasetListParams {
  const params: DatasetListParams = {
    page: state.page,
    per_page: CATALOG_PER_PAGE,
    sort: state.sort,
  }
  if (state.q) params.q = state.q
  if (state.languages.length) params.language = state.languages
  if (state.tasks.length) params.task = state.tasks
  if (state.modalities.length) params.modality = state.modalities
  if (state.licenses.length) params.license = state.licenses
  if (state.size) params.size = state.size
  if (state.source) params.source = state.source
  return params
}

export function countActiveFilters(state: CatalogState): number {
  return (
    state.languages.length +
    state.tasks.length +
    state.modalities.length +
    state.licenses.length +
    (state.size ? 1 : 0) +
    (state.source ? 1 : 0)
  )
}

export function hasActiveCriteria(state: CatalogState): boolean {
  return state.q !== "" || countActiveFilters(state) > 0
}

export function toggleValue<T extends string>(values: T[], value: T): T[] {
  return values.includes(value)
    ? values.filter((candidate) => candidate !== value)
    : [...values, value]
}
