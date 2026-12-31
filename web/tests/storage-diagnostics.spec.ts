import { expect, test } from "@playwright/test";
import type { Page } from "@playwright/test";

import type { components } from "../app/generated/api";
import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { administrator, apiUrl, webUrl } from "./support/environment";
import { PHONE, smallTargets } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { signIn, submitSignInForm } from "./support/signIn";
import { createUserWithPermission } from "./support/workspaces";

type Diagnostics = components["schemas"]["v1GetDiagnosticsResponse"];

const DIAGNOSTICS_URL = `${apiUrl}/api/v1/storage/diagnostics`;
const CORS_HEADERS = {
  "Access-Control-Allow-Origin": webUrl,
  "Access-Control-Allow-Credentials": "true",
};

/** What the API says of a storage that works. The real numbers include the files of other specs. */
const READY: Diagnostics = {
  status: "ready",
  checkedAt: "2026-12-28T11:05:00Z",
  usage: {
    abandoned: { files: 1, bytes: 512 },
    failed: { files: 0, bytes: 0 },
    expiredExports: 1,
    complete: { files: 1234, bytes: 1_610_612_736 },
    pending: { files: 1, bytes: 2_097_152 },
    reclaimable: { files: 2, bytes: 512 },
  },
  limits: {
    allowedTypes: ["text/plain"],
    maxFileBytes: 104_857_600,
    workspaceQuotaBytes: 10_737_418_240,
  },
  projects: [],
  workspaces: [
    { id: "0198a5a0-0000-7000-8000-000000000001", name: "Cassini", usedBytes: 10_700_000_000 },
    { id: "0198a5a0-0000-7000-8000-000000000002", name: "Atlas", usedBytes: 8_053_063_680 },
    { id: "0198a5a0-0000-7000-8000-000000000003", name: "Borealis", usedBytes: 1_048_576 },
  ],
};

const LANGUAGES = [
  {
    locale: "en-US",
    projects: "Project usage",
    types: "Allowed media types",
    save: "Save limits",
    saved: "Limits saved for new uploads.",
    cleanup: "Run cleanup",
    queued: "Cleanup queued. Check again to see the latest totals.",
    password: "Password",
    signIn: "Sign in",
    navigation: "Administration",
    storage: "Storage",
    staff: "Staff dashboard",
    status: "Status",
    usage: "Usage",
    limits: "Limits",
    workspaces: "Workspace usage",
    checked: "Checked 28 Dec 2026, 18:05",
    checkAgain: "Check again",
    checking: "Checking the storage",
    amounts: [
      /^Complete\s*1\.5 GB\s*1,234 files/,
      /^Pending\s*2 MB\s*1 file(?!s)/,
      /^Reclaimable\s*512 bytes\s*2 files/,
    ],
    overlap: "also count as complete",
    limitAmounts: [/^Largest file\s*100 MB$/, /^Quota of each workspace\s*10 GB$/],
    rows: [
      /^Cassini\s*10 GB\s*99% of the quota$/,
      /^Atlas\s*7\.5 GB\s*75% of the quota$/,
      /^Borealis\s*1 MB\s*less than 1% of the quota$/,
    ],
    noWorkspaces: "No workspace holds files yet.",
    ready: "Ready",
    problems: {
      unreachable: ["Unreachable", "The storage does not answer.", "STORAGE_ENDPOINT"],
      misconfigured: ["Refuses the server", "has no such bucket", "STORAGE_BUCKET"],
      not_configured: ["Not set up", "nobody can add files", "docs/installation.md"],
    },
  },
  {
    locale: "id-ID",
    projects: "Pemakaian per proyek",
    types: "Jenis media yang diizinkan",
    save: "Simpan batas",
    saved: "Batas disimpan untuk unggahan baru.",
    cleanup: "Jalankan pembersihan",
    queued: "Pembersihan masuk antrean. Periksa lagi untuk melihat jumlah terbaru.",
    password: "Kata sandi",
    signIn: "Masuk",
    navigation: "Administrasi",
    storage: "Penyimpanan",
    staff: "Dasbor Staf",
    status: "Status",
    usage: "Pemakaian",
    limits: "Batas",
    workspaces: "Pemakaian per ruang kerja",
    checked: "Diperiksa 28 Des 2026, 18.05",
    checkAgain: "Periksa lagi",
    checking: "Memeriksa penyimpanan",
    amounts: [
      /^Selesai\s*1,5 GB\s*1\.234 berkas/,
      /^Tertunda\s*2 MB\s*1 berkas/,
      /^Dapat dibersihkan\s*512 byte\s*2 berkas/,
    ],
    overlap: "juga terhitung sebagai selesai",
    limitAmounts: [/^Berkas terbesar\s*100 MB$/, /^Kuota setiap ruang kerja\s*10 GB$/],
    rows: [
      /^Cassini\s*10 GB\s*99% dari kuota$/,
      /^Atlas\s*7,5 GB\s*75% dari kuota$/,
      /^Borealis\s*1 MB\s*kurang dari 1% dari kuota$/,
    ],
    noWorkspaces: "Belum ada ruang kerja yang menyimpan berkas.",
    ready: "Siap",
    problems: {
      unreachable: ["Tidak terjangkau", "Penyimpanan tidak menjawab.", "STORAGE_ENDPOINT"],
      misconfigured: ["Menolak server", "tidak memiliki bucket", "STORAGE_BUCKET"],
      not_configured: [
        "Belum disiapkan",
        "tidak ada yang dapat menambahkan berkas",
        "docs/installation.md",
      ],
    },
  },
] as const;

