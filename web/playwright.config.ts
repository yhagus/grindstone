import { defineConfig, devices } from "@playwright/test";

import { webUrl } from "./tests/support/environment";

const PUBLIC_SHARING_SPECS = "**/public-sharing/*.spec.ts";

// Starts nothing: the web application, the API and its services must already be running.
export default defineConfig({
  testDir: "tests",
  forbidOnly: Boolean(process.env.CI),
  // Also the tests of one file, so each of them needs accounts and workspaces of its own.
  fullyParallel: true,
  // More of them take as long, and tests time out under the load.
  workers: 4,
  reporter: "list",
  // Recording slows every test down, so ask for the traces of failed tests with E2E_TRACE=on.
  use: { baseURL: webUrl, trace: process.env.E2E_TRACE === "on" ? "retain-on-failure" : "off" },
  projects: [
    {
      name: "chromium",
      testIgnore: PUBLIC_SHARING_SPECS,
      use: { ...devices["Desktop Chrome"] },
    },
    // Each of these files turns the one switch of the installation on and off, so a single worker runs them in turn.
    {
      name: "public-sharing",
      testMatch: PUBLIC_SHARING_SPECS,
      workers: 1,
      use: { ...devices["Desktop Chrome"] },
    },
  ],
});
