import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { openUserMenu } from "./support/dashboards";
import { readHiddenWidth } from "./support/preferences";
import { submitSignInForm } from "./support/signIn";

const LIGHT = "rgb(255, 255, 255)";
const DARK = "rgb(17, 17, 17)";

/** The color behind the page, as the browser paints it. */
function readBackground(page: Page): Promise<string> {
  return page.evaluate(() => {
    const canvas = document.createElement("canvas").getContext("2d");
    if (!canvas) throw new Error("The browser cannot draw.");
    canvas.fillStyle = getComputedStyle(document.body).backgroundColor;
    canvas.fillRect(0, 0, 1, 1);
    return `rgb(${canvas.getImageData(0, 0, 1, 1).data.slice(0, 3).join(", ")})`;
  });
}

function readStyle(element: Locator, property: string): Promise<string> {
  return element.evaluate(
    (target, name) => getComputedStyle(target).getPropertyValue(name),
    property,
  );
}

/** Opens the preferences, makes one choice and closes the dialog. */
async function choose(page: Page, group: string, option: string): Promise<void> {
  await page.getByRole("button", { name: "Preferences" }).click();
  const choices = page.getByRole("dialog", { name: "Preferences" });
  await choices
    .getByRole("radiogroup", { name: group })
    .getByRole("radio", { name: option })
    .click();
  await choices.getByRole("button", { name: "Close" }).click();
  await expect(choices).toBeHidden();
}

/** Submits the registration form with an address and a password that the API refuses. */
async function submitInvalidRegistration(page: Page): Promise<void> {
  await page.goto("/register");
  await page.getByLabel("Name").fill("Budi & Søren");
  await page.getByLabel("Email").fill("not-an-email");
  await page.getByLabel("Password").fill("short");
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page.getByLabel("Email")).toHaveAccessibleDescription(
    "Enter a valid email address, such as name@example.com.",
  );
}

test.describe("on a form with validation errors", () => {
  test.use({ colorScheme: "light" });

  test("applies every choice at once and keeps what was typed", async ({ page }) => {
    await submitInvalidRegistration(page);
    const email = page.locator("input[name=email]");
    const label = page.getByText("Password", { exact: true });
    const submit = page.locator("button[type=submit]");

    await test.step("theme", async () => {
      expect(await readBackground(page)).toBe(LIGHT);
      await expect(submit).toHaveCSS("background-color", "rgb(32, 32, 32)");
      await expect(email).toHaveCSS("border-color", "rgb(198, 42, 47)");
      await page.emulateMedia({ colorScheme: "dark" });
      expect(await readBackground(page)).toBe(LIGHT);
      await choose(page, "Theme", "System");
      expect(await readBackground(page)).toBe(DARK);
      await choose(page, "Theme", "Light");
      expect(await readBackground(page)).toBe(LIGHT);
      await page.emulateMedia({ colorScheme: "light" });
      await choose(page, "Theme", "Dark");
      expect(await readBackground(page)).toBe(DARK);
      await choose(page, "Theme", "System");
      expect(await readBackground(page)).toBe(LIGHT);
    });

    await test.step("density", async () => {
      await expect(email).toHaveCSS("height", "28px");
      await choose(page, "Density", "Compact");
      await expect(email).toHaveCSS("height", "24.5px");
      await choose(page, "Density", "Comfortable");
      await expect(email).toHaveCSS("height", "31.5px");
      await choose(page, "Density", "Standard");
      await expect(email).toHaveCSS("height", "28px");
    });

    await test.step("font size", async () => {
      expect(await readStyle(label, "font-family")).toMatch(/system-ui/);
      await expect(label).toHaveCSS("font-size", "12px");
      await choose(page, "Font size", "Small");
      await expect(label).toHaveCSS("font-size", "11.25px");
      await choose(page, "Font size", "Large");
      await expect(label).toHaveCSS("font-size", "13.5px");
      await choose(page, "Font size", "Medium");
      await expect(label).toHaveCSS("font-size", "12px");
    });

    await test.step("motion", async () => {
      await expect(submit).toHaveCSS("transition-duration", "0.2s");
      await page.emulateMedia({ reducedMotion: "reduce" });
      await expect(submit).toHaveCSS("transition-duration", "0s");
      await page.emulateMedia({ reducedMotion: "no-preference" });
      await choose(page, "Motion", "Reduced");
      await expect(submit).toHaveCSS("transition-duration", "0s");
    });

    await page.getByLabel("Language").selectOption("Bahasa Indonesia");
    await expect(page.getByLabel("Email")).toHaveAccessibleDescription(
      "Masukkan alamat email yang valid, misalnya nama@example.com.",
    );
    await expect(page.getByLabel("Kata sandi")).toHaveAccessibleDescription(
      "Pilih kata sandi sepanjang 8 sampai 128 karakter.",
    );
    await expect(page.getByLabel("Nama")).toHaveValue("Budi & Søren");
    await expect(page.getByLabel("Email")).toHaveValue("not-an-email");
    await expect(page.getByLabel("Kata sandi")).toHaveValue("short");

    await page.getByRole("button", { name: "Preferensi" }).click();
    const choices = page.getByRole("dialog", { name: "Preferensi" });
    await expect(choices.getByRole("radiogroup")).toHaveCount(5);
    await expect(choices.getByRole("radio", { name: "Dikurangi" })).toBeChecked();
    await expect(choices.getByRole("button", { name: "Tutup" })).toBeVisible();
  });
});