const [ENGLISH] = LANGUAGES;

async function answerWith(page: Page, diagnostics: Diagnostics): Promise<void> {
  await page.route(DIAGNOSTICS_URL, (route) =>
    route.fulfill({ headers: CORS_HEADERS, json: diagnostics }),
  );
}

function part(page: Page, title: string) {
  return page.getByRole("region", { name: title, exact: true });
}

/** The amounts in a part of the page, each with its name and explanation. */
function amounts(page: Page, title: string) {
  return part(page, title).locator("dl > div");
}

test.use({ timezoneId: "Asia/Jakarta" });

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("shows an Administrator that the real storage works", async ({ page }) => {
      await page.goto("/login");
      await submitSignInForm(page, administrator, text);
      await page
        .getByRole("navigation", { name: text.navigation })
        .getByRole("link", { name: text.storage })
        .click();

      await expect(page).toHaveURL("/admin/storage");
      await expect(page).toHaveTitle(`${text.storage} - Web application`);
      await expect(page.getByRole("heading", { name: text.storage, exact: true })).toBeVisible();
      await expect(part(page, text.status)).toContainText(text.ready);
      await expect(amounts(page, text.usage)).toHaveCount(3);
      await expect(amounts(page, text.limits)).toHaveText([...text.limitAmounts]);
      await expect(part(page, text.workspaces)).toBeVisible();
      await expect(part(page, text.projects)).toBeVisible();
      const types = page.getByRole("textbox", { name: text.types });
      await expect(types).toHaveValue(/text\/plain/);
      // Other specs upload concurrently, so preserve the shared installation defaults.
      await page.getByRole("button", { name: text.save }).click();
      await expect(
        page.getByRole("status").filter({ hasText: text.saved }).locator("svg"),
      ).toBeVisible();
      await page.getByRole("button", { name: text.cleanup }).click();
      await expect(
        page.getByRole("status").filter({ hasText: text.queued }).locator("svg"),
      ).toBeVisible();
      await page.setViewportSize({ width: 1280, height: 2100 });
      await page.screenshot({
        path: test.info().outputPath("storage-" + text.locale + ".png"),
        fullPage: true,
      });
    });

    test("puts the usage and the limits into words", async ({ page }) => {
      await answerWith(page, READY);
      await page.goto("/login?redirect=/admin/storage");
      await submitSignInForm(page, administrator, text);

      await expect(part(page, text.status)).toContainText(text.checked);
      await expect(amounts(page, text.usage)).toHaveText([...text.amounts]);
      await expect(part(page, text.usage)).toContainText(text.overlap);
      await expect(part(page, text.workspaces).getByRole("listitem")).toHaveText([...text.rows]);
    });

    test("explains each problem and what to do about it", async ({ page }) => {
      await answerWith(page, { ...READY, status: "unreachable" });
      await page.goto("/login?redirect=/admin/storage");
      await submitSignInForm(page, administrator, text);
      const status = part(page, text.status);
      for (const words of text.problems.unreachable) await expect(status).toContainText(words);
      await expect(amounts(page, text.usage)).toHaveText([...text.amounts]);

      await answerWith(page, { ...READY, status: "misconfigured" });
      await page.getByRole("button", { name: text.checkAgain }).click();
      for (const words of text.problems.misconfigured) await expect(status).toContainText(words);

      await answerWith(page, {
        ...READY,
        status: "not_configured",
        limits: undefined,
        workspaces: [],
      });
      await page.getByRole("button", { name: text.checkAgain }).click();
      for (const words of text.problems.not_configured) await expect(status).toContainText(words);
      await expect(part(page, text.limits)).toBeHidden();
      await expect(part(page, text.workspaces)).toContainText(text.noWorkspaces);
    });

    test("keeps the numbers while it checks again", async ({ page }) => {
      await answerWith(page, READY);
      await page.goto("/login?redirect=/admin/storage");
      await submitSignInForm(page, administrator, text);
      const complete = amounts(page, text.usage).first();
      await expect(complete).toHaveText(text.amounts[0]);

      const released = Promise.withResolvers<void>();
      await page.route(DIAGNOSTICS_URL, async (route) => {
        await released.promise;
        const usage = { ...READY.usage, complete: { files: 7, bytes: 7_340_032 } };
        await route.fulfill({ headers: CORS_HEADERS, json: { ...READY, usage } });
      });
      const checkAgain = page.getByRole("button", { name: text.checkAgain });
      await checkAgain.click();
      await expect(page.getByRole("status").filter({ hasText: text.checking })).toBeVisible();
      await expect(checkAgain).toHaveAttribute("aria-disabled", "true");
      await expect(complete).toHaveText(text.amounts[0]);

      released.resolve();
      await expect(complete).toContainText("7 MB");
      await expect(part(page, text.status)).toContainText(text.checked);
      await expect(checkAgain).toBeFocused();
    });

    test("keeps Staff out of the page and the operation", async ({ page, request }) => {
      await page.goto("/login?redirect=/admin/storage");
      await submitSignInForm(page, await createUser(request, ["user"]), text);

      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
      await expect(page.getByRole("link", { name: text.storage })).toBeHidden();
      const refusal = await page.evaluate(async () => {
        const { error, response } = await window
          .useNuxtApp()
          .$api.GET("/api/v1/storage/diagnostics");
        return [response.status, error?.errorCode];
      });
      expect(refusal).toEqual([403, "AUTH_FORBIDDEN"]);
    });
  });
}

