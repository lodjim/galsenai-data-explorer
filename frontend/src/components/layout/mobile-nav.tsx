import * as DialogPrimitive from "@radix-ui/react-dialog"
import { ChevronRight, Menu, X } from "lucide-react"
import { useState } from "react"
import { NavLink } from "react-router"

import { BrandMark } from "@/components/layout/brand-mark"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogClose,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { env } from "@/config/env"
import { cn } from "@/lib/utils"

export interface NavItem {
  to: string
  label: string
  end: boolean
  description: string
}

interface MobileNavProps {
  items: readonly NavItem[]
}

export function MobileNav({ items }: MobileNavProps) {
  const [open, setOpen] = useState(false)

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          className="md:hidden"
          aria-label="Open navigation menu"
        >
          <Menu aria-hidden="true" />
        </Button>
      </DialogTrigger>
      <DialogPortal>
        <DialogOverlay className="md:hidden" />
        <DialogPrimitive.Content
          data-slot="mobile-nav"
          className="fixed inset-y-0 right-0 z-50 flex w-[min(20rem,calc(100vw-2rem))] flex-col rounded-l-lg border-y-0 border-r-0 border-l bg-card text-card-foreground shadow-lift data-[state=closed]:animate-out data-[state=closed]:duration-[var(--duration-base)] data-[state=closed]:slide-out-to-right data-[state=open]:animate-in data-[state=open]:duration-[var(--duration-slow)] data-[state=open]:slide-in-from-right md:hidden"
        >
          <div className="flex items-center justify-between gap-3 border-b px-5 py-4">
            <div className="flex items-center gap-2.5">
              <BrandMark className="size-8" />
              <DialogTitle className="text-sm font-semibold tracking-tight">
                {env.appName}
              </DialogTitle>
            </div>
            <DialogClose asChild>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                aria-label="Close navigation menu"
              >
                <X aria-hidden="true" />
              </Button>
            </DialogClose>
          </div>
          <DialogDescription className="sr-only">
            Primary navigation links for {env.appName}.
          </DialogDescription>

          <nav
            aria-label="Mobile primary"
            className="flex-1 overflow-y-auto p-4"
          >
            <ul className="grid gap-1">
              {items.map((item) => (
                <li key={item.to}>
                  <NavLink
                    to={item.to}
                    end={item.end}
                    onClick={() => setOpen(false)}
                    className={({ isActive }) =>
                      cn(
                        "group flex items-start justify-between gap-3 rounded-md px-3 py-3 transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-card",
                        isActive
                          ? "bg-secondary text-foreground"
                          : "text-muted-foreground hover:bg-secondary/60 hover:text-foreground"
                      )
                    }
                  >
                    <span className="min-w-0">
                      <span className="block text-base font-medium">
                        {item.label}
                      </span>
                      <span className="mt-0.5 block text-xs leading-5 text-muted-foreground">
                        {item.description}
                      </span>
                    </span>
                    <ChevronRight
                      className="mt-1 size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5 motion-reduce:transition-none"
                      aria-hidden="true"
                    />
                  </NavLink>
                </li>
              ))}
            </ul>
          </nav>

          <p className="border-t px-5 py-4 text-xs leading-5 text-muted-foreground">
            Open West African language data, reviewed row by row.
          </p>
        </DialogPrimitive.Content>
      </DialogPortal>
    </Dialog>
  )
}
