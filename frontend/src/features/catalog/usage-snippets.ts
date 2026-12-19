import type { DatasetDetail } from "@/api/types"

export interface UsageSnippet {
  id: "datasets" | "cli" | "pandas"
  title: string
  description: string
  code: string
}

/** Python string literal with only safe, escaped content. */
function py(value: string): string {
  return JSON.stringify(value)
}

/** Single-quoted shell word. */
function sh(value: string): string {
  return /^[A-Za-z0-9._/-]+$/.test(value)
    ? value
    : `'${value.replaceAll("'", `'\\''`)}'`
}

type SnippetSource = Pick<DatasetDetail, "id" | "name" | "configs" | "files">

export function buildUsageSnippets(dataset: SnippetSource): UsageSnippet[] {
  const repo = dataset.id
  const firstConfig = dataset.configs[0]
  const configArg =
    dataset.configs.length > 1 && firstConfig ? `, ${py(firstConfig.name)}` : ""
  const firstSplit = firstConfig?.splits[0]?.name ?? "train"

  const parquetFile = dataset.files.find((file) =>
    file.path.toLowerCase().endsWith(".parquet")
  )
  // Without parquet files in the repo, read the Hub's automatic parquet
  // conversion (the refs/convert/parquet revision).
  const parquetPath = parquetFile
    ? `hf://datasets/${repo}/${parquetFile.path}`
    : `hf://datasets/${repo}@~parquet/${firstConfig?.name ?? "default"}/${firstSplit}/0000.parquet`

  return [
    {
      id: "datasets",
      title: "Datasets",
      description: "Load every split with the datasets library.",
      code: [
        "from datasets import load_dataset",
        "",
        `ds = load_dataset(${py(repo)}${configArg})`,
      ].join("\n"),
    },
    {
      id: "cli",
      title: "CLI",
      description: "Download the repository files to a local folder.",
      code: `hf download ${sh(repo)} --repo-type=dataset --local-dir ${sh(dataset.name)}`,
    },
    {
      id: "pandas",
      title: "pandas",
      description: parquetFile
        ? "Read a parquet file straight from the Hub."
        : "Read the Hub's parquet conversion of the first split.",
      code: [
        "import pandas as pd",
        "",
        `df = pd.read_parquet(${py(parquetPath)})`,
      ].join("\n"),
    },
  ]
}
