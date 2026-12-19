import type { DatasetDetail } from "@/api/types"
import { DataExplorer } from "@/features/explorer/data-explorer"

/** Mount point for the Data Explorer tab of the dataset detail page. */
export function DatasetExplorerSlot({ dataset }: { dataset: DatasetDetail }) {
  return <DataExplorer namespace={dataset.namespace} name={dataset.name} />
}
