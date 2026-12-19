import { useState, type ReactNode } from "react"
import {
  Bookmark,
  Check,
  ChevronDown,
  Copy,
  Database,
  Languages,
  MoreHorizontal,
  Palette,
  Rows3,
  Vote,
  Waves,
} from "lucide-react"
import { toast } from "sonner"

import { PageHeader } from "@/components/layout/page-header"
import { EmptyState } from "@/components/ui/empty-state"
import { LanguageBadge } from "@/components/dataset/language-badge"
import { LicenseBadge } from "@/components/dataset/license-badge"
import { QualityBadge } from "@/components/dataset/quality-badge"
import { StatTile } from "@/components/dataset/stat-tile"
import { TaskBadge } from "@/components/dataset/task-badge"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Pagination } from "@/components/ui/pagination"
import { Progress } from "@/components/ui/progress"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Textarea } from "@/components/ui/textarea"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { copyToClipboard } from "@/lib/clipboard"
import { cn } from "@/lib/utils"

const SURFACE_TOKENS = [
  {
    name: "--background / --foreground",
    preview: "bg-background text-foreground",
    note: "Page canvas and default ink",
  },
  {
    name: "--card / --card-foreground",
    preview: "bg-card text-card-foreground",
    note: "Panels and catalog entries",
  },
  {
    name: "--popover / --popover-foreground",
    preview: "bg-popover text-popover-foreground",
    note: "Menus, selects, dialogs",
  },
  {
    name: "--primary / --primary-foreground",
    preview: "bg-primary text-primary-foreground",
    note: "Forest green action color",
  },
  {
    name: "--secondary / --secondary-foreground",
    preview: "bg-secondary text-secondary-foreground",
    note: "Resting controls and chips",
  },
  {
    name: "--muted / --muted-foreground",
    preview: "bg-muted text-muted-foreground",
    note: "Quiet surfaces and helper text",
  },
  {
    name: "--accent / --accent-foreground",
    preview: "bg-accent text-accent-foreground",
    note: "Warm highlight surfaces",
  },
  {
    name: "--earth / --earth-foreground",
    preview: "bg-earth text-earth-foreground",
    note: "Clay accent for editorial detail",
  },
] as const

const STATUS_TOKENS = [
  {
    name: "--success",
    preview: "bg-success text-success-foreground",
    note: "Verified datasets, approvals",
  },
  {
    name: "--warning",
    preview: "bg-warning text-warning-foreground",
    note: "Needs review, caution",
  },
  {
    name: "--destructive",
    preview: "bg-destructive text-destructive-foreground",
    note: "Disputes, destructive actions",
  },
  {
    name: "--info",
    preview: "bg-info text-info-foreground",
    note: "Neutral notices",
  },
] as const

const LINE_TOKENS = [
  {
    name: "--border",
    preview: "bg-border",
    note: "Hairline dividers",
    text: false,
  },
  {
    name: "--input",
    preview: "bg-input",
    note: "Control outlines (≥ 3:1)",
    text: false,
  },
  {
    name: "--ring",
    preview: "bg-ring",
    note: "Focus ring (≥ 3:1)",
    text: false,
  },
  {
    name: "--overlay",
    preview: "bg-overlay",
    note: "Dialog scrim",
    text: false,
  },
] as const

const BRAND_TOKENS = [
  { name: "brand-forest-950", className: "bg-brand-forest-950" },
  { name: "brand-forest-800", className: "bg-brand-forest-800" },
  { name: "brand-forest-600", className: "bg-brand-forest-600" },
  { name: "brand-leaf-500", className: "bg-brand-leaf-500" },
  { name: "brand-leaf-300", className: "bg-brand-leaf-300" },
  { name: "brand-clay-500", className: "bg-brand-clay-500" },
  { name: "brand-clay-300", className: "bg-brand-clay-300" },
  { name: "brand-gold-400", className: "bg-brand-gold-400" },
  { name: "brand-sand-100", className: "bg-brand-sand-100" },
] as const

