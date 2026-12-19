import { Badge, type BadgeProps } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

interface LanguageBadgeProps extends Omit<BadgeProps, "variant" | "children"> {
  code: string
  name?: string
}

export function LanguageBadge({
  code,
  name,
  className,
  ...props
}: LanguageBadgeProps) {
  return (
    <Badge
      variant="outline"
      title={name ? `${name} (${code})` : code}
      className={cn(
        "gap-1.5 font-sans text-[11px] font-medium tracking-normal normal-case",
        className
      )}
      {...props}
    >
      <span className="font-mono text-[10px] font-semibold tracking-[0.08em] text-primary uppercase">
        {code}
      </span>
      {name && <span>{name}</span>}
    </Badge>
  )
}
