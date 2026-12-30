import { expect, test } from "@playwright/test";

import type { components } from "../app/generated/api";
import { administrator, apiUrl, webUrl } from "./support/environment";
import { submitSignInForm } from "./support/signIn";

// An upgraded installation knows how many times it claimed old deliveries.
const time = "2026-12-28T11:05:00Z";
const history: components["schemas"]["v1ListJobsResponse"] = {
  counts: { completed: 1, failed: 1 },
  hasMore: false,
  items: [
    {
      id: "0198a5a0-0000-7000-8000-000000000001",
      kind: "mail",
      state: "completed",
      createdAt: time,
      updatedAt: time,
      availableAt: time,
      canCancel: false,
      canRetry: false,
      previousAttempts: 2,
      attempts: [{ startedAt: time, durationMs: 15, result: "completed", manual: false }],
      outcome: "completed",
    },
    {
      id: "0198a5a0-0000-7000-8000-000000000002",
      kind: "storage.sweep",
      state: "failed",
      createdAt: time,
      updatedAt: time,
      availableAt: time,
      canCancel: false,
      canRetry: false,
      previousAttempts: 0,
      attempts: [{ startedAt: time, durationMs: 25, result: "maintenance_failed", manual: false }],
      outcome: "maintenance_failed",
    },
  ],
};

for (const text of [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    attempts: "Attempts (3)",
    missing: "Details unavailable for earlier attempts (2)",
    failure: "Maintenance failed",
    sweep: "Remove orphaned files",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    attempts: "Percobaan (3)",
    missing: "Rincian percobaan sebelumnya tidak tersedia (2)",
    failure: "Pemeliharaan gagal",
    sweep: "Hapus berkas tanpa pemilik",
  },
]) {
  test.describe(text.locale, () => {
    test.use({ locale: text.locale });
    test("counts earlier claims and explains maintenance failures", async ({ page }) => {
      await page.route(apiUrl + "/api/v1/jobs?*", (route) =>
        route.fulfill({
          headers: {
            "Access-Control-Allow-Origin": webUrl,
            "Access-Control-Allow-Credentials": "true",
          },
          json: history,
        }),
      );
      await page.goto("/login?redirect=/admin/jobs");
      await submitSignInForm(page, administrator, text);
      const delivery = page.getByRole("article").filter({ hasText: "mail" });
      await expect(delivery.locator("summary")).toHaveText(text.attempts);
      await delivery.locator("summary").click();
      await expect(delivery.getByText(text.missing)).toBeVisible();
      await expect(delivery.getByRole("listitem").getByText("3", { exact: true })).toBeVisible();
      const maintenance = page.getByRole("article").filter({ hasText: "storage.sweep" });
      await expect(maintenance).toContainText(text.failure);
      await expect(maintenance).toContainText(text.sweep);
      await expect(maintenance.getByRole("button")).toHaveCount(0);
    });
  });
}
