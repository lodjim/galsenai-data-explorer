import { useEffect } from "react"

const SITE_NAME = "GalsenAI Data Explorer"

interface PageMeta {
  /** Page-specific title; the site name is appended. */
  title?: string
  description?: string
}

function upsertMeta(attribute: "name" | "property", key: string) {
  let element = document.head.querySelector<HTMLMetaElement>(
    `meta[${attribute}="${key}"]`
  )
  if (!element) {
    element = document.createElement("meta")
    element.setAttribute(attribute, key)
    document.head.append(element)
  }
  return element
}

/**
 * Sets the document title and description (plus Open Graph equivalents) while
 * the page is mounted, then restores the previous values. It updates the tags
 * from index.html instead of adding duplicates.
 */
export function usePageMeta({ title, description }: PageMeta): void {
  useEffect(() => {
    const fullTitle = title ? `${title} · ${SITE_NAME}` : SITE_NAME
    const previousTitle = document.title
    const tags = [
      { element: upsertMeta("name", "description"), value: description },
      { element: upsertMeta("property", "og:title"), value: fullTitle },
      { element: upsertMeta("property", "og:description"), value: description },
    ]
    const previous = tags.map(({ element }) => element.getAttribute("content"))

    document.title = fullTitle
    for (const { element, value } of tags) {
      if (value) {
        element.setAttribute("content", value)
      }
    }

    return () => {
      document.title = previousTitle
      tags.forEach(({ element }, index) => {
        const value = previous[index]
        if (value === null) {
          element.removeAttribute("content")
        } else {
          element.setAttribute("content", value)
        }
      })
    }
  }, [title, description])
}
