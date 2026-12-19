import {
  CircleCheck,
  CircleX,
  Info,
  LoaderCircle,
  TriangleAlert,
} from "lucide-react"
import type { CSSProperties } from "react"
import { Toaster as Sonner, type ToasterProps } from "sonner"

import { useTheme } from "@/components/theme-provider"

export function Toaster({ ...props }: ToasterProps) {
  const { theme } = useTheme()

  return (
    <Sonner
      theme={theme}
      position="bottom-right"
      closeButton
      icons={{
        success: <CircleCheck className="size-4 text-success" />,
        error: <CircleX className="size-4 text-destructive" />,
        info: <Info className="size-4 text-info" />,
        warning: <TriangleAlert className="size-4 text-warning" />,
        loading: (
          <LoaderCircle className="size-4 animate-spin text-muted-foreground motion-reduce:animate-none" />
        ),
      }}
      toastOptions={{
        classNames: {
          toast:
            "rounded-md border border-border bg-card font-sans text-card-foreground shadow-lift",
          title: "text-sm font-medium text-card-foreground",
          description: "text-xs leading-5 text-muted-foreground",
          actionButton:
            "rounded-sm bg-primary text-primary-foreground hover:bg-primary/90",
          cancelButton:
            "rounded-sm bg-secondary text-secondary-foreground hover:bg-secondary/80",
          closeButton:
            "border-border bg-card text-muted-foreground hover:bg-secondary hover:text-foreground",
        },
      }}
      style={
        {
          "--normal-bg": "var(--card)",
          "--normal-text": "var(--card-foreground)",
          "--normal-border": "var(--border)",
          "--border-radius": "var(--radius-md)",
        } as CSSProperties
      }
      {...props}
    />
  )
}
