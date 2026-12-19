import type {
  DatasetDetail,
  DatasetFacetsResponse,
  DatasetRowsResponse,
  DatasetSummary,
  PaginatedDatasets,
} from "@/api/types"

export function datasetSummary(
  overrides: Partial<DatasetSummary> = {}
): DatasetSummary {
  const namespace = overrides.namespace ?? "galsenai"
  const name = overrides.name ?? "wolof_tts"
  return {
    id: `${namespace}/${name}`,
    namespace,
    name,
    description: "Wolof text-to-speech recordings",
    task_categories: ["text-to-speech"],
    languages: [{ code: "wo", name: "Wolof" }],
    modalities: ["audio"],
    license: "cc-by-4.0",
    size_category: "10k_100k",
    size_bytes: 4_750_458_731,
    downloads: 500,
    likes: 10,
    featured: true,
    source: "galsenai",
    review_kind: "audio_transcription",
    quality: {
      status: "unrated",
      reviewed_rows: 0,
      total_rows: 40_010,
      coverage: 0,
      approval_rate: null,
      wilson_lower_bound: null,
      votes_good: 0,
      votes_bad: 0,
      votes_unsure: 0,
      updated_at: null,
    },
    last_modified: "2026-03-01T00:00:00Z",
    ...overrides,
  }
}

export function datasetPage(
  items: DatasetSummary[],
  overrides: Partial<PaginatedDatasets> = {}
): PaginatedDatasets {
  return {
    items,
    page: 1,
    per_page: 24,
    total: items.length,
    total_pages: items.length > 0 ? 1 : 0,
    ...overrides,
  }
}

export function datasetDetail(
  overrides: Partial<DatasetDetail> = {}
): DatasetDetail {
  const summary = datasetSummary(overrides)
  return {
    ...summary,
    hf_url: `https://huggingface.co/datasets/${summary.id}`,
    readme_markdown: "# Wolof TTS",
    readme_html: '<h1 id="wolof-tts">Wolof TTS</h1><p>Speech for everyone.</p>',
    citation: "@misc{galsenai2026,\n  title={Wolof TTS}\n}",
    configs: [
      {
        name: "default",
        splits: [
          { name: "train", num_examples: 36_009, num_bytes: 4_274_917_077 },
          { name: "test", num_examples: 4_001, num_bytes: 475_541_653 },
        ],
        features: [
          {
            name: "audio",
            type: "audio",
            raw_type: "Audio(sampling_rate=16000)",
            nullable: true,
            description: null,
            fields: {},
            class_names: null,
          },
          {
            name: "text",
            type: "string",
            raw_type: "string",
            nullable: true,
            description: null,
            fields: {},
            class_names: null,
          },
        ],
      },
    ],
    files: [
      {
        path: "README.md",
        size_bytes: 1_200,
        lfs: false,
        download_url: `/api/v1/datasets/${summary.namespace}/${summary.name}/download?file=README.md`,
      },
      {
        path: "data/train-00000-of-00001.parquet",
        size_bytes: 4_274_917_077,
        lfs: true,
        download_url: `/api/v1/datasets/${summary.namespace}/${summary.name}/download?file=data%2Ftrain-00000-of-00001.parquet`,
      },
    ],
    tags: ["tts"],
    created_at: "2026-01-01T00:00:00Z",
    updated_at: "2026-03-02T00:00:00Z",
    ...overrides,
  }
}

export const facetsFixture: DatasetFacetsResponse = {
  languages: [
    { value: "wo", label: "Wolof", count: 9 },
    { value: "fr", label: "French", count: 3 },
  ],
  tasks: [
    { value: "text-to-speech", label: "Text to speech", count: 3 },
    { value: "translation", label: "Translation", count: 3 },
  ],
  modalities: [
    { value: "audio", label: "Audio", count: 5 },
    { value: "text", label: "Text", count: 4 },
  ],
  licenses: [{ value: "cc-by-4.0", label: "CC BY 4.0", count: 6 }],
  sizes: [{ value: "10k_100k", label: "10K–100K rows", count: 4 }],
  sources: [{ value: "galsenai", label: "GalsenAI", count: 9 }],
}

const wolofSentence =
  "Ndax yaa ngi wax ci kàllaama wolof? Dégg naa ko bu baax, waaye dama bëgg a jàng ko ba mu gën a leer. Lii mooy benn mbind mu gudd ngir seetlu ni ñuy wone mbind yu gudd ci tabal bi, te du ñàkk a gën a gudd."

export function rowsResponse(
  overrides: Partial<DatasetRowsResponse> = {}
): DatasetRowsResponse {
  const offset = overrides.offset ?? 0
  return {
    dataset: "galsenai/wolof_tts",
    config: "default",
    split: "train",
    features: [
      {
        name: "audio",
        type: "audio",
        raw_type: "Audio(sampling_rate=16000)",
        nullable: true,
        description: null,
        fields: {},
        class_names: null,
      },
      {
        name: "text",
        type: "string",
        raw_type: "string",
        nullable: true,
        description: null,
        fields: {},
        class_names: null,
      },
      {
        name: "label",
        type: "class_label",
        raw_type: "ClassLabel",
        nullable: true,
        description: null,
        fields: {},
        class_names: ["bad", "good"],
      },
      {
        name: "tokens",
        type: "list",
        raw_type: "Sequence(string)",
        nullable: true,
        description: null,
        fields: {},
        class_names: null,
      },
    ],
    rows: [
      {
        row_idx: offset,
        row_hash: "a".repeat(64),
        truncated_cells: [],
        data: {
          audio: null,
          text: "Naka nga def?",
          label: 1,
          tokens: ["naka", "nga", "def"],
        },
        media: {
          audio: {
            kind: "audio",
            url: `/api/v1/datasets/galsenai/wolof_tts/media?column=audio&config=default&row_idx=${offset}&split=train`,
            content_type: "audio/wav",
            duration_ms: null,
            width: null,
            height: null,
            size_bytes: null,
          },
        },
      },
      {
        row_idx: offset + 1,
        row_hash: "b".repeat(64),
        truncated_cells: ["text"],
        data: { audio: null, text: wolofSentence, label: 0, tokens: [] },
        media: {},
      },
    ],
    offset,
    length: 25,
    total_rows: 36_009,
    where: null,
    orderby: null,
    ...overrides,
  }
}
