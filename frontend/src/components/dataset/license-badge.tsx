import { Scale } from "lucide-react"

import { Badge, type BadgeProps } from "@/components/ui/badge"
import { formatLicense } from "@/lib/format"
import { cn } from "@/lib/utils"

interface LicenseBadgeProps extends Omit<BadgeProps, "variant" | "children"> {
  license: string
}

export function LicenseBadge({
  license,
  className,
  ...props
}: LicenseBadgeProps) {
  return (
    <Badge
      variant="muted"
      title={`License: ${formatLicense(license)}`}
      className={cn(
        "gap-1.5 font-sans text-[11px] font-medium tracking-normal normal-case",
        className
      )}
      {...props}
    >
      <Scale className="size-3 text-earth" aria-hidden="true" />
      {formatLicense(license)}
    </Badge>
  )
}