for (const theme of ["Light", "Dark"]) {
  test(`shows the focus and readable text by keyboard in the theme ${theme}`, async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 640 });
    await submitInvalidRegistration(page);
    await choose(page, "Theme", theme);
    await page.reload();
    await expect(page.getByLabel("Name")).toBeVisible();
    const choices = page.getByRole("dialog", { name: "Preferences" });

    /** Presses `key` and expects the focus on `target`, where it can be seen. */
    async function press(key: string, target: Locator, region?: string): Promise<void> {
      await page.keyboard.press(key);
      await expect(target).toBeFocused();
      expect(await findFaintParts(page, region)).toEqual([]);
    }
    const pressInDialog = (key: string, target: Locator) => press(key, target, "[role=dialog]");
    const option = (group: string, name: string) =>
      choices.getByRole("radiogroup", { name: group }).getByRole("radio", { name });

    await press("Tab", page.getByRole("link", { name: "Skip to content" }));
    await press("Tab", page.getByRole("link", { name: "Web application" }));
    await press("Tab", page.getByRole("navigation").getByRole("link", { name: "Sign in" }));
    await press("Tab", page.getByLabel("Language"));
    await press("Tab", page.getByRole("button", { name: "Preferences" }));

    await pressInDialog("Enter", choices.getByRole("button", { name: "Close" }));
    await pressInDialog("Tab", option("Theme", theme));
    await pressInDialog("Tab", option("Accent color", "Black"));
    await pressInDialog("Tab", option("Density", "Standard"));
    await pressInDialog("ArrowRight", option("Density", "Comfortable"));
    await expect(option("Density", "Comfortable")).toBeChecked();
    await pressInDialog("Tab", option("Font size", "Medium"));
    await pressInDialog("ArrowRight", option("Font size", "Large"));
    await pressInDialog("Tab", option("Motion", "Same as system"));
    await pressInDialog("Tab", choices.getByRole("button", { name: "Close" }));
    await pressInDialog("Shift+Tab", option("Motion", "Same as system"));
    const width = await readHiddenWidth(choices);
    expect(width).toBe(0);
    await press("Escape", page.getByRole("button", { name: "Preferences" }));

    await press("Tab", page.getByLabel("Name"));
    await page.keyboard.type("Budi");
    await press("Tab", page.getByLabel("Email"));
    await page.keyboard.type("not-an-email");
    await press("Tab", page.getByLabel("Password"));
    await page.keyboard.type("short");
    await press("Tab", page.getByRole("button", { name: "Create account" }));
    await page.keyboard.press("Enter");
    await expect(page.getByLabel("Password")).toHaveAccessibleDescription(
      "Choose a password of 8 to 128 characters.",
    );
    // The form leads to the first field that has to change.
    await expect(page.getByLabel("Email")).toBeFocused();
    expect(await findFaintParts(page)).toEqual([]);
    await press("Tab", page.getByLabel("Password"));
    await press("Tab", page.getByRole("button", { name: "Create account" }));
    await press("Tab", page.getByRole("main").getByRole("link", { name: "Sign in" }));
    await press("Tab", page.getByRole("link", { name: "Forgot your password?" }));
  });
}

test("shows the choices and the language before the application starts", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto("/login");
  await choose(page, "Theme", "Dark");
  await choose(page, "Font size", "Large");
  await page.getByLabel("Language").selectOption("Bahasa Indonesia");

  const start = Promise.withResolvers<void>();
  await page.route("**/_nuxt/*.js", async (route) => {
    await start.promise;
    await route.continue();
  });
  await page.reload({ waitUntil: "commit" });

  await expect(page.getByRole("status")).toHaveText("Memuat");
  await expect(page.locator("html")).toHaveAttribute("lang", "id");
  await expect(page.locator("html")).toHaveCSS("font-size", "18px");
  expect(await readBackground(page)).toBe(DARK);

  start.resolve();
  await expect(page.getByRole("heading", { name: "Masuk" })).toBeVisible();
  expect(await readBackground(page)).toBe(DARK);
});

test("keeps the choices of a visitor on the device, apart from an account", async ({
  page,
  request,
}) => {
  const account = await createUser(request, ["user"]);
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto("/no-such-page/at-all");
  await expect(page.getByRole("heading", { name: "Page not found" })).toBeVisible();
  await choose(page, "Theme", "Dark");
  await expect.poll(() => readBackground(page)).toBe(DARK);

  await page.goto("/login");
  expect(await readBackground(page)).toBe(DARK);
  await submitSignInForm(page, account);
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  await expect.poll(() => readBackground(page)).toBe(LIGHT);

  await openUserMenu(page);
  await page.getByRole("banner").getByRole("button", { name: "Sign out" }).click();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  expect(await readBackground(page)).toBe(DARK);
});

test("falls back to the defaults for stored choices that it does not know", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" });
  await page.addInitScript(() => {
    localStorage.setItem("preferences", '{"theme":"neon","density":"compact"}');
  });
  await page.goto("/login");

  expect(await readBackground(page)).toBe(LIGHT);
  await page.getByRole("button", { name: "Preferences" }).click();
  await expect(page.getByRole("radio", { name: "Light", exact: true })).toBeChecked();
  await expect(page.getByRole("radio", { name: "Compact" })).toBeChecked();
});