const TYPE_SPECIMENS = [
  {
    token: "text-display-2xl",
    specs: "clamp 44–68px · 600 · -0.045em",
    className: "text-display-2xl font-display",
    sample: "Language data, checked.",
  },
  {
    token: "text-display-xl",
    specs: "clamp 36–52px · 600 · -0.04em",
    className: "text-display-xl font-display",
    sample: "One catalog. Four steps.",
  },
  {
    token: "text-display-lg",
    specs: "clamp 28–36px · 600 · -0.035em",
    className: "text-display-lg font-display",
    sample: "Quality, in the open.",
  },
  {
    token: "text-heading-lg",
    specs: "24px · 600 · -0.025em",
    className: "text-heading-lg font-display",
    sample: "Review queue",
  },
  {
    token: "text-heading",
    specs: "20px · 600 · -0.02em",
    className: "text-heading font-display",
    sample: "Featured datasets",
  },
  {
    token: "text-body-lg",
    specs: "18px / 1.75",
    className: "text-body-lg",
    sample:
      "Explore open datasets for West African languages, review rows, and help communities trust the data they build with.",
  },
  {
    token: "text-body",
    specs: "16px / 1.65",
    className: "text-body",
    sample:
      "Community votes roll up into a clear quality signal for every dataset in the catalog.",
  },
  {
    token: "text-small",
    specs: "14px / 1.55",
    className: "text-small",
    sample:
      "Use small text for card descriptions, helper copy, and table cells.",
  },
  {
    token: "text-caption",
    specs: "12px / 1.45",
    className: "text-caption",
    sample:
      "Coverage and vote counts are always shown next to a quality badge.",
  },
  {
    token: "text-label",
    specs: "11px · 600 · +0.16em · uppercase",
    className: "text-label font-mono uppercase",
    sample: "Catalog coverage",
  },
] as const

const RADIUS_TOKENS = [
  { token: "rounded-xs", value: "0.125rem" },
  { token: "rounded-sm", value: "0.25rem" },
  { token: "rounded-md", value: "0.375rem" },
  { token: "rounded-lg", value: "0.5rem" },
  { token: "rounded-xl", value: "0.75rem" },
  { token: "rounded-2xl", value: "1rem" },
] as const

const SHADOW_TOKENS = [
  {
    token: "shadow-hairline",
    className: "shadow-hairline",
    note: "Resting panels",
  },
  {
    token: "shadow-card",
    className: "shadow-card",
    note: "Hovered catalog cards",
  },
  {
    token: "shadow-lift",
    className: "shadow-lift",
    note: "Overlays and popovers",
  },
  {
    token: "shadow-solid",
    className: "shadow-solid",
    note: "Primary accent blocks",
  },
  {
    token: "shadow-solid-earth",
    className: "shadow-solid-earth",
    note: "Clay accent blocks",
  },
] as const

const SPACING_TOKENS = [
  { token: "stack-xs", value: "0.25rem" },
  { token: "stack-sm", value: "0.5rem" },
  { token: "stack", value: "1rem" },
  { token: "stack-lg", value: "1.5rem" },
  { token: "stack-xl", value: "2.5rem" },
] as const

const MOTION_TOKENS = [
  {
    token: "--duration-fast",
    value: "120ms",
    easing: "--ease-standard",
  },
  {
    token: "--duration-base",
    value: "180ms",
    easing: "--ease-standard",
  },
  {
    token: "--duration-slow",
    value: "280ms",
    easing: "--ease-emphasized",
  },
] as const

function Section({
  id,
  eyebrow,
  title,
  description,
  children,
}: {
  id: string
  eyebrow: string
  title: string
  description?: string
  children: ReactNode
}) {
  const headingId = `${id}-heading`

  return (
    <section
      id={id}
      aria-labelledby={headingId}
      className="scroll-mt-24 border-t py-12 first:border-t-0 lg:py-16"
    >
      <div className="max-w-2xl">
        <p className="font-mono text-[11px] font-medium tracking-[0.18em] text-primary uppercase">
          {eyebrow}
        </p>
        <h2
          id={headingId}
          className="mt-2 text-2xl font-semibold tracking-[-0.03em] text-balance sm:text-3xl"
        >
          {title}
        </h2>
        {description && (
          <p className="mt-3 text-sm leading-6 text-muted-foreground">
            {description}
          </p>
        )}
      </div>
      <div className="mt-8">{children}</div>
    </section>
  )
}

