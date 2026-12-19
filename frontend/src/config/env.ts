export type AppEnvironment = "development" | "staging" | "production"

export interface AppEnv {
  readonly appName: string
  readonly appEnv: AppEnvironment
  /** Empty string means same-origin requests through the /api proxy. */
  readonly apiOrigin: string
}

const APP_ENVIRONMENTS: readonly AppEnvironment[] = [
  "development",
  "staging",
  "production",
]

function isAppEnvironment(value: string): value is AppEnvironment {
  return APP_ENVIRONMENTS.some((environment) => environment === value)
}

function parseApiOrigin(raw: string | undefined): string {
  const trimmed = raw?.trim() ?? ""

  if (trimmed === "") {
    return ""
  }

  let url: URL
  try {
    url = new URL(trimmed)
  } catch {
    throw new Error(
      `Invalid VITE_API_ORIGIN "${trimmed}". Use an empty value or an absolute http(s) origin such as http://localhost:8080.`
    )
  }

  if (url.protocol !== "http:" && url.protocol !== "https:") {
    throw new Error("VITE_API_ORIGIN must use http or https.")
  }

  if (url.origin !== trimmed.replace(/\/$/, "")) {
    throw new Error(
      "VITE_API_ORIGIN must be an origin only (no path, query, or fragment)."
    )
  }

  return url.origin
}

function parseAppEnvironment(
  raw: string | undefined,
  isProd: boolean
): AppEnvironment {
  const value = raw?.trim()

  if (!value) {
    return isProd ? "production" : "development"
  }

  if (!isAppEnvironment(value)) {
    throw new Error(
      `Invalid VITE_APP_ENV "${value}". Expected development, staging, or production.`
    )
  }

  return value
}

/** Validates and normalizes public build-time environment values. */
export function parseEnv(raw: ImportMetaEnv): AppEnv {
  const appName = raw.VITE_APP_NAME?.trim() || "GalsenAI Data Explorer"

  return Object.freeze({
    appName,
    appEnv: parseAppEnvironment(raw.VITE_APP_ENV, raw.PROD),
    apiOrigin: parseApiOrigin(raw.VITE_API_ORIGIN),
  })
}

export const env: AppEnv = parseEnv(import.meta.env)
