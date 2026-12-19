import { describe, expect, it } from "vitest"

import { parseEnv } from "./env"

function rawEnv(overrides: Partial<ImportMetaEnv> = {}): ImportMetaEnv {
  return {
    BASE_URL: "/",
    MODE: "test",
    DEV: false,
    PROD: false,
    SSR: false,
    ...overrides,
  }
}

describe("parseEnv", () => {
  it("applies defaults for an empty environment", () => {
    expect(parseEnv(rawEnv())).toEqual({
      appName: "GalsenAI Data Explorer",
      appEnv: "development",
      apiOrigin: "",
    })
  })

  it("defaults to production for production builds", () => {
    expect(parseEnv(rawEnv({ PROD: true })).appEnv).toBe("production")
  })

  it("normalizes a trailing slash on the API origin", () => {
    expect(
      parseEnv(rawEnv({ VITE_API_ORIGIN: "http://localhost:8080/" })).apiOrigin
    ).toBe("http://localhost:8080")
  })

  it.each([
    ["not a url", /Invalid VITE_API_ORIGIN/],
    ["ftp://example.com", /must use http or https/],
    ["https://example.com/api", /origin only/],
  ])("rejects VITE_API_ORIGIN=%s", (origin, message) => {
    expect(() => parseEnv(rawEnv({ VITE_API_ORIGIN: origin }))).toThrow(message)
  })

  it("rejects an unknown VITE_APP_ENV", () => {
    expect(() => parseEnv(rawEnv({ VITE_APP_ENV: "qa" }))).toThrow(
      /Invalid VITE_APP_ENV/
    )
  })
})
