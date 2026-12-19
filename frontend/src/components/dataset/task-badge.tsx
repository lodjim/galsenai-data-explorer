import {
  AudioLines,
  Headphones,
  Languages,
  Layers,
  PenLine,
  type LucideIcon,
} from "lucide-react"

import { Badge, type BadgeProps } from "@/components/ui/badge"
import { formatTaskLabel } from "@/lib/format"
import { cn } from "@/lib/utils"

const TASK_ICONS: Record<string, LucideIcon> = {
  "automatic-speech-recognition": Headphones,
  "text-to-speech": AudioLines,
  translation: Languages,
  "text-generation": PenLine,
  "text-classification": PenLine,
  "token-classification": PenLine,
  "sentence-similarity": PenLine,
  summarization: PenLine,
  "question-answering": PenLine,
}

interface TaskBadgeProps extends Omit<BadgeProps, "variant" | "children"> {
  task: string
}

export function TaskBadge({ task, className, ...props }: TaskBadgeProps) {
  const Icon = TASK_ICONS[task] ?? Layers

  return (
    <Badge
      variant="secondary"
      className={cn(
        "gap-1.5 font-sans text-[11px] font-medium tracking-normal normal-case",
        className
      )}
      {...props}
    >
      <Icon className="size-3 text-primary" aria-hidden="true" />
      {formatTaskLabel(task)}
    </Badge>
  )
}
