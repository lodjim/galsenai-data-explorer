import { vi } from "vitest"

type Handler = (request: Request) => Response | Promise<Response>

/**
 * openapi-fetch captures globalThis.fetch when the API client module loads,
 * so the setup file installs this stable wrapper first and tests swap the
 * handler per test.
 */
export const fetchMock = vi.fn<Handler>(() => {
  throw new Error("Unexpected fetch: set a handler with mockApi()")
})

export function installFetchMock(): void {
  globalThis.fetch = ((input: RequestInfo | URL, init?: RequestInit) =>
    Promise.resolve(
      fetchMock(input instanceof Request ? input : new Request(input, init))
    )) as typeof fetch
}

export function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json", "X-Request-ID": "req-test" },
  })
}

/** Routes requests by pathname to handlers; unknown paths return 404. */
export function mockApi(
  routes: Record<string, (url: URL, request: Request) => Response>
): void {
  fetchMock.mockImplementation((request) => {
    const url = new URL(request.url)
    const handler = routes[url.pathname]
    if (!handler) {
      return jsonResponse(
        {
          error: { code: "not_found", message: `No mock for ${url.pathname}` },
        },
        404
      )
    }
    return handler(url, request)
  })
}

/** Search params of every request made to pathname, in order. */
export function requestsTo(pathname: string): URLSearchParams[] {
  return fetchMock.mock.calls
    .map(([request]) => new URL(request.url))
    .filter((url) => url.pathname === pathname)
    .map((url) => url.searchParams)
}
