import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"

import { jsonResponse, mockApi, requestsTo } from "@/test/fetch-mock"
import { datasetPage, datasetSummary, facetsFixture } from "@/test/fixtures"
import { renderCatalogRoute } from "@/test/render"

const translation = datasetSummary({
  name: "french-wolof-translation",
  description: "Parallel French and Wolof sentences",
  task_categories: ["translation"],
  languages: [
    { code: "fr", name: "French" },
    { code: "wo", name: "Wolof" },
  ],
  modalities: ["text"],
  review_kind: "none",
})

function mockCatalog(
  list: (url: URL) => Response = () =>
    jsonResponse(datasetPage([datasetSummary(), translation]))
) {
  mockApi({
    "/api/v1/datasets": list,
    "/api/v1/datasets/facets": () => jsonResponse(facetsFixture),
  })
}

describe("DatasetsPage", () => {
  it("lists datasets and announces the result count", async () => {
    mockCatalog()
    renderCatalogRoute("/datasets")

    expect(
      await screen.findByRole("link", {
        name: "View dataset galsenai/wolof_tts",
      })
    ).toBeInTheDocument()
    expect(screen.getByRole("status")).toHaveTextContent("2 datasets")
    expect(requestsTo("/api/v1/datasets")[0]?.toString()).toBe(
      "page=1&per_page=24&sort=updated"
    )
    expect(document.title).toBe("Datasets · GalsenAI Data Explorer")
  })

  it("restores filters, search, sort, and page from the URL", async () => {
    mockCatalog()
    renderCatalogRoute(
      "/datasets?q=wolof&language=wo&task=translation&sort=likes&page=2"
    )

    await screen.findByRole("link", { name: /french-wolof-translation/ })
    const params = requestsTo("/api/v1/datasets")[0]
    expect(params?.get("q")).toBe("wolof")
    expect(params?.getAll("language")).toEqual(["wo"])
    expect(params?.getAll("task")).toEqual(["translation"])
    expect(params?.get("sort")).toBe("likes")
    expect(params?.get("page")).toBe("2")

    expect(
      screen.getByRole("searchbox", { name: "Search datasets" })
    ).toHaveValue("wolof")
    const chips = screen.getByRole("list", { name: "Active filters" })
    expect(within(chips).getByRole("button", { name: /Wolof/ })).toBeVisible()
    expect(
      within(chips).getByRole("button", { name: /Translation/ })
    ).toBeVisible()
    expect(await screen.findByRole("checkbox", { name: /Wolof/ })).toBeChecked()
  })

  it("updates the URL and resets the page when a filter changes", async () => {
    const user = userEvent.setup()
    mockCatalog()
    const { router } = renderCatalogRoute("/datasets?page=3")

    await user.click(await screen.findByRole("checkbox", { name: /Audio/ }))

    await waitFor(() =>
      expect(router.state.location.search).toBe("?modality=audio")
    )
    await waitFor(() =>
      expect(requestsTo("/api/v1/datasets").at(-1)?.getAll("modality")).toEqual(
        ["audio"]
      )
    )
  })

  it("debounces search input into the URL", async () => {
    const user = userEvent.setup()
    mockCatalog()
    const { router } = renderCatalogRoute("/datasets")

    await user.type(
      await screen.findByRole("searchbox", { name: "Search datasets" }),
      "wolof tts"
    )
    // Nothing is committed while typing.
    expect(router.state.location.search).toBe("")

    await waitFor(() =>
      expect(router.state.location.search).toBe("?q=wolof+tts")
    )
    await waitFor(() =>
      expect(requestsTo("/api/v1/datasets").at(-1)?.get("q")).toBe("wolof tts")
    )
    // One request for the initial load and one for the final query.
    expect(requestsTo("/api/v1/datasets")).toHaveLength(2)
  })

  it("offers to clear filters when nothing matches", async () => {
    const user = userEvent.setup()
    mockCatalog((url) =>
      url.searchParams.has("language")
        ? jsonResponse(datasetPage([]))
        : jsonResponse(datasetPage([datasetSummary()]))
    )
    const { router } = renderCatalogRoute("/datasets?language=fr&sort=name")

    expect(
      await screen.findByRole("heading", {
        name: "No datasets match these filters",
      })
    ).toBeInTheDocument()
    await user.click(screen.getByRole("button", { name: "Clear filters" }))

    // Clearing keeps the chosen sort.
    await waitFor(() => expect(router.state.location.search).toBe("?sort=name"))
    expect(
      await screen.findByRole("link", {
        name: "View dataset galsenai/wolof_tts",
      })
    ).toBeInTheDocument()
  })

  it("shows an error with retry when the API is unavailable", async () => {
    const user = userEvent.setup()
    let calls = 0
    mockCatalog(() => {
      calls += 1
      return calls === 1
        ? jsonResponse(
            {
              error: {
                code: "catalog_unavailable",
                message: "The catalog is not available right now.",
              },
            },
            503
          )
        : jsonResponse(datasetPage([datasetSummary()]))
    })
    renderCatalogRoute("/datasets")

    expect(
      await screen.findByRole("heading", {
        name: "The catalog could not be loaded",
      })
    ).toBeInTheDocument()
    expect(
      screen.getByText("The catalog is not available right now.")
    ).toBeVisible()

    await user.click(screen.getByRole("button", { name: "Try again" }))
    expect(
      await screen.findByRole("link", {
        name: "View dataset galsenai/wolof_tts",
      })
    ).toBeInTheDocument()
  })
})
