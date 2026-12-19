import { AudioLines } from "lucide-react"

import { cn } from "@/lib/utils"

interface BrandMarkProps {
  className?: string
}

export function BrandMark({ className }: BrandMarkProps) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "flex size-9 shrink-0 items-center justify-center bg-primary text-primary-foreground",
        className
      )}
    >
      <AudioLines className="size-5" strokeWidth={2.25} />
    </span>
  )
}
