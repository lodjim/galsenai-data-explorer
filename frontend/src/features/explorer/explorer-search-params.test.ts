import { describe, expect, it } from "vitest"

import { formatClock } from "./audio-player"
import {
  DEFAULT_PAGE_SIZE,
  pageCount,
  parseExplorerSearchParams,
  resolveSelection,
  toExplorerSearchParams,
} from "./explorer-search-params"

const configs = [
  {
    name: "default",
    splits: [
      { name: "test", rows: 4001 },
      { name: "train", rows: 36009 },
    ],
  },
  { name: "fr", splits: [{ name: "dev", rows: null }] },
]

describe("explorer search params", () => {
  it("round-trips config, split, page, and page size", () => {
    const params = new URLSearchParams("config=fr&split=dev&page=4&rows=50")
    const state = parseExplorerSearchParams(params)
    expect(state).toEqual({ config: "fr", split: "dev", page: 4, pageSize: 50 })
    expect(toExplorerSearchParams(state).toString()).toBe(params.toString())
  })

  it("falls back to defaults for invalid values and omits them", () => {
    const state = parseExplorerSearchParams(
      new URLSearchParams("page=0&rows=33")
    )
    expect(state).toEqual({
      config: null,
      split: null,
      page: 1,
      pageSize: DEFAULT_PAGE_SIZE,
    })
    expect(toExplorerSearchParams(state).toString()).toBe("")
    expect(
      parseExplorerSearchParams(new URLSearchParams("page=abc")).page
    ).toBe(1)
  })

  it("prefers train, then the URL's choice when it exists", () => {
    const empty = parseExplorerSearchParams(new URLSearchParams())
    expect(resolveSelection(empty, configs)).toMatchObject({
      config: { name: "default" },
      split: { name: "train" },
    })
    expect(
      resolveSelection({ ...empty, config: "default", split: "test" }, configs)
    ).toMatchObject({ split: { name: "test" } })
    expect(
      resolveSelection({ ...empty, config: "missing", split: "dev" }, configs)
    ).toMatchObject({ config: { name: "default" }, split: { name: "train" } })
    expect(resolveSelection(empty, [])).toBeNull()
  })

  it("counts pages", () => {
    expect(pageCount(36009, 25)).toBe(1441)
    expect(pageCount(null, 25)).toBe(1)
    expect(pageCount(0, 25)).toBe(1)
  })

  it("formats clip times", () => {
    expect(formatClock(null)).toBe("–:––")
    expect(formatClock(Number.NaN)).toBe("–:––")
    expect(formatClock(7.9)).toBe("0:07")
    expect(formatClock(125)).toBe("2:05")
  })
})
