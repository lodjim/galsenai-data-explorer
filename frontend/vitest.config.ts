import { defineConfig, mergeConfig } from "vitest/config"

import viteConfig from "./vite.config.ts"

export default defineConfig((env) =>
  mergeConfig(
    viteConfig(env),
    defineConfig({
      test: {
        environment: "jsdom",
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