function DemoPanel({
  title,
  description,
  children,
  className,
}: {
  title: string
  description?: string
  children: ReactNode
  className?: string
}) {
  return (
    <div
      className={cn("rounded-lg border bg-card p-5 shadow-hairline", className)}
    >
      <div className="mb-4">
        <h3 className="text-sm font-semibold tracking-tight">{title}</h3>
        {description && (
          <p className="mt-1 text-xs leading-5 text-muted-foreground">
            {description}
          </p>
        )}
      </div>
      {children}
    </div>
  )
}

function ColorSwatches({
  tokens,
}: {
  tokens: readonly {
    readonly name: string
    readonly preview: string
    readonly note: string
    readonly text?: boolean
  }[]
}) {
  return (
    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
      {tokens.map((token) => (
        <div
          key={token.name}
          className="rounded-md border bg-card p-3 shadow-hairline"
        >
          <div
            className={cn(
              "flex h-16 items-center justify-center rounded-sm border font-display text-lg font-semibold",
              token.preview
            )}
          >
            {token.text !== false && "Aa"}
          </div>
          <p className="mt-3 font-mono text-[11px] text-foreground">
            {token.name}
          </p>
          <p className="mt-0.5 text-xs leading-5 text-muted-foreground">
            {token.note}
          </p>
        </div>
      ))}
    </div>
  )
}

interface DesignDemoProps {
  tab: string
  onTabChange: (value: string) => void
}

