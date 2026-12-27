import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { openUserMenu } from "./support/dashboards";
import { ENGLISH, PHONE } from "./support/navigation";
import {
  chooseLanguage,
  closePreferences,
  openPreferences,
  option,
  PREFERENCES_URL,
  readHiddenWidth,
  readPreferences,
  savePreferences,
} from "./support/preferences";
import { leaveTab, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";

const LANGUAGES = [
  {
    ...ENGLISH,
    language: "en",
    otherLanguage: { name: "Bahasa Indonesia", heading: "Dasbor Staf" },
    theme: "Theme",
    dark: "Dark",
    accent: "Accent color",
    teal: "Teal",
    density: "Density",
    compact: "Compact",
    fontSize: "Font size",
    large: "Large",
    motion: "Motion",
    reduced: "Reduced",
    sidebarColor: "Sidebar color",
    accentSidebar: "Accent color",
    timeZone: "Time zone",
    device: "Same as this device (Asia/Tokyo)",
    dateFormat: "Date format",
    timeFormat: "Time format",
    evening: "6:05 pm",
    firstWeekday: "First day of the week",
    sunday: "Sunday",
    shortcuts: "Single-key shortcuts",
    shortcutsHint:
      "Commands that run when you press one key, without Ctrl or Cmd. Turn them off if you press keys by accident.",
    off: "Off",
    unsaved: "Your latest choices are not saved yet. They still apply here.",
    tryAgain: "Try again",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    staff: "Dasbor Staf",
    language: "id",
    otherLanguage: { name: "English", heading: "Staff dashboard" },
    theme: "Tema",
    dark: "Gelap",
    accent: "Warna aksen",
    teal: "Toska",
    density: "Kerapatan",
    compact: "Rapat",
    fontSize: "Ukuran huruf",
    large: "Besar",
    motion: "Gerakan",
    reduced: "Dikurangi",
    sidebarColor: "Warna bilah sisi",
    accentSidebar: "Warna aksen",
    timeZone: "Zona waktu",
    device: "Sama dengan perangkat ini (Asia/Tokyo)",
    dateFormat: "Format tanggal",
    timeFormat: "Format waktu",
    evening: "6.05 PM",
    firstWeekday: "Hari pertama dalam minggu",
    sunday: "Minggu",
    shortcuts: "Pintasan satu tombol",
    shortcutsHint:
      "Perintah yang berjalan saat Anda menekan satu tombol, tanpa Ctrl atau Cmd. Matikan jika Anda sering menekan tombol tanpa sengaja.",
    off: "Nonaktif",
    unsaved: "Pilihan terbaru Anda belum tersimpan. Pilihan itu tetap berlaku di sini.",
    tryAgain: "Coba lagi",
  },
] as const;

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale, timezoneId: "Asia/Tokyo", viewport: PHONE });

    test("starts with the defaults and restores every choice on another device", async ({
      page,
      browser,
      request,
    }) => {
      const account = await createUser(request, ["user"]);
      await page.goto("/login");
      await submitSignInForm(page, account, text);
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();

      const dialog = await openPreferences(page);
      await expect(dialog.getByRole("radio", { checked: true })).toHaveCount(9);
      await expect(dialog.getByLabel(text.timeZone).locator("option:checked")).toHaveText(
        text.device,
      );
      await expect(
        dialog.getByRole("radiogroup", { name: text.shortcuts }),
      ).toHaveAccessibleDescription(text.shortcutsHint);
      expect(await readHiddenWidth(dialog)).toBe(0);

      await option(dialog, text.theme, text.dark).click();
      await option(dialog, text.accent, text.teal).click();
      await option(dialog, text.density, text.compact).click();
      await option(dialog, text.fontSize, text.large).click();
      await option(dialog, text.motion, text.reduced).click();
      await option(dialog, text.sidebarColor, text.accentSidebar).click();
      await dialog.getByLabel(text.timeZone).selectOption("America/New York");
      await dialog.getByLabel(text.dateFormat).selectOption("2026-12-31");
      await option(dialog, text.timeFormat, text.evening).click();
      await option(dialog, text.firstWeekday, text.sunday).click();
      await option(dialog, text.shortcuts, text.off).click();
      await closePreferences(page);
      await openUserMenu(page);
      await chooseLanguage(page, text.otherLanguage.name);
      await expect(page.getByRole("heading", { name: text.otherLanguage.heading })).toBeVisible();

      const expected = {
        theme: "dark",
        accent: "teal",
        density: "compact",
        fontSize: "large",
        motion: "reduced",
        sidebarAppearance: "accent",
        language: text.language === "en" ? "id" : "en",
        timeZone: "America/New_York",
        dateFormat: "iso",
        timeFormat: "12h",
        firstWeekday: "sunday",
        singleKeyShortcuts: false,
      };
      await expect.poll(() => readPreferences(request, account)).toEqual(expected);

      const other = await browser.newContext({ locale: text.locale });
      const device = await other.newPage();
      await device.goto("/login");
      await submitSignInForm(device, account, text);
      // The language of the account wins over the one of the browser.
      await expect(device.getByRole("heading", { name: text.otherLanguage.heading })).toBeVisible();
      const html = device.locator("html");
      await expect(html).toHaveAttribute("data-theme", "dark");
      await expect(html).toHaveAttribute("data-accent", "teal");
      await expect(html).toHaveAttribute("data-density", "compact");
      await expect(html).toHaveCSS("font-size", "18px");
      await expect(html).toHaveAttribute("data-motion", "reduced");
      await expect(html).toHaveAttribute("data-sidebar-appearance", "accent");
      await other.close();
    });

    test("keeps a choice that was not saved and saves it with the next attempt", async ({
      page,
      request,
    }) => {
      const account = await createUser(request, ["user"]);
      await page.goto("/login");
      await submitSignInForm(page, account, text);
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await page.route(PREFERENCES_URL, (route) =>
        route.request().method() === "PATCH" ? route.abort() : route.fallback(),
      );

      const dialog = await openPreferences(page);
      await option(dialog, text.theme, text.dark).click();
      await expect(dialog.getByRole("alert")).toContainText(text.unsaved);
      await expect(option(dialog, text.theme, text.dark)).toBeChecked();
      await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
      await closePreferences(page);
      const notice = page.getByRole("alert");
      await expect(notice).toContainText(text.unsaved);
      expect((await readPreferences(request, account)).theme).toBe("system");
      await notice.getByRole("button", { name: text.tryAgain }).click();
      await expect(notice).toBeVisible();

      await page.unroute(PREFERENCES_URL);
      await openPreferences(page);
      await option(dialog, text.density, text.compact).click();
      await expect(dialog.getByRole("alert")).toHaveCount(0);
      expect(await readPreferences(request, account)).toMatchObject({
        theme: "dark",
        density: "compact",
      });
    });
  });
}

