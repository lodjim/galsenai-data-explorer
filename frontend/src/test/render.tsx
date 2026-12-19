import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render } from "@testing-library/react"
import { createMemoryRouter, RouterProvider } from "react-router"

import { DatasetDetailPage } from "@/features/catalog/dataset-detail-page"
import { DatasetsPage } from "@/features/catalog/datasets-page"

/** Renders the catalog routes at `path` with a fresh, retry-free query client. */
export function renderCatalogRoute(path: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, staleTime: 0 } },
  })
  const router = createMemoryRouter(
    [
      { path: "/datasets", element: <DatasetsPage /> },
      {
        path: "/datasets/:namespace/:name/:tab?",
        element: <DatasetDetailPage />,
      },
      { path: "*", element: <p>Elsewhere</p> },
    ],
    { initialEntries: [path] }
  )
  const result = render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
  return { ...result, router }
}