function PrimitiveDemos({ tab, onTabChange }: DesignDemoProps) {
  return (
    <div className="grid gap-5">
      <DemoPanel
        title="Button"
        description="Variants, sizes, disabled state, and asChild links."
      >
        <div className="flex flex-wrap items-center gap-3">
          <Button>Primary</Button>
          <Button variant="outline">Outline</Button>
          <Button variant="secondary">Secondary</Button>
          <Button variant="ghost">Ghost</Button>
          <Button variant="destructive">Destructive</Button>
          <Button variant="link">Link</Button>
          <Button disabled>Disabled</Button>
        </div>
        <div className="mt-5 flex flex-wrap items-center gap-3">
          <Button size="sm">Small</Button>
          <Button>Default</Button>
          <Button size="lg">Large</Button>
          <Button size="icon" aria-label="Bookmark dataset">
            <Bookmark aria-hidden="true" />
          </Button>
          <Button size="icon-sm" variant="outline" aria-label="More actions">
            <MoreHorizontal aria-hidden="true" />
          </Button>
        </div>
      </DemoPanel>

      <div className="grid gap-5 lg:grid-cols-2">
        <DemoPanel
          title="Input & label"
          description="Default, invalid, and disabled states with visible focus rings."
        >
          <div className="grid gap-5">
            <div className="grid gap-2">
              <Label htmlFor="design-search">Search datasets</Label>
              <Input
                id="design-search"
                placeholder="Wolof, speech recognition, CC BY 4.0…"
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="design-invalid">Repository URL</Label>
              <Input
                id="design-invalid"
                aria-invalid="true"
                aria-describedby="design-invalid-hint"
                defaultValue="huggingface.co/datasets/not-valid"
              />
              <p
                id="design-invalid-hint"
                className="text-xs leading-5 text-destructive"
              >
                Use https://huggingface.co/datasets/owner/name.
              </p>
            </div>
            <div className="grid gap-2">
              <Label htmlFor="design-disabled">Namespace</Label>
              <Input id="design-disabled" disabled defaultValue="galsenai" />
            </div>
          </div>
        </DemoPanel>

        <DemoPanel
          title="Textarea, select & checkbox"
          description="Native text entry alongside Radix controls."
        >
          <div className="grid gap-5">
            <div className="grid gap-2">
              <Label htmlFor="design-notes">Review note</Label>
              <Textarea
                id="design-notes"
                placeholder="What should a contributor fix in this row?"
                defaultValue="The clip cuts off before the final word."
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="design-language">Primary language</Label>
              <Select defaultValue="wo">
                <SelectTrigger id="design-language">
                  <SelectValue placeholder="Choose a language" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="wo">Wolof (wo)</SelectItem>
                  <SelectItem value="ff">Fulfulde (ff)</SelectItem>
                  <SelectItem value="srr">Serer (srr)</SelectItem>
                  <SelectItem value="mnk">Mandinka (mnk)</SelectItem>
                  <SelectItem value="dyo">Jola-Fonyi (dyo)</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="flex items-start gap-3 rounded-md border bg-background p-3">
              <Checkbox id="design-consent" defaultChecked />
              <div className="grid gap-1">
                <Label htmlFor="design-consent">
                  I have permission to list this dataset
                </Label>
                <p className="text-xs leading-5 text-muted-foreground">
                  Required before a submission can be reviewed.
                </p>
              </div>
            </div>
            <div className="flex items-center gap-3">
              <Checkbox id="design-disabled-checkbox" disabled />
              <Label htmlFor="design-disabled-checkbox">
                Disabled checkbox
              </Label>
            </div>
          </div>
        </DemoPanel>
      </div>

      <div className="grid gap-5 lg:grid-cols-2">
        <DemoPanel
          title="Tabs"
          description="Arrow-key navigation with roving focus."
        >
          <Tabs value={tab} onValueChange={onTabChange}>
            <TabsList aria-label="Dataset details">
              <TabsTrigger value="overview">Overview</TabsTrigger>
              <TabsTrigger value="quality">Quality</TabsTrigger>
              <TabsTrigger value="license">License</TabsTrigger>
            </TabsList>
            <TabsContent value="overview">
              <p className="rounded-md border bg-background p-4 text-sm leading-6 text-muted-foreground">
                Configs, splits, features, and files come from the stored
                Hugging Face snapshot.
              </p>
            </TabsContent>
            <TabsContent value="quality">
              <p className="rounded-md border bg-background p-4 text-sm leading-6 text-muted-foreground">
                Row votes roll up into dataset coverage, approval rate, and a
                quality badge.
              </p>
            </TabsContent>
            <TabsContent value="license">
              <p className="rounded-md border bg-background p-4 text-sm leading-6 text-muted-foreground">
                Each dataset keeps its own license; metadata stays open for
                discovery.
              </p>
            </TabsContent>
          </Tabs>
        </DemoPanel>

        <DemoPanel
          title="Dropdown, tooltip & dialog"
          description="Overlay primitives with focus traps, escape handling, and tokenized surfaces."
        >
          <div className="flex flex-wrap items-center gap-3">
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="outline">
                  Actions
                  <ChevronDown aria-hidden="true" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="start">
                <DropdownMenuLabel>Dataset</DropdownMenuLabel>
                <DropdownMenuGroup>
                  <DropdownMenuItem
                    onSelect={() => toast("Dataset preview opened")}
                  >
                    <Database aria-hidden="true" />
                    View overview
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    onSelect={() => {
                      void copyToClipboard("galsenai/wolof_tts").then(
                        () => toast.success("Reference copied"),
                        () => toast.error("Could not copy reference")
                      )
                    }}
                  >
                    <Copy aria-hidden="true" />
                    Copy reference
                    <DropdownMenuShortcut>⌘C</DropdownMenuShortcut>
                  </DropdownMenuItem>
                  <DropdownMenuItem>
                    <Bookmark aria-hidden="true" />
                    Save bookmark
                  </DropdownMenuItem>
                </DropdownMenuGroup>
                <DropdownMenuSeparator />
                <DropdownMenuItem variant="destructive">
                  <Waves aria-hidden="true" />
                  Remove from catalog
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>

            <Tooltip>
              <TooltipTrigger asChild>
                <Button variant="outline">
                  <Palette aria-hidden="true" />
                  Tooltip
                </Button>
              </TooltipTrigger>
              <TooltipContent>
                Votes are tied to the exact dataset revision and row hash.
              </TooltipContent>
            </Tooltip>

            <Dialog>
              <DialogTrigger asChild>
                <Button>Open dialog</Button>
              </DialogTrigger>
              <DialogContent>
                <DialogHeader>
                  <DialogTitle>Flag this row</DialogTitle>
                  <DialogDescription>
                    Moderators review reported rows against the current
                    revision. Add a short note so the next reviewer has context.
                  </DialogDescription>
                </DialogHeader>
                <div className="grid gap-2">
                  <Label htmlFor="design-dialog-note">Note</Label>
                  <Textarea
                    id="design-dialog-note"
                    placeholder="Wrong language in the transcript…"
                  />
                </div>
                <DialogFooter>
                  <DialogClose asChild>
                    <Button variant="outline">Cancel</Button>
                  </DialogClose>
                  <DialogClose asChild>
                    <Button
                      onClick={() =>
                        toast.success("Report submitted", {
                          description: "A moderator will review the row.",
                        })
                      }
                    >
                      Submit report
                    </Button>
                  </DialogClose>
                </DialogFooter>
              </DialogContent>
            </Dialog>
          </div>
          <p className="mt-4 text-xs leading-5 text-muted-foreground">
            Try Tab, Escape, and arrow keys inside the menu, tooltip trigger,
            and dialog.
          </p>
        </DemoPanel>
      </div>

      <div className="grid gap-5 lg:grid-cols-2">
        <DemoPanel
          title="Toast"
          description="Sonner toasts styled by semantic tokens."
        >
          <div className="flex flex-wrap gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={() =>
                toast.success("Vote recorded", {
                  description: "Row quality was recomputed.",
                })
              }
            >
              <Check aria-hidden="true" />
              Success
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() =>
                toast.error("Revision is stale", {
                  description: "Refresh the row before voting.",
                })
              }
            >
              Error
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() =>
                toast.warning("Low coverage", {
                  description: "Only 42% of rows have been reviewed.",
                })
              }
            >
              Warning
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() =>
                toast.info("New sync finished", {
                  description: "6 datasets are up to date.",
                })
              }
            >
              Info
            </Button>
          </div>
        </DemoPanel>

        <DemoPanel
          title="Progress"
          description="Radix progress bars with animated indicators."
        >
          <div className="grid gap-4">
            <div className="grid gap-2">
              <div className="flex items-center justify-between text-xs">
                <span className="font-medium">Review coverage</span>
                <span className="font-mono text-muted-foreground">68%</span>
              </div>
              <Progress value={68} aria-label="Review coverage" />
            </div>
            <div className="grid gap-2">
              <div className="flex items-center justify-between text-xs">
                <span className="font-medium">Approval rate</span>
                <span className="font-mono text-muted-foreground">82%</span>
              </div>
              <Progress value={82} aria-label="Approval rate" />
            </div>
            <div className="grid gap-2">
              <div className="flex items-center justify-between text-xs">
                <span className="font-medium">Unrated</span>
                <span className="font-mono text-muted-foreground">0%</span>
              </div>
              <Progress value={0} aria-label="Unrated" />
            </div>
          </div>
        </DemoPanel>
      </div>

      <div className="grid gap-5 lg:grid-cols-2">
        <DemoPanel
          title="Skeleton & avatar"
          description="Loading placeholders and fallback avatars."
        >
          <div className="flex flex-wrap items-center gap-4">
            <Avatar size="sm">
              <AvatarFallback>FL</AvatarFallback>
            </Avatar>
            <Avatar>
              <AvatarFallback>AD</AvatarFallback>
            </Avatar>
            <Avatar size="lg">
              <AvatarFallback>ML</AvatarFallback>
            </Avatar>
            <div className="min-w-0 flex-1 space-y-2">
              <Skeleton className="h-3 w-28" />
              <Skeleton className="h-4 w-full max-w-xs" />
              <Skeleton className="h-4 w-3/4 max-w-56" />
            </div>
          </div>
        </DemoPanel>

        <DemoPanel
          title="Pagination"
          description="Responsive page controls with range ellipses."
        >
          <PaginationDemo />
        </DemoPanel>
      </div>

      <DemoPanel
        title="Empty state"
        description="Used when a query succeeds with zero results."
      >
        <EmptyState
          icon={Database}
          title="No datasets match these filters"
          description="Try removing a language, task, or license filter, or submit a public Hugging Face dataset for review."
          action={
            <Button variant="outline" onClick={() => toast("Filters cleared")}>
              Clear filters
            </Button>
          }
        />
      </DemoPanel>
    </div>
  )
}

