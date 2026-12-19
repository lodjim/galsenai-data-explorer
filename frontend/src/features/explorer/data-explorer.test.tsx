import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { jsonResponse, mockApi, requestsTo } from "@/test/fetch-mock"
import { datasetDetail, rowsResponse } from "@/test/fixtures"
import { renderCatalogRoute } from "@/test/render"

const ROWS_PATH = "/api/v1/datasets/galsenai/wolof_tts/rows"
const originalMatchMedia = window.matchMedia

function setViewport(desktop: boolean) {
  window.matchMedia = ((query: string) =>
    ({
      matches: desktop && query.includes("min-width"),
      media: query,
      onchange: null,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      addListener: () => undefined,
      removeListener: () => undefined,
      dispatchEvent: () => false,
    }) as MediaQueryList) as typeof window.matchMedia
}

function mockExplorer(
  rows: (url: URL) => Response = (url) =>
    jsonResponse(
      rowsResponse({
        offset: Number(url.searchParams.get("offset")),
        length: Number(url.searchParams.get("length")),
      })
    ),
  detail = datasetDetail()
) {
  mockApi({
    "/api/v1/datasets/galsenai/wolof_tts": () => jsonResponse(detail),
    [ROWS_PATH]: rows,
    "/api/v1/datasets/galsenai/wolof_tts/splits": () =>
      jsonResponse({
        dataset: "galsenai/wolof_tts",
        configs: [
          {
            config: "wo",
            splits: [{ split: "dev", num_examples: 10, num_bytes: null }],
          },
        ],
      }),
  })
}

const EXPLORER = "/datasets/galsenai/wolof_tts/explorer"