test("retries a failed save with one press and after a reload", async ({ page, request }) => {
  // As when the browser ends the page without a word, so nothing is saved on the way out.
  await page.addInitScript(() => {
    for (const name of ["pagehide", "visibilitychange"]) {
      window.addEventListener(name, (event) => event.stopImmediatePropagation(), true);
    }
  });
  const account = await createUser(request, ["user"]);
  await page.goto("/login");
  await submitSignInForm(page, account);
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  const block = () =>
    page.route(PREFERENCES_URL, (route) =>
      route.request().method() === "PATCH" ? route.abort() : route.fallback(),
    );

  await block();
  await chooseLanguage(page, "Bahasa Indonesia");
  const notice = page.getByRole("alert");
  await expect(notice).toContainText("Pilihan terbaru Anda belum tersimpan.");
  await page.unroute(PREFERENCES_URL);
  await notice.getByRole("button", { name: "Coba lagi" }).click();
  await expect(notice).toHaveCount(0);
  expect((await readPreferences(request, account)).language).toBe("id");

  await block();
  await chooseLanguage(page, "English");
  await expect(notice).toContainText("Your latest choices are not saved yet.");
  await page.reload();
  await expect(notice).toContainText("Your latest choices are not saved yet.");
  expect((await readPreferences(request, account)).language).toBe("id");
  await page.unroute(PREFERENCES_URL);
  await page.reload();
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  await expect.poll(async () => (await readPreferences(request, account)).language).toBe("en");
});

test("saves the last choice although the user leaves at once", async ({ page, request }) => {
  const account = await createUser(request, ["user"]);
  await page.goto("/login");
  await submitSignInForm(page, account);
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();

  await chooseLanguage(page, "Bahasa Indonesia");
  await page.goto("about:blank");

  await expect.poll(async () => (await readPreferences(request, account)).language).toBe("id");
});

