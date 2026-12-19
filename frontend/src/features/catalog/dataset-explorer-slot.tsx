import { Rows3 } from "lucide-react"

import type { DatasetDetail } from "@/api/types"
import { EmptyState } from "@/components/states/empty-state"

/**
 * Mount point for the Data Explorer tab.
 *
 * GAL-14 (row previews) replaces the body of this component with
 * `<DataExplorer namespace={dataset.namespace} name={dataset.name} />` from
 * `features/explorer/`. Keep this signature stable so the swap is one line.
 */
export function DatasetExplorerSlot({ dataset }: { dataset: DatasetDetail }) {
  return (
    <EmptyState
      icon={Rows3}
      title="Row previews are on the way"
      description={`Soon you will be able to page through ${dataset.id} here, listen to audio clips, and filter rows without leaving the site.`}
      action={
        <a
          href={`${dataset.hf_url}/viewer`}
          target="_blank"
          rel="noopener noreferrer"
          className="text-sm font-medium text-primary underline-offset-4 hover:underline"
        >
          Preview the rows on Hugging Face
        </a>
      }
    />
  )
}
