import {
  BadgeCheck,
  CircleDot,
  CircleX,
  TriangleAlert,
  type LucideIcon,
} from "lucide-react"

import type { QualityStatus } from "@/api/types"
import { Badge, type BadgeProps } from "@/components/ui/badge"

interface QualityMeta {
  label: string
  variant: NonNullable<BadgeProps["variant"]>
  icon: LucideIcon
}

const QUALITY_META: Record<QualityStatus, QualityMeta> = {
  verified: { label: "Verified", variant: "success", icon: BadgeCheck },
  needs_review: {
    label: "Needs review",
    variant: "warning",
    icon: TriangleAlert,
  },
  disputed: { label: "Disputed", variant: "danger", icon: CircleX },
  unrated: { label: "Unrated", variant: "muted", icon: CircleDot },
}

interface QualityBadgeProps {
  status: QualityStatus
  className?: string
}

export function QualityBadge({ status, className }: QualityBadgeProps) {
  const meta = QUALITY_META[status]
  const Icon = meta.icon

  return (
    <Badge variant={meta.variant} className={className}>
      <Icon className="size-3" aria-hidden="true" />
      {meta.label}
    </Badge>
  )
}