function PaginationDemo() {
  const [page, setPage] = useState(2)

  return (
    <>
      <Pagination page={page} totalPages={9} onPageChange={setPage} />
      <p className="mt-3 font-mono text-[11px] text-muted-foreground">
        Current page: {page} of 9
      </p>
    </>
  )
}

function DatasetComponentDemos() {
  return (
    <div className="grid gap-5">
      <div className="grid gap-5 lg:grid-cols-2">
        <DemoPanel
          title="Catalog metadata badges"
          description="Language, task, and license badges share the badge shell with calmer sentence-case labels."
        >
          <div className="flex flex-wrap items-center gap-2">
            <LanguageBadge code="wo" name="Wolof" />
            <LanguageBadge code="ff" name="Fulfulde" />
            <LanguageBadge code="srr" name="Serer" />
            <LanguageBadge code="mnk" />
          </div>
          <div className="mt-4 flex flex-wrap items-center gap-2">
            <TaskBadge task="automatic-speech-recognition" />
            <TaskBadge task="translation" />
            <TaskBadge task="text-to-speech" />
            <TaskBadge task="text-classification" />
          </div>
          <div className="mt-4 flex flex-wrap items-center gap-2">
            <LicenseBadge license="cc-by-4.0" />
            <LicenseBadge license="mit" />
            <LicenseBadge license="apache-2.0" />
            <LicenseBadge license="cc0-1.0" />
          </div>
        </DemoPanel>

        <DemoPanel
          title="Quality badges"
          description="Status colors always pair an icon with text, never color alone."
        >
          <div className="grid gap-3 sm:grid-cols-2">
            {(
              [
                ["verified", "3+ votes, approval ≥ 80%"],
                ["needs_review", "3+ votes, approval < 50%"],
                ["disputed", "4+ votes, approval 40–60%"],
                ["unrated", "Not enough evidence yet"],
              ] as const
            ).map(([status, rule]) => (
              <div
                key={status}
                className="flex flex-col items-start gap-2 rounded-md border bg-background p-3"
              >
                <QualityBadge status={status} />
                <p className="text-xs leading-5 text-muted-foreground">
                  {rule}
                </p>
              </div>
            ))}
          </div>
        </DemoPanel>
      </div>

      <DemoPanel
        title="StatTile"
        description="Reserved-height tiles for live platform stats with loading skeletons."
      >
        <div className="grid gap-px overflow-hidden rounded-md border bg-border sm:grid-cols-2 lg:grid-cols-4">
          <StatTile
            label="Datasets"
            value="6"
            hint="5 GalsenAI · 1 community"
            icon={Database}
          />
          <StatTile
            label="Rows"
            value="245.8K"
            hint="Across 16 configured splits"
            icon={Rows3}
          />
          <StatTile
            label="Languages"
            value="8"
            hint="West African language codes"
            icon={Languages}
          />
          <StatTile
            label="Reviews"
            value="—"
            hint="Loading skeleton state"
            icon={Vote}
            isLoading
          />
        </div>
      </DemoPanel>
    </div>
  )
}

