import { ArrowLeft, Compass, Home } from "lucide-react"
import { Link } from "react-router"

import { Button } from "@/components/ui/button"

export function NotFoundPage() {
  return (
    <section className="relative overflow-hidden">
      <div
        aria-hidden="true"
        className="bg-grid pointer-events-none absolute inset-0 [mask-image:linear-gradient(to_bottom,black,transparent_90%)] opacity-60"
      />
      <div className="relative mx-auto max-w-6xl px-4 py-24 sm:px-6 lg:py-32">
        <p className="font-mono text-[11px] font-medium tracking-[0.2em] text-primary uppercase">
          Error 404 · Off the map
        </p>
        <p
          aria-hidden="true"
          className="mt-6 font-mono text-7xl font-semibold tracking-[-0.07em] text-muted-foreground/35 sm:text-8xl"
        >
          404
        </p>
        <h1 className="mt-4 max-w-2xl text-3xl font-semibold tracking-[-0.035em] text-balance sm:text-4xl">
          This page is not in the catalog.
        </h1>
        <p className="mt-4 max-w-xl text-base leading-7 text-muted-foreground">
          The address may have changed, or the page was never here. Head back to
          the catalog to keep exploring.
        </p>
        <div className="mt-8 flex flex-wrap gap-3">
          <Button asChild>
            <Link to="/">
              <Home aria-hidden="true" />
              Back home
            </Link>
          </Button>
          <Button asChild variant="outline">
            <Link to="/datasets">
              <Compass aria-hidden="true" />
              Explore datasets
            </Link>
          </Button>
        </div>
        <p className="mt-10 inline-flex items-center gap-2 font-mono text-[11px] text-muted-foreground">
          <ArrowLeft className="size-3.5" aria-hidden="true" />
          Check the address, or start again from the home page.
        </p>
      </div>
    </section>
  )
}
