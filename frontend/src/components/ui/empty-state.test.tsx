import { render, screen } from "@testing-library/react"
import { Database } from "lucide-react"
import { describe, expect, it } from "vitest"

import { EmptyState } from "./empty-state"

describe("EmptyState", () => {
  it("renders the title, description, and action", () => {
    render(
      <EmptyState
        icon={Database}
        title="No datasets yet"
        description="Run a catalog sync to import datasets."
        action={<button type="button">Sync now</button>}
      />
    )

    expect(
      screen.getByRole("heading", { name: "No datasets yet" })
    ).toBeInTheDocument()
    expect(
      screen.getByText("Run a catalog sync to import datasets.")
    ).toBeInTheDocument()
    expect(screen.getByRole("button", { name: "Sync now" })).toBeVisible()
  })

  it("omits the action slot when no action is given", () => {
    const { container } = render(
      <EmptyState icon={Database} title="Empty" description="Nothing here." />
    )

    expect(screen.queryByRole("button")).not.toBeInTheDocument()
    expect(container.querySelector("[data-slot=empty-state]")).not.toBeNull()
  })
})
