import { ArrowLeft, BarChart3, Download, FileJson, Rows3 } from "lucide-react"
import { Link, useParams } from "react-router"

import { PageHeader } from "@/components/layout/page-header"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

const WORKSPACE_PANELS = [
  {
    icon: Rows3,
    title: "Preview rows",
    description:
      "Audio, images, and tabular rows streamed through the same-origin API proxy, with bounded page sizes.",
  },
  {
    icon: FileJson,
    title: "Inspect the schema",
    description:
      "Configs, splits, feature columns, dataset size, and file listings from the Hugging Face snapshot.",
  },
  {
    icon: BarChart3,
    title: "Check quality",
    description:
      "Review coverage, vote distribution, disputed rows, and the Wilson score behind the public badge.",
  },
]

export function DatasetPlaceholderPage() {
  const { namespace, name } = useParams()
  const repoId = namespace && name ? `${namespace}/${name}` : "Dataset"

  return (
    <>
      <PageHeader
        eyebrow="Dataset workspace"
        title={repoId}
        description="This dataset workspace is being wired to the catalog API. The route is ready, so links from the catalog will resolve here as browsing comes online."
      >
        <Button asChild variant="outline" size="sm">
          <Link to="/datasets">
            <ArrowLeft aria-hidden="true" />
            Back to catalog
          </Link>
        </Button>
      </PageHeader>

      <section className="mx-auto max-w-6xl px-4 py-10 sm:px-6 lg:py-12">
        <div className="mb-6 flex items-center gap-3">
          <Badge variant="muted">Foundation stage</Badge>
          <p className="text-sm text-muted-foreground">
            Preview, schema, quality, and download views land with catalog
            integration.
          </p>
        </div>

        <div className="grid gap-4 md:grid-cols-3">
          {WORKSPACE_PANELS.map((panel) => {
            const Icon = panel.icon

            return (
              <Card key={panel.title}>
                <CardHeader>
                  <span className="flex size-10 items-center justify-center border bg-secondary text-primary">
                    <Icon className="size-5" aria-hidden="true" />
                  </span>
                  <CardTitle className="mt-3">{panel.title}</CardTitle>
                  <CardDescription>{panel.description}</CardDescription>
                </CardHeader>
              </Card>
            )
          })}
        </div>

        <div className="mt-6 flex items-start gap-3 rounded-lg border bg-card p-5 text-sm leading-6 text-muted-foreground shadow-hairline">
          <Download
            className="mt-0.5 size-4 shrink-0 text-primary"
            aria-hidden="true"
          />
          <p>
            Downloads will redirect to Hugging Face only after validating the
            stored file path. Media previews stay on this origin through
            <code className="mx-1 font-mono text-xs text-foreground">
              /api/v1/datasets/{repoId}/media
            </code>
            so tokens and upstream hosts never reach the browser.
          </p>
        </div>
      </section>
    </>
  )
}
