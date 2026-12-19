import { describe, expect, it } from "vitest"

import {
  formatCompactNumber,
  formatDateTime,
  formatLicense,
  formatModality,
  formatNumber,
  formatTaskLabel,
} from "./format"

describe("format helpers", () => {
  it("formats numbers", () => {
    expect(formatCompactNumber(12_345)).toBe("12.3K")
    expect(formatNumber(12_345)).toBe("12,345")
  })

  it("labels known tasks and modalities and passes unknown values through", () => {
    expect(formatTaskLabel("automatic-speech-recognition")).toBe(
      "Speech recognition"
    )
    expect(formatTaskLabel("fill-mask")).toBe("fill-mask")
    expect(formatModality("audio")).toBe("Audio")
    expect(formatModality("3d")).toBe("3d")
  })

  it("normalizes licenses", () => {
    expect(formatLicense(" CC-BY-4.0 ")).toBe("CC BY 4.0")
    expect(formatLicense("gpl-3.0")).toBe("GPL-3.0")
  })

  it("returns invalid dates unchanged", () => {
    expect(formatDateTime("not-a-date")).toBe("not-a-date")
    expect(formatDateTime("2026-01-02T03:04:05Z")).toMatch(/2026/)
  })
})

describe("byte, date, and size helpers", () => {
  it("formats bytes with SI units", async () => {
    const { formatBytes } = await import("./format")
    expect(formatBytes(null)).toBe("—")
    expect(formatBytes(512)).toBe("512 B")
    expect(formatBytes(1_200)).toBe("1.2 KB")
    expect(formatBytes(4_750_458_731)).toBe("4.8 GB")
    expect(formatBytes(475_541_653)).toBe("476 MB")
  })

  it("formats dates and size categories", async () => {
    const { formatDate, formatSizeCategory } = await import("./format")
    expect(formatDate(null)).toBe("—")
    expect(formatDate("2026-03-01T12:00:00Z")).toMatch(/2026/)
    expect(formatSizeCategory("10k_100k")).toBe("10K–100K rows")
  })
})