test("saves a choice without undoing one from another device", async ({ page, request }) => {
  const account = await createUser(request, ["user"]);
  await page.goto("/login");
  await submitSignInForm(page, account);
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  // Another device changes something that this page does not know yet.
  await savePreferences(request, account, { accent: "rose" });

  const dialog = await openPreferences(page);
  await option(dialog, "Theme", "Dark").click();

  await expect
    .poll(() => readPreferences(request, account))
    .toMatchObject({ theme: "dark", accent: "rose" });

  await closePreferences(page);
  await leaveTab(page);
  await returnToTab(page);
  await expect(page.locator("html")).toHaveAttribute("data-accent", "rose");
});

test("follows a change in another tab and never undoes it", async ({ page, context, request }) => {
  const account = await createUser(request, ["user"]);
  await page.goto("/login");
  await submitSignInForm(page, account);
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  const other = await context.newPage();
  await other.goto("/");
  await expect(other.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();

  const dialog = await openPreferences(page);
  await option(dialog, "Theme", "Dark").click();
  await expect(other.locator("html")).toHaveAttribute("data-theme", "dark");
  await closePreferences(page);
  await chooseLanguage(page, "Bahasa Indonesia");
  await expect(other.getByRole("heading", { name: "Dasbor Staf" })).toBeVisible();

  const otherDialog = await openPreferences(other);
  await option(otherDialog, "Kerapatan", "Rapat").click();
  await expect(page.locator("html")).toHaveAttribute("data-density", "compact");
  await expect
    .poll(() => readPreferences(request, account))
    .toMatchObject({ theme: "dark", language: "id", density: "compact" });
});

test("tabs of a visitor follow each other too", async ({ page, context }) => {
  await page.goto("/login");
  const other = await context.newPage();
  await other.goto("/login");
  await chooseLanguage(page, "Bahasa Indonesia");
  await expect(other.getByRole("heading", { name: "Masuk" })).toBeVisible();

  await other.getByRole("button", { name: "Preferensi" }).click();
  await other.getByRole("radio", { name: "Gelap" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await expect(page.getByRole("heading", { name: "Masuk" })).toBeVisible();
});

test("shows and saves nothing of the previous user of the device", async ({ page, request }) => {
  const first = await createUser(request, ["user"]);
  const second = await createUser(request, ["user"]);
  await page.goto("/login");
  await submitSignInForm(page, first);
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  // The last choice of the first user never reaches the API.
  await page.route(PREFERENCES_URL, (route) =>
    route.request().method() === "PATCH" ? route.abort() : route.fallback(),
  );
  const dialog = await openPreferences(page);
  await option(dialog, "Theme", "Dark").click();
  await option(dialog, "Accent color", "Rose").click();
  await expect(dialog.getByRole("alert")).toBeVisible();
  await closePreferences(page);
  await openUserMenu(page);
  await page.getByRole("banner").getByRole("button", { name: "Sign out" }).click();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "system");
  expect(await page.evaluate(() => Object.keys(localStorage).join())).not.toContain("account:");

  await page.unroute(PREFERENCES_URL);
  await submitSignInForm(page, second);
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "system");
  await expect(page.locator("html")).toHaveAttribute("data-accent", "indigo");
  await expect(page.getByRole("alert")).toHaveCount(0);
  const { theme, accent } = await readPreferences(request, second);
  expect({ theme, accent }).toEqual({ theme: "system", accent: "indigo" });
});

test("paints the choices of the account first after a reload", async ({ page, request }) => {
  const account = await createUser(request, ["user"]);
  await savePreferences(request, account, { theme: "dark", accent: "green", language: "id" });
  await page.goto("/login");
  await submitSignInForm(page, account);
  await expect(page.getByRole("heading", { name: "Dasbor Staf" })).toBeVisible();
  await page.route("**/_nuxt/*.js", (route) => route.abort());

  await page.reload();

  const html = page.locator("html");
  await expect(page.getByRole("status")).toHaveText("Memuat");
  await expect(html).toHaveAttribute("lang", "id");
  await expect(html).toHaveAttribute("data-theme", "dark");
  await expect(html).toHaveAttribute("data-accent", "green");
});

test.describe("in a time zone of the user", () => {
  test.use({ timezoneId: "Asia/Tokyo" });

  test("writes dates and times as chosen", async ({ page, request }) => {
    const account = await createUser(request, ["user"]);
    // The clocks of the browser and the API differ, so the profile gets a fixed moment.
    await page.route("**/api/v1/auth/me", async (route) => {
      const response = await route.fetch();
      const profile = { ...(await response.json()), createdAt: "2026-12-31T23:05:00Z" };
      await route.fulfill({ response, json: profile });
    });
    await page.goto("/login");
    await submitSignInForm(page, account);
    const profile = page.getByRole("region", { name: /^(Your profile|Profil Anda)$/ });
    const memberSince = profile.getByRole("definition").last();
    await expect(memberSince).toHaveText("1 Jan 2027");

    const dialog = await openPreferences(page);
    const zone = dialog.getByLabel("Time zone");
    const format = dialog.getByLabel("Date format");
    await zone.selectOption("America/New York");
    await closePreferences(page);
    await expect(memberSince).toHaveText("31 Dec 2026");
    await openPreferences(page);
    await format.selectOption("31/12/2026");
    await closePreferences(page);
    await expect(memberSince).toHaveText("31/12/2026");
    await openPreferences(page);
    await format.selectOption("12/31/2026");
    await closePreferences(page);
    await expect(memberSince).toHaveText("12/31/2026");
    await openPreferences(page);
    await format.selectOption("2026-12-31");
    await closePreferences(page);
    await expect(memberSince).toHaveText("2026-12-31");
    await openPreferences(page);
    await format.selectOption("31 Dec 2026");
    await closePreferences(page);
    await chooseLanguage(page, "Bahasa Indonesia");
    await expect(memberSince).toHaveText("31 Des 2026");
  });
});

test("writes the time of a session in the chosen zone and clock", async ({ page, request }) => {
  const account = await createUser(request, ["admin"]);
  await savePreferences(request, account, { timeZone: "Asia/Jakarta" });
  await page.route("**/api/v1/sessions?*", async (route) => {
    const response = await route.fetch();
    const { items, ...rest } = await response.json();
    const [first] = items;
    const json = { ...rest, items: [{ ...first, lastUsedAt: "2026-12-31T11:05:00Z" }] };
    await route.fulfill({ response, json });
  });
  await page.goto("/admin/sessions");
  await submitSignInForm(page, account);
  const lastUsed = page.getByRole("main").getByRole("definition").last();
  await expect(lastUsed).toHaveText("31 Dec 2026, 18:05");

  const dialog = await openPreferences(page);
  await option(dialog, "Time format", "6:05 pm").click();
  await closePreferences(page);
  await expect(lastUsed).toHaveText("31 Dec 2026, 6:05 pm");
  await chooseLanguage(page, "Bahasa Indonesia");
  await expect(lastUsed).toHaveText("31 Des 2026, 6.05 PM");
});

for (const theme of ["light", "dark"] as const) {
  test(`keeps every accent readable in the ${theme} theme`, async ({ page, request }) => {
    const account = await createUser(request, ["user"]);
    await savePreferences(request, account, { theme, sidebarAppearance: "accent" });
    await page.goto("/login");
    await submitSignInForm(page, account);
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    // A primary button of the page, beside links, borders and the sidebar.
    await page.evaluate(() => window.useNuxtApp().$router.push("/forgot-password"));
    const submit = page.getByRole("button", { name: "Send reset link" });
    const accents = ["Indigo", "Violet", "Blue", "Teal", "Green", "Orange", "Rose"];

    for (const accent of accents) {
      await page.getByRole("button", { name: "Preferences" }).click();
      const dialog = page.getByRole("dialog", { name: "Preferences" });
      await option(dialog, "Accent color", accent).press("Space");
      await expect(page.locator("html")).toHaveAttribute("data-accent", accent.toLowerCase());
      expect(await findFaintParts(page, "[role=dialog]"), accent).toEqual([]);
      await page.keyboard.press("Escape");
      await expect(dialog).toBeHidden();
      await submit.focus();
      expect(await findFaintParts(page), accent).toEqual([]);
      await submit.hover();
      await expect(submit).toHaveCSS("transition-duration", "0.15s");
      await expect.poll(() => findFaintParts(page), accent).toEqual([]);
      await page.mouse.move(0, 0);

      await page.goto("/");
      await page.getByRole("link", { name: "Overview" }).focus();
      expect(await findFaintParts(page), accent).toEqual([]);
      await page.evaluate(() => window.useNuxtApp().$router.push("/forgot-password"));
      await expect(submit).toBeVisible();
    }
  });
}