export function DesignPage() {
  const [tab, setTab] = useState("overview")

  return (
    <>
      <PageHeader
        eyebrow="Design system"
        title="Tokens & primitives"
        description="The GalsenAI visual language: warm sand light mode, forest dark mode, editorial display type, and crisp accessible primitives. Toggle the theme to compare both palettes; every pair is tuned for WCAG AA contrast."
      >
        <div className="flex flex-wrap gap-2">
          <Badge variant="success">WCAG AA</Badge>
          <Badge variant="outline">OKLCH tokens</Badge>
          <Badge variant="outline">Keyboard ready</Badge>
          <Badge variant="earth">Reduced motion aware</Badge>
        </div>
      </PageHeader>

      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        <Section
          id="tokens-color"
          eyebrow="01 · Tokens"
          title="Color"
          description="Semantic tokens resolve to light and dark OKLCH palettes. Components reference the semantic names, never raw color values."
        >
          <div className="grid gap-10">
            <div>
              <h3 className="mb-4 font-mono text-[11px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
                Surfaces, actions & ink
              </h3>
              <ColorSwatches tokens={SURFACE_TOKENS} />
            </div>
            <div>
              <h3 className="mb-4 font-mono text-[11px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
                Status
              </h3>
              <ColorSwatches tokens={STATUS_TOKENS} />
            </div>
            <div className="grid gap-10 lg:grid-cols-[0.85fr_1.15fr]">
              <div>
                <h3 className="mb-4 font-mono text-[11px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
                  Lines & focus
                </h3>
                <ColorSwatches tokens={LINE_TOKENS} />
              </div>
              <div>
                <h3 className="mb-4 font-mono text-[11px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
                  Brand palette
                </h3>
                <div className="grid grid-cols-3 gap-3 sm:grid-cols-5 lg:grid-cols-3 xl:grid-cols-5">
                  {BRAND_TOKENS.map((token) => (
                    <div key={token.name}>
                      <div
                        className={cn(
                          "h-14 rounded-md border",
                          token.className
                        )}
                      />
                      <p className="mt-2 font-mono text-[10px] text-muted-foreground">
                        {token.name}
                      </p>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
        </Section>

        <Section
          id="tokens-type"
          eyebrow="02 · Tokens"
          title="Typography"
          description="Bricolage Grotesque for display and headings, Inter for body copy, and JetBrains Mono for metadata, labels, and numbers."
        >
          <div className="mb-6 grid gap-3 sm:grid-cols-3">
            {[
              {
                name: "Display",
                family: "font-display",
                sample: "Ndank ndank",
              },
              {
                name: "Body",
                family: "font-sans",
                sample: "Trusted language data",
              },
              {
                name: "Mono",
                family: "font-mono",
                sample: "wo · 245,800 rows",
              },
            ].map((font) => (
              <div
                key={font.name}
                className="rounded-md border bg-card p-4 shadow-hairline"
              >
                <p className="font-mono text-[10px] tracking-[0.14em] text-muted-foreground uppercase">
                  {font.name} · {font.family}
                </p>
                <p className={cn("mt-2 text-xl", font.family)}>{font.sample}</p>
              </div>
            ))}
          </div>

          <div className="divide-y rounded-lg border bg-card shadow-hairline">
            {TYPE_SPECIMENS.map((specimen) => (
              <div
                key={specimen.token}
                className="grid gap-3 p-5 md:grid-cols-[13rem_1fr] md:items-baseline"
              >
                <div>
                  <p className="font-mono text-[11px] text-foreground">
                    {specimen.token}
                  </p>
                  <p className="mt-1 text-xs text-muted-foreground">
                    {specimen.specs}
                  </p>
                </div>
                <p
                  className={cn("min-w-0 text-foreground", specimen.className)}
                >
                  {specimen.sample}
                </p>
              </div>
            ))}
          </div>
        </Section>

        <Section
          id="tokens-space"
          eyebrow="03 · Tokens"
          title="Radius, elevation, spacing & motion"
          description="Subtle rounded corners keep the editorial grid crisp while soft shadows and consistent spacing create calm hierarchy."
        >
          <div className="grid gap-5 lg:grid-cols-2">
            <DemoPanel title="Radius" description="--radius-xs → --radius-2xl">
              <div className="flex flex-wrap items-end gap-4">
                {RADIUS_TOKENS.map((radius) => (
                  <div key={radius.token} className="text-center">
                    <div
                      className={cn(
                        "size-16 border-2 border-primary/50 bg-secondary",
                        radius.token
                      )}
                    />
                    <p className="mt-2 font-mono text-[10px] text-foreground">
                      {radius.token.replace("rounded-", "")}
                    </p>
                    <p className="text-[10px] text-muted-foreground">
                      {radius.value}
                    </p>
                  </div>
                ))}
              </div>
            </DemoPanel>

            <DemoPanel title="Spacing" description="stack-* tokens (rem)">
              <div className="grid gap-3">
                {SPACING_TOKENS.map((space) => (
                  <div
                    key={space.token}
                    className="grid grid-cols-[7rem_1fr_3.5rem] items-center gap-3"
                  >
                    <span className="font-mono text-[11px] text-foreground">
                      {space.token}
                    </span>
                    <span
                      className="h-2 rounded-full bg-primary/70"
                      style={{ width: space.value }}
                    />
                    <span className="text-right font-mono text-[10px] text-muted-foreground">
                      {space.value}
                    </span>
                  </div>
                ))}
              </div>
            </DemoPanel>

            <DemoPanel title="Elevation" description="Tokenized shadow layers">
              <div className="grid grid-cols-2 gap-5 sm:grid-cols-3">
                {SHADOW_TOKENS.map((shadow) => (
                  <div key={shadow.token} className="text-center">
                    <div
                      className={cn(
                        "mx-auto flex size-16 items-center justify-center rounded-md border bg-card",
                        shadow.className
                      )}
                    >
                      <span className="font-mono text-[10px] text-muted-foreground">
                        Aa
                      </span>
                    </div>
                    <p className="mt-4 font-mono text-[10px] text-foreground">
                      shadow-{shadow.token.replace("shadow-", "")}
                    </p>
                    <p className="text-[10px] text-muted-foreground">
                      {shadow.note}
                    </p>
                  </div>
                ))}
              </div>
            </DemoPanel>

            <DemoPanel
              title="Motion"
              description="Hover each tile to preview the duration/easing pair."
            >
              <div className="grid gap-3">
                {MOTION_TOKENS.map((motion) => (
                  <div
                    key={motion.token}
                    className="group flex items-center justify-between gap-4 rounded-md border bg-background p-3"
                  >
                    <div>
                      <p className="font-mono text-[11px] text-foreground">
                        {motion.token} · {motion.value}
                      </p>
                      <p className="mt-0.5 text-xs text-muted-foreground">
                        {motion.easing}
                      </p>
                    </div>
                    <span
                      aria-hidden="true"
                      className={cn(
                        "size-8 shrink-0 rounded-sm bg-primary transition-transform group-hover:translate-x-2 motion-reduce:transform-none motion-reduce:transition-none",
                        motion.token === "--duration-fast" &&
                          "duration-[var(--duration-fast)]",
                        motion.token === "--duration-base" &&
                          "duration-[var(--duration-base)]",
                        motion.token === "--duration-slow" &&
                          "duration-[var(--duration-slow)]"
                      )}
                      style={{
                        transitionTimingFunction: `var(${motion.easing})`,
                      }}
                    />
                  </div>
                ))}
              </div>
              <p className="mt-4 text-xs leading-5 text-muted-foreground">
                All motion respects{" "}
                <code className="font-mono">prefers-reduced-motion</code>.
              </p>
            </DemoPanel>
          </div>
        </Section>

        <Section
          id="primitives"
          eyebrow="04 · Components"
          title="UI primitives"
          description="Every primitive supports keyboard navigation, visible focus, disabled states, and token-only colors. Buttons, menus, dialogs, and inputs are shown in their real interactive states."
        >
          <PrimitiveDemos tab={tab} onTabChange={setTab} />
        </Section>

        <Section
          id="dataset-components"
          eyebrow="05 · Components"
          title="Dataset components"
          description="Reusable presentational pieces shared by the catalog, landing page, and dataset workspace."
        >
          <DatasetComponentDemos />
        </Section>

        <Section
          id="card"
          eyebrow="06 · Components"
          title="Card"
          description="Composable card shell used for panels, empty states, and workspace sections."
        >
          <Card className="max-w-md">
            <CardHeader>
              <CardTitle>Dataset snapshot</CardTitle>
              <CardDescription>
                Stored metadata from the latest Hugging Face sync.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="flex items-center gap-2 font-mono text-xs text-muted-foreground">
                <span
                  className="size-1.5 rounded-full bg-success"
                  aria-hidden="true"
                />
                Last synced 2 hours ago
              </div>
              <p className="text-sm leading-6 text-muted-foreground">
                CardHeader, CardTitle, CardDescription, CardContent, and
                CardFooter compose without hard-coded colors.
              </p>
            </CardContent>
          </Card>
        </Section>
      </div>
    </>
  )
}
