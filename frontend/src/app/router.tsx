import { createBrowserRouter } from "react-router"

import { RouteErrorPage } from "@/app/route-error-page"
import { AppShell } from "@/components/layout/app-shell"
import { DatasetPlaceholderPage } from "@/features/catalog/dataset-placeholder-page"
import { DatasetsPage } from "@/features/catalog/datasets-page"
import { DesignPage } from "@/features/design/design-page"
import { HomePage } from "@/features/home/home-page"
import { LeaderboardPage } from "@/features/leaderboard/leaderboard-page"
import { NotFoundPage } from "@/features/not-found/not-found-page"
import { ReviewPage } from "@/features/review/review-page"
import { ContributePage } from "@/features/submissions/contribute-page"

export const router = createBrowserRouter([
  {
    path: "/",
    element: <AppShell />,
    errorElement: <RouteErrorPage />,
    children: [
      { index: true, element: <HomePage /> },
      { path: "datasets", element: <DatasetsPage /> },
      {
        path: "datasets/:namespace/:name",
        element: <DatasetPlaceholderPage />,
      },
      { path: "review", element: <ReviewPage /> },
      { path: "contribute", element: <ContributePage /> },
      { path: "leaderboard", element: <LeaderboardPage /> },
      { path: "design", element: <DesignPage /> },
      { path: "*", element: <NotFoundPage /> },
    ],
  },
])
