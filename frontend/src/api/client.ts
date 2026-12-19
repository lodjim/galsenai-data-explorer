import createClient, { type Middleware } from "openapi-fetch"

import { env } from "@/config/env"
import type { components, paths } from "./schema"

export type ErrorEnvelope = components["schemas"]["ErrorEnvelope"]
export type ErrorDetail = components["schemas"]["ErrorDetail"]

let csrfToken: string | null = null

/**
 * Stores the per-session CSRF token in memory only. It is returned by the auth
 * endpoints when a session is created and is never written to web storage.
 */
export function setCsrfToken(token: string | null): void {
  csrfToken = token
}

export function getCsrfToken(): string | null {
  return csrfToken
}

function createRequestId(): string {
  if (typeof crypto.randomUUID === "function") {
    return crypto.randomUUID()
  }

  return `${Date.now().toString(16)}-${Math.random().toString(16).slice(2)}`
}

const requestContextMiddleware: Middleware = {
  onRequest({ request }) {
    request.headers.set("Accept", "application/json")

    if (!request.headers.has("X-Request-ID")) {
      request.headers.set("X-Request-ID", createRequestId())
    }

    const method = request.method.toUpperCase()
    const isSafeMethod =
      method === "GET" || method === "HEAD" || method === "OPTIONS"

    if (csrfToken && !isSafeMethod) {
      request.headers.set("X-CSRF-Token", csrfToken)
    }

    return request
  },
}

/**
 * Typed same-origin API client built from backend/api/openapi.yaml.
 * Paths already include `/api/v1`, so `VITE_API_ORIGIN` is normally empty.
 */
export const api = createClient<paths>({
  baseUrl: env.apiOrigin,
  credentials: "include",
})

api.use(requestContextMiddleware)

export interface ApiErrorOptions {
  status: number
  code: string
  message: string
  details?: ErrorDetail["details"]
  requestId?: string | null
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details: ErrorDetail["details"] | undefined
  readonly requestId: string | null

  constructor(options: ApiErrorOptions) {
    super(options.message)
    this.name = "ApiError"
    this.status = options.status
    this.code = options.code
    this.details = options.details
    this.requestId = options.requestId ?? null
  }
}

export interface ApiResult<T> {
  data?: T
  error?: unknown
  response: Response
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null
}

export function isErrorEnvelope(value: unknown): value is ErrorEnvelope {
  if (!isRecord(value) || !isRecord(value.error)) {
    return false
  }

  return (
    typeof value.error.code === "string" &&
    typeof value.error.message === "string"
  )
}

function fallbackErrorMessage(status: number): string {
  switch (status) {
    case 400:
      return "The request could not be understood."
    case 401:
      return "Sign in to continue."
    case 403:
      return "You do not have permission to do that."
    case 404:
      return "The requested resource was not found."
    case 409:
      return "The resource changed since it was loaded. Refresh and try again."
    case 422:
      return "Some of the submitted values are invalid."
    case 429:
      return "Too many requests. Wait a moment and try again."
    case 503:
      return "The service is temporarily unavailable."
    default:
      return `The request failed with status ${status}.`
  }
}

export function toApiError(error: unknown, response: Response): ApiError {
  const headerRequestId = response.headers.get("X-Request-ID")

  if (isErrorEnvelope(error)) {
    return new ApiError({
      status: response.status,
      code: error.error.code,
      message: error.error.message,
      details: error.error.details,
      requestId: error.error.request_id ?? headerRequestId,
    })
  }

  return new ApiError({
    status: response.status,
    code: response.status === 404 ? "not_found" : "request_failed",
    message: fallbackErrorMessage(response.status),
    requestId: headerRequestId,
  })
}

/** Returns the success payload or throws a normalized ApiError. */
export function unwrap<T>({ data, error, response }: ApiResult<T>): T {
  if (!response.ok || error !== undefined || data === undefined) {
    throw toApiError(error, response)
  }

  return data
}

export function getErrorMessage(error: unknown): string {
  if (error instanceof Error && error.message) {
    return error.message
  }

  return "An unexpected error occurred. Please try again."
}
