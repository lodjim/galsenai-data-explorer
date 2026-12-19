import { describe, expect, it } from "vitest"

import { ApiError, getErrorMessage, isErrorEnvelope, unwrap } from "./client"

function response(status: number, headers: Record<string, string> = {}) {
  return new Response(null, { status, headers })
}

describe("isErrorEnvelope", () => {
  it("accepts the API error envelope", () => {
    expect(
      isErrorEnvelope({ error: { code: "not_found", message: "Missing" } })
    ).toBe(true)
  })

  it.each([null, "error", {}, { error: { code: 1, message: "x" } }])(
    "rejects %j",
    (value) => {
      expect(isErrorEnvelope(value)).toBe(false)
    }
  )
})

describe("unwrap", () => {
  it("returns data for successful responses", () => {
    expect(unwrap({ data: { ok: true }, response: response(200) })).toEqual({
      ok: true,
    })
  })

  it("maps an error envelope to ApiError", () => {
    const run = () =>
      unwrap({
        error: {
          error: {
            code: "sync_running",
            message: "A sync is already running.",
            request_id: "req-body",
          },
        },
        response: response(409, { "X-Request-ID": "req-header" }),
      })

    expect(run).toThrow(ApiError)
    try {
      run()
    } catch (error) {
      const apiError = error as ApiError
      expect(apiError.status).toBe(409)
      expect(apiError.code).toBe("sync_running")
      expect(apiError.message).toBe("A sync is already running.")
      expect(apiError.requestId).toBe("req-body")
    }
  })

  it("falls back to a status message and header request ID", () => {
    try {
      unwrap({
        error: "<html>Bad gateway</html>",
        response: response(404, { "X-Request-ID": "req-header" }),
      })
      expect.unreachable()
    } catch (error) {
      const apiError = error as ApiError
      expect(apiError.code).toBe("not_found")
      expect(apiError.message).toBe("The requested resource was not found.")
      expect(apiError.requestId).toBe("req-header")
    }
  })
})

describe("getErrorMessage", () => {
  it("uses the error message when present", () => {
    expect(getErrorMessage(new Error("Boom"))).toBe("Boom")
  })

  it("falls back for unknown values", () => {
    expect(getErrorMessage(undefined)).toMatch(/unexpected error/)
  })
})
