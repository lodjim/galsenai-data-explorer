import { cva, type VariantProps } from "class-variance-authority"
import type { ComponentProps } from "react"

import { cn } from "@/lib/utils"

const badgeVariants = cva(
  "inline-flex w-fit shrink-0 items-center gap-1 border px-2 py-0.5 text-[10px] leading-4 font-semibold tracking-[0.12em] uppercase",
  {
    variants: {
      variant: {
        default: "border-transparent bg-primary text-primary-foreground",
        secondary: "border-transparent bg-secondary text-secondary-foreground",
        outline: "border-border bg-transparent text-foreground",
        success:
          "border-emerald-700/25 bg-emerald-500/10 text-emerald-800 dark:border-emerald-300/25 dark:text-emerald-300",
        warning:
          "border-amber-700/25 bg-amber-500/10 text-amber-800 dark:border-amber-300/25 dark:text-amber-300",
        danger:
          "border-red-700/25 bg-red-500/10 text-red-800 dark:border-red-300/25 dark:text-red-300",
        muted: "border-border bg-muted text-muted-foreground",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

export interface BadgeProps
  extends ComponentProps<"span">, VariantProps<typeof badgeVariants> {}

export function Badge({ className, variant, ...props }: BadgeProps) {
  return (
    <span
      data-slot="badge"
      className={cn(badgeVariants({ variant }), className)}
      {...props}
    />
  )
}

export { badgeVariants }
