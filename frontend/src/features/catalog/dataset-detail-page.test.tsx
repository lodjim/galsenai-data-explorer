import { screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"

import { jsonResponse, mockApi } from "@/test/fetch-mock"
import { datasetDetail } from "@/test/fixtures"
import { renderCatalogRoute } from "@/test/render"

function mockDetail(status = 200) {
  mockApi({
    "/api/v1/datasets/galsenai/wolof_tts": () =>
      status === 200
        ? jsonResponse(datasetDetail())
        : jsonResponse(
            {
              error: {
                code: "dataset_not_found",
                message:
                  "Dataset galsenai/wolof_tts was not found in the catalog.",
              },
            },
            status
          ),
  })
}

describe("DatasetDetailPage", () => {
  it("renders the overview with README, schema, and download panel", async () => {
    mockDetail()
    renderCatalogRoute("/datasets/galsenai/wolof_tts")

    expect(
      await screen.findByRole("heading", { name: "Wolof TTS" })
    ).toBeInTheDocument()
    expect(
      screen.getByRole("heading", { level: 1, name: "wolof_tts" })
    ).toBeInTheDocument()
    expect(screen.getByText("Speech for everyone.")).toBeVisible()

    const splits = screen.getByRole("table", {
      name: /Splits of the default config/,
    })
    expect(
      within(splits).getByRole("rowheader", { name: "train" })
    ).toBeVisible()
    expect(within(splits).getByText("36,009")).toBeVisible()

    expect(
      screen.getByRole("link", { name: /Download from Hugging Face/ })
    ).toHaveAttribute(
      "href",
      "https://huggingface.co/datasets/galsenai/wolof_tts"
    )
    expect(
      screen.getByRole("link", {
        name: /Download data\/train-00000-of-00001.parquet/,
      })
    ).toHaveAttribute(
      "href",
      "/api/v1/datasets/galsenai/wolof_tts/download?file=data%2Ftrain-00000-of-00001.parquet"
    )
    expect(screen.getByText(/@misc\{galsenai2026/)).toBeInTheDocument()
    expect(
      screen.getByRole("link", { name: "Review this dataset" })
    ).toHaveAttribute("href", "/review?dataset=galsenai%2Fwolof_tts")

    expect(document.title).toBe("galsenai/wolof_tts · GalsenAI Data Explorer")
    expect(
      document.head.querySelector('meta[name="description"]')
    ).toHaveAttribute("content", "Wolof text-to-speech recordings")
    expect(screen.getByRole("link", { name: "Overview" })).toHaveAttribute(
      "aria-current",
      "page"
    )
  })

  it("copies the load_dataset snippet with the real repo id", async () => {
    const user = userEvent.setup()
    const writeText = vi.fn<(text: string) => Promise<void>>(() =>
      Promise.resolve()
    )
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText },
      configurable: true,
    })
    mockDetail()
    renderCatalogRoute("/datasets/galsenai/wolof_tts")

    await user.click(
      await screen.findByRole("button", { name: "Copy Datasets snippet" })
    )
    expect(writeText).toHaveBeenCalledWith(
      'from datasets import load_dataset\n\nds = load_dataset("galsenai/wolof_tts")'
    )
    expect(
      await screen.findByRole("button", { name: "Datasets snippet copied" })
    ).toBeInTheDocument()
  })

  it("deep-links to the Data Explorer and Quality tabs", async () => {
    mockDetail()
    const { router } = renderCatalogRoute(
      "/datasets/galsenai/wolof_tts/explorer"
    )

    expect(
      await screen.findByRole("heading", {
        name: "Row previews are on the way",
      })
    ).toBeInTheDocument()
    expect(screen.getByRole("link", { name: "Data Explorer" })).toHaveAttribute(
      "aria-current",
      "page"
    )

    await userEvent.click(screen.getByRole("link", { name: "Quality" }))
    expect(router.state.location.pathname).toBe(
      "/datasets/galsenai/wolof_tts/quality"
    )
    expect(
      await screen.findByRole("heading", { name: "Community quality" })
    ).toBeInTheDocument()
  })

  it("shows a not-found state for unknown datasets and sections", async () => {
    mockDetail(404)
    renderCatalogRoute("/datasets/galsenai/wolof_tts")
    expect(
      await screen.findByRole("heading", { name: "Dataset not found" })
    ).toBeInTheDocument()
    expect(
      screen.getByRole("link", { name: /Back to the catalog/ })
    ).toHaveAttribute("href", "/datasets")
  })

  it("rejects unknown tabs", async () => {
    mockDetail()
    renderCatalogRoute("/datasets/galsenai/wolof_tts/settings")
    expect(
      await screen.findByRole("heading", { name: "This page does not exist" })
    ).toBeInTheDocument()
  })
})
