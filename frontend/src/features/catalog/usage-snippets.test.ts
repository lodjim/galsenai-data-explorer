import { describe, expect, it } from "vitest"

import { datasetDetail } from "@/test/fixtures"

import { buildUsageSnippets } from "./usage-snippets"

describe("buildUsageSnippets", () => {
  it("uses the real repo id and a stored parquet file", () => {
    const snippets = buildUsageSnippets(datasetDetail())
    const byId = Object.fromEntries(snippets.map((s) => [s.id, s.code]))

    expect(byId.datasets).toContain('load_dataset("galsenai/wolof_tts")')
    expect(byId.cli).toBe(
      "hf download galsenai/wolof_tts --repo-type=dataset --local-dir wolof_tts"
    )
    expect(byId.pandas).toContain(
      'pd.read_parquet("hf://datasets/galsenai/wolof_tts/data/train-00000-of-00001.parquet")'
    )
  })

  it("names the config when there are several and falls back to the parquet conversion", () => {
    const dataset = datasetDetail({
      files: [],
      configs: [
        {
          name: "wo",
          splits: [{ name: "dev", num_examples: 1, num_bytes: null }],
          features: [],
        },
        { name: "fr", splits: [], features: [] },
      ],
    })
    const byId = Object.fromEntries(
      buildUsageSnippets(dataset).map((s) => [s.id, s.code])
    )

    expect(byId.datasets).toContain('load_dataset("galsenai/wolof_tts", "wo")')
    expect(byId.pandas).toContain(
      '"hf://datasets/galsenai/wolof_tts@~parquet/wo/dev/0000.parquet"'
    )
  })

  it("quotes shell words that need it", () => {
    const dataset = datasetDetail({ name: "odd name" })
    const cli = buildUsageSnippets(dataset).find((s) => s.id === "cli")

    expect(cli?.code).toContain("--local-dir 'odd name'")
  })
})