describe("DataExplorer", () => {
  beforeEach(() => setViewport(true))
  afterEach(() => {
    window.matchMedia = originalMatchMedia
  })

  it("renders a labeled table with typed cells, audio, and review links", async () => {
    mockExplorer()
    renderCatalogRoute(EXPLORER)

    const table = await screen.findByRole("table", {
      name: /Rows 1 to 2 of the train split/,
    })
    expect(requestsTo(ROWS_PATH)[0]?.toString()).toBe(
      "config=default&split=train&offset=0&length=25"
    )
    expect(screen.getByRole("status")).toHaveTextContent("Rows 1–2 of 36,009")

    const headers = within(table)
      .getAllByRole("columnheader")
      .map((header) => header.textContent)
    expect(headers).toEqual([
      "#Row index",
      "audioaudio",
      "texttext",
      "labellabel",
      "tokenslist",
      "Actions",
    ])
    expect(within(table).getByRole("rowheader", { name: "0" })).toBeVisible()
    expect(within(table).getByText("Naka nga def?")).toBeVisible()
    expect(within(table).getByText("good")).toBeVisible()
    expect(within(table).getByText('["naka","nga","def"]')).toBeVisible()

    expect(
      within(table).getByRole("button", { name: "Play audio, row 0" })
    ).toBeVisible()
    const audio = table.querySelector("audio")
    expect(audio?.getAttribute("src")).toMatch(
      /\/api\/v1\/datasets\/galsenai\/wolof_tts\/media\?column=audio&config=default&row_idx=0&split=train$/
    )
    expect(audio).toHaveAttribute("preload", "none")
    expect(
      within(table).getByRole("link", { name: "Download audio, row 0" })
    ).toHaveAttribute(
      "href",
      expect.stringMatching(
        /\/media\?column=audio&config=default&row_idx=0&split=train&download=1$/
      ) as string
    )
    expect(
      within(table).getByRole("link", { name: "Review row 0" })
    ).toHaveAttribute(
      "href",
      "/review?dataset=galsenai%2Fwolof_tts&config=default&split=train&row=0"
    )
    // The scroll container is reachable from the keyboard.
    expect(screen.getByRole("region", { name: /Rows 1 to 2/ })).toHaveAttribute(
      "tabindex",
      "0"
    )
  })

  it("paginates by offset without loading the whole split", async () => {
    const user = userEvent.setup()
    mockExplorer()
    const { router } = renderCatalogRoute(EXPLORER)
    await screen.findByRole("table")

    await user.click(screen.getByRole("button", { name: /page 2/i }))
    await waitFor(() => expect(router.state.location.search).toBe("?page=2"))
    await waitFor(() =>
      expect(requestsTo(ROWS_PATH).at(-1)?.get("offset")).toBe("25")
    )

    const jump = screen.getByRole("spinbutton", { name: "Go to page" })
    await user.clear(jump)
    await user.type(jump, "1000")
    await user.click(screen.getByRole("button", { name: "Go" }))
    await waitFor(() =>
      expect(requestsTo(ROWS_PATH).at(-1)?.get("offset")).toBe("24975")
    )
    // Jumps past the end clamp to the last page (36,009 rows / 25).
    await user.clear(screen.getByRole("spinbutton", { name: "Go to page" }))
    await user.type(
      screen.getByRole("spinbutton", { name: "Go to page" }),
      "99999"
    )
    await user.click(screen.getByRole("button", { name: "Go" }))
    await waitFor(() => expect(router.state.location.search).toBe("?page=1441"))
    for (const params of requestsTo(ROWS_PATH)) {
      expect(Number(params.get("length"))).toBeLessThanOrEqual(50)
    }
  })

  it("changes page size and split through the URL", async () => {
    const user = userEvent.setup()
    mockExplorer()
    const { router } = renderCatalogRoute(`${EXPLORER}?page=3`)
    await screen.findByRole("table")

    await user.click(screen.getByRole("combobox", { name: "Rows per page" }))
    await user.click(await screen.findByRole("option", { name: "50" }))
    await waitFor(() => expect(router.state.location.search).toBe("?rows=50"))
    await waitFor(() =>
      expect(requestsTo(ROWS_PATH).at(-1)?.toString()).toBe(
        "config=default&split=train&offset=0&length=50"
      )
    )

    await user.click(screen.getByRole("combobox", { name: "Split" }))
    await user.click(await screen.findByRole("option", { name: /test/ }))
    await waitFor(() =>
      expect(router.state.location.search).toBe(
        "?config=default&split=test&rows=50"
      )
    )
  })

  it("hides and restores columns", async () => {
    const user = userEvent.setup()
    mockExplorer()
    renderCatalogRoute(EXPLORER)
    const table = await screen.findByRole("table")

    await user.click(screen.getByRole("button", { name: /Columns/ }))
    await user.click(
      await screen.findByRole("menuitemcheckbox", { name: "tokens" })
    )
    expect(
      within(table).queryByRole("columnheader", { name: /tokens/ })
    ).not.toBeInTheDocument()
    await user.click(screen.getByRole("menuitem", { name: "Show all columns" }))
    expect(
      within(table).getByRole("columnheader", { name: /tokens/ })
    ).toBeInTheDocument()
  })

  it("truncates long text with an expand toggle and copies cells", async () => {
    const user = userEvent.setup()
    const writeText = vi.fn<(text: string) => Promise<void>>(() =>
      Promise.resolve()
    )
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText },
      configurable: true,
    })
    mockExplorer()
    renderCatalogRoute(EXPLORER)
    await screen.findByRole("table")

    const toggle = screen.getByRole("button", { name: "Show more" })
    expect(toggle).toHaveAttribute("aria-expanded", "false")
    await user.click(toggle)
    expect(screen.getByRole("button", { name: "Show less" })).toHaveAttribute(
      "aria-expanded",
      "true"
    )
    expect(
      screen.getByText("Shortened in the Hugging Face preview")
    ).toBeVisible()

    await user.click(screen.getByRole("button", { name: "Copy text of row 0" }))
    expect(writeText).toHaveBeenCalledWith("Naka nga def?")
    expect(
      await screen.findByRole("button", { name: "Copied text of row 0" })
    ).toBeInTheDocument()
  })

  it("shows a retry fallback when an audio clip fails to load", async () => {
    const user = userEvent.setup()
    mockExplorer()
    renderCatalogRoute(EXPLORER)
    const table = await screen.findByRole("table")

    const audio = table.querySelector("audio")
    expect(audio).not.toBeNull()
    fireEvent.error(audio as HTMLAudioElement)

    await user.click(
      await screen.findByRole("button", {
        name: "Retry loading audio, row 0",
      })
    )
    expect(table.querySelector("audio")?.getAttribute("src")).toMatch(
      /&retry=1$/
    )
  })

  it("uses a card layout on small screens", async () => {
    setViewport(false)
    mockExplorer()
    renderCatalogRoute(EXPLORER)

    const list = await screen.findByRole("list", { name: "Rows" })
    expect(screen.queryByRole("table")).not.toBeInTheDocument()
    expect(within(list).getByRole("heading", { name: "Row 0" })).toBeVisible()
    expect(
      within(list).getByRole("button", { name: "Play audio, row 0" })
    ).toBeVisible()
  })

  it("explains splits Hugging Face cannot preview", async () => {
    mockExplorer(() =>
      jsonResponse(
        {
          error: {
            code: "preview_unsupported",
            message: "Hugging Face cannot preview rows for this dataset.",
          },
        },
        502
      )
    )
    renderCatalogRoute(EXPLORER)

    expect(
      await screen.findByRole("heading", {
        name: "Hugging Face cannot preview this split",
      })
    ).toBeInTheDocument()
    expect(
      screen.getByRole("link", { name: /Open the viewer on Hugging Face/ })
    ).toHaveAttribute(
      "href",
      "https://huggingface.co/datasets/galsenai/wolof_tts/viewer"
    )
  })

  it("offers a retry when Hugging Face is down", async () => {
    const user = userEvent.setup()
    let calls = 0
    mockExplorer((url) => {
      calls += 1
      return calls <= 3
        ? jsonResponse(
            {
              error: {
                code: "upstream_unavailable",
                message: "Hugging Face previews are unavailable right now.",
              },
            },
            503
          )
        : jsonResponse(
            rowsResponse({ offset: Number(url.searchParams.get("offset")) })
          )
    })
    renderCatalogRoute(EXPLORER)

    expect(
      await screen.findByRole(
        "heading",
        { name: "Rows could not be loaded" },
        { timeout: 5000 }
      )
    ).toBeInTheDocument()
    await user.click(screen.getByRole("button", { name: "Try again" }))
    expect(await screen.findByRole("table")).toBeInTheDocument()
  })

  it("falls back to upstream splits when the catalog has none", async () => {
    mockExplorer(undefined, datasetDetail({ configs: [] }))
    renderCatalogRoute(EXPLORER)

    await screen.findByRole("table")
    expect(requestsTo(ROWS_PATH)[0]?.toString()).toBe(
      "config=wo&split=dev&offset=0&length=25"
    )
  })
})