test("keeps the numbers when a check gets no answer, until the permission is gone", async ({
  page,
}) => {
  await answerWith(page, READY);
  await signIn(page, administrator);
  await page.getByRole("link", { name: "Storage" }).click();
  const usage = amounts(page, "Usage");
  await expect(usage).toHaveText([...ENGLISH.amounts]);

  await page.route(DIAGNOSTICS_URL, (route) => route.abort());
  await page.getByRole("button", { name: "Check again" }).click();
  await expect(page.getByRole("main").getByRole("alert")).toHaveText(
    "The server could not be reached. Check your connection and try again.",
  );
  await expect(page.getByRole("main").getByRole("alert").locator("svg")).toBeVisible();
  await expect(usage).toHaveText([...ENGLISH.amounts]);
  await expect(part(page, "Status")).toContainText("Checked 28 Dec 2026, 18:05");

  await page.route(DIAGNOSTICS_URL, (route) =>
    route.fulfill({
      status: 403,
      headers: CORS_HEADERS,
      json: { statusCode: 403, errorCode: "AUTH_FORBIDDEN", message: "Forbidden" },
    }),
  );
  await page.getByRole("button", { name: "Check again" }).click();
  await expect(page.getByRole("main").getByRole("alert")).toHaveText(
    "You do not have permission for this. Ask an administrator for access.",
  );
  await expect(usage).toHaveCount(0);
});

test("shows an Administrator without the permission neither entry nor numbers", async ({
  page,
  request,
}) => {
  await page.goto("/login?redirect=/admin/storage");
  await submitSignInForm(page, await createUserWithPermission(request, "settings:read"));

  await expect(page.getByRole("main").getByRole("alert")).toHaveText(
    "You do not have permission for this. Ask an administrator for access.",
  );
  await expect(
    page.getByRole("navigation", { name: "Administration" }).getByRole("link"),
  ).toHaveText([
    "Overview",
    "General Settings",
    "Authentication",
    "Public Sharing",
    "Background Jobs",
    "System Health",
  ]);
  await expect(page.getByRole("region")).toHaveCount(0);
});

test("writes the time in the settings of the user", async ({ page, request }) => {
  const account = await createUserWithPermission(request, "storage:read");
  await savePreferences(request, account, {
    dateFormat: "iso",
    timeFormat: "12h",
    timeZone: "Asia/Tokyo",
  });
  await answerWith(page, READY);
  await page.goto("/login?redirect=/admin/storage");
  await submitSignInForm(page, account);

  await expect(part(page, "Status")).toContainText(/Checked 2026-12-28, 8:05\spm/i);
});

for (const theme of ["light", "dark"] as const) {
  test(`fits a phone and stays readable in the ${theme} theme`, async ({ page, request }) => {
    const account = await createUserWithPermission(request, "storage:read");
    await savePreferences(request, account, { theme });
    await page.setViewportSize(PHONE);
    await answerWith(page, READY);
    await page.goto("/login?redirect=/admin/storage");
    await submitSignInForm(page, account);
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);

    for (const status of ["ready", "unreachable", "misconfigured", "not_configured"] as const) {
      await answerWith(page, { ...READY, status });
      const checked = page.waitForResponse(DIAGNOSTICS_URL);
      await page.getByRole("button", { name: "Check again" }).press("Enter");
      await checked;
      await expect(page.getByRole("button", { name: "Check again" })).toHaveAttribute(
        "aria-disabled",
        "false",
      );
      const label = status === "ready" ? ENGLISH.ready : ENGLISH.problems[status][0];
      await expect(part(page, "Status")).toContainText(label);
      expect(await findFaintParts(page, "main")).toEqual([]);
    }
    expect(await smallTargets(page, "main")).toEqual([]);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);
  });
}
