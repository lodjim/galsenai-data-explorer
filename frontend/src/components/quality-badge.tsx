import type { QualityStatus } from "@/api/types"
import { Badge, type BadgeProps } from "@/components/ui/badge"

interface QualityMeta {
  label: string
  variant: NonNullable<BadgeProps["variant"]>
}

const QUALITY_META: Record<QualityStatus, QualityMeta> = {
  verified: { label: "Verified", variant: "success" },
  needs_review: { label: "Needs review", variant: "warning" },
  disputed: { label: "Disputed", variant: "danger" },
  unrated: { label: "Unrated", variant: "muted" },
}

export function QualityBadge({ status }: { status: QualityStatus }) {
  const meta = QUALITY_META[status]

  return <Badge variant={meta.variant}>{meta.label}</Badge>
}
