import { describe, expect, it } from "vitest"

import {
  EMPTY_CATALOG_STATE,
  countActiveFilters,
  parseCatalogSearchParams,
  toCatalogSearchParams,
  toDatasetListParams,
  toggleValue,
} from "./catalog-search-params"

describe("catalog search params", () => {
  it("parses defaults from an empty URL", () => {
    expect(parseCatalogSearchParams(new URLSearchParams())).toEqual(
      EMPTY_CATALOG_STATE
    )
  })

  it("round-trips every filter, sort, and page", () => {
    const url = new URLSearchParams(
      "q=wolof+tts&language=wo&language=fr&task=translation&modality=text&license=mit&size=10k_100k&source=community&sort=likes&page=3"
    )
    const state = parseCatalogSearchParams(url)

    expect(state).toEqual({
      q: "wolof tts",
      languages: ["wo", "fr"],
      tasks: ["translation"],
      modalities: ["text"],
      licenses: ["mit"],
      size: "10k_100k",
      source: "community",
      sort: "likes",
      page: 3,
    })
    expect(toCatalogSearchParams(state).toString()).toBe(url.toString())
    expect(countActiveFilters(state)).toBe(7)
  })

  it("drops values the API would reject", () => {
    const state = parseCatalogSearchParams(
      new URLSearchParams(
        "language=wolof&language=WO&task=dancing&modality=smell&size=huge&source=x&sort=random&page=-2"
      )
    )

    expect(state).toEqual({ ...EMPTY_CATALOG_STATE, languages: ["wo"] })
  })

  it("accepts comma-separated values and removes duplicates", () => {
    expect(
      parseCatalogSearchParams(
        new URLSearchParams("language=wo,fr&language=wo")
      ).languages
    ).toEqual(["wo", "fr"])
  })

  it("omits defaults when serializing", () => {
    expect(toCatalogSearchParams(EMPTY_CATALOG_STATE).toString()).toBe("")
  })

  it("maps state to the typed API query", () => {
    expect(
      toDatasetListParams({
        ...EMPTY_CATALOG_STATE,
        q: "speech",
        languages: ["wo"],
        page: 2,
      })
    ).toEqual({
      q: "speech",
      language: ["wo"],
      page: 2,
      per_page: 24,
      sort: "updated",
    })
  })

  it("toggles values", () => {
    expect(toggleValue(["a"], "b")).toEqual(["a", "b"])
    expect(toggleValue(["a", "b"], "a")).toEqual(["b"])
  })
})
