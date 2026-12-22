import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    environment: "jsdom",
    globals: true,
    include: ["internal/**/*.{test,spec}.{ts,tsx}"],
    maxWorkers: 2,
    setupFiles: ["./internal/setupTests.ts"],
  },
});
