import { defineConfig } from "@playwright/test";

import { webUrl } from "./tests/support/environment";

// Each invocation owns one disposable production installation.
export default defineConfig({
  testDir: "tests/release",
  testMatch: "**/*.release.ts",
  forbidOnly: true,
  workers: 1,
  reporter: "list",
  timeout: 120_000,
  use: { baseURL: webUrl },
});
