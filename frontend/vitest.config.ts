import { defineConfig, mergeConfig } from "vitest/config"

import viteConfig from "./vite.config.ts"

export default defineConfig((env) =>
  mergeConfig(
    viteConfig(env),
    defineConfig({
      test: {
        environment: "jsdom",
        // openapi-fetch builds Request objects, which need an absolute URL in Node.
        env: { VITE_API_ORIGIN: "http://localhost:3000" },
        setupFiles: ["./src/test/setup.ts"],
        include: ["src/**/*.test.{ts,tsx}"],
        restoreMocks: true,
        coverage: {
          provider: "v8",
          reporter: ["text-summary", "lcov"],
          include: ["src/**/*.{ts,tsx}"],
          exclude: [
            "src/**/*.test.{ts,tsx}",
            "src/test/**",
            "src/api/schema.d.ts",
          ],
        },
      },
    })
  )
)
