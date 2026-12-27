import { expect, test } from "@playwright/test";
import type { Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import {
  addField,
  COMMAND_LANGUAGES,
  commandDialog,
  openCommands,
  useSystem,
} from "./support/commands";
import { openUserMenu } from "./support/dashboards";
import { administrator } from "./support/environment";
import { openPreferences, option, savePreferences } from "./support/preferences";
import { signIn, submitSignInForm } from "./support/signIn";

/** Every single key that the application has or will have, and capitals. */
const SINGLE_KEYS = "cpsa/jk?CPSAJK";

function sidebarButton(page: Page) {
  return page.getByRole("button", { name: "Sidebar", exact: true });
}

/** Expects that no key did anything: no dialog, no other page and the sidebar as it was. */
async function expectNothingHappened(page: Page): Promise<void> {
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page).toHaveURL("/admin");
  await expect(sidebarButton(page)).toHaveAttribute("aria-expanded", "true");
}

for (const text of COMMAND_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("shows the shortcuts and returns the focus", async ({ page }) => {
      await useSystem(page, "MacIntel");
      await page.goto("/login");
      await submitSignInForm(page, administrator, text);
      const link = page.getByRole("link", { name: text.administrationScreens[1] });
      await link.focus();

      await page.keyboard.press("?");
      const help = page.getByRole("dialog", { name: text.shortcuts });
      await expect(help.getByRole("term")).toHaveText([
        text.openCommands,
        text.toggleSidebar,
        text.shortcuts,
      ]);
      await expect(help.getByRole("definition")).toHaveText(["⌘K", "⌘B", "?"]);
      await page.keyboard.press("Escape");
      await expect(help).toHaveCount(0);
      await expect(link).toBeFocused();
    });

    test("turns single keys off and on again", async ({ page, request }) => {
      const account = await createUser(request, ["user"]);
      await savePreferences(request, account, { singleKeyShortcuts: false });
      await page.goto("/login");
      await submitSignInForm(page, account, text);
      const userMenu = page.getByRole("button", { name: text.account });
      await expect(userMenu).toBeVisible();
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();

      await page.keyboard.press("?");
      await expect(page.getByRole("dialog")).toHaveCount(0);
      await openCommands(page, text);
      await page.keyboard.press("Escape");
      await openUserMenu(page);
      await page.getByRole("button", { name: text.shortcuts }).click();
      const help = page.getByRole("dialog", { name: text.shortcuts });
      await expect(help).toContainText(text.singleKeysOff);
      await expect(help.getByRole("term")).toHaveText([text.openCommands, text.toggleSidebar]);

      await help.getByRole("button", { name: text.preferences }).click();
      const preferences = page.getByRole("dialog", { name: text.preferences });
      await preferences.getByRole("radio", { name: /^(On|Aktif)$/ }).click();
      await page.keyboard.press("Escape");
      await expect(page.getByRole("dialog")).toHaveCount(0);
      await expect(page.getByRole("button", { name: text.shortcuts })).toBeFocused();
      await page.keyboard.press("?");
      await expect(help.getByRole("term")).toHaveCount(3);
    });
  });
}

const FIELDS = [
  { name: "an input", html: "<input>" },
  { name: "a textarea", html: "<textarea></textarea>" },
  { name: "an editor", html: "<div contenteditable=true style='min-height: 2rem'></div>" },
];

for (const { name, html } of FIELDS) {
  test(`leaves every key to ${name}`, async ({ page }) => {
    await signIn(page, administrator);
    const field = await addField(page, html);
    await field.click();

    await page.keyboard.type(SINGLE_KEYS);

    expect(
      await field.evaluate((element) =>
        element instanceof HTMLInputElement || element instanceof HTMLTextAreaElement
          ? element.value
          : element.textContent,
      ),
    ).toBe("cpsa/jk?CPSAJK");
    await expect(field).toBeFocused();
    await expectNothingHappened(page);
  });
}

test("leaves every key to a select", async ({ page }) => {
  await signIn(page, administrator);
  const select = await addField(page, "<select><option>none</option><option>jkl</option></select>");
  const pressed = await page.evaluateHandle(() => {
    const keys: string[] = [];
    window.addEventListener("keydown", (event) => {
      if (!event.defaultPrevented && event.key.length === 1) keys.push(event.key);
    });
    return keys;
  });
  await select.focus();

  await page.keyboard.type(SINGLE_KEYS);

  expect(await pressed.jsonValue()).toEqual([...SINGLE_KEYS]);
  await expectNothingHappened(page);
});

test("toggles the sidebar outside editors only", async ({ page }) => {
  await signIn(page, administrator);
  await page.keyboard.press("ControlOrMeta+B");
  await expect(sidebarButton(page)).toHaveAttribute("aria-expanded", "false");
  const input = await addField(page, "<input>");
  await input.focus();
  await page.keyboard.press("ControlOrMeta+B");
  await expect(sidebarButton(page)).toHaveAttribute("aria-expanded", "true");
  await page.evaluate(() => document.getElementById("added-field")?.remove());

  const editor = await addField(page, "<div contenteditable=true>bold</div>");
  await editor.focus();
  const isPrevented = page.evaluate(
    () =>
      new Promise<boolean>((resolve) => {
        window.addEventListener("keydown", (event) => {
          if (event.key.toLowerCase() === "b") resolve(event.defaultPrevented);
        });
      }),
  );
  await page.keyboard.press("ControlOrMeta+A");
  await page.keyboard.press("ControlOrMeta+B");

  expect(await isPrevented).toBe(false);
  await expectNothingHappened(page);
});

test("opens the commands from a field and gives the text back", async ({ page }) => {
  await signIn(page, administrator);
  const input = await addField(page, "<input>");
  await input.focus();
  await page.keyboard.type("half a sen");

  await openCommands(page);
  await page.keyboard.type("users");
  await page.keyboard.press("Escape");

  await expect(commandDialog(page)).toHaveCount(0);
  await expect(input).toBeFocused();
  await page.keyboard.type("tence");
  await expect(input).toHaveValue("half a sentence");
});

test("ignores single keys with a modifier, from an input method and in a dialog", async ({
  page,
}) => {
  await signIn(page, administrator);
  await sidebarButton(page).focus();
  for (const modifier of ["Control", "Meta", "Alt"]) await page.keyboard.press(`${modifier}+?`);
  await page.evaluate(() => {
    const press = { bubbles: true, isComposing: true };
    document.activeElement?.dispatchEvent(new KeyboardEvent("keydown", { ...press, key: "?" }));
    for (const held of [{ metaKey: true }, { ctrlKey: true }]) {
      const event = new KeyboardEvent("keydown", { ...press, ...held, key: "k" });
      document.activeElement?.dispatchEvent(event);
    }
  });
  await expectNothingHappened(page);

  const preferences = await openPreferences(page);
  await option(preferences, "Theme", "System").focus();
  await page.keyboard.press("?");
  await page.keyboard.press("ControlOrMeta+B");
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await expect(preferences).toBeVisible();
  await page.keyboard.press("Escape");
  await expectNothingHappened(page);
  await page.keyboard.press("?");
  await expect(page.getByRole("dialog", { name: "Keyboard shortcuts" })).toBeVisible();
});

test("uses and names Ctrl where there is no Cmd key", async ({ page }) => {
  await useSystem(page, "Win32");
  await signIn(page, administrator);

  await page.keyboard.press("Control+B");
  await expect(sidebarButton(page)).toHaveAttribute("aria-expanded", "false");
  await page.keyboard.press("Control+K");
  await expect(commandDialog(page)).toBeVisible();
  await page.keyboard.press("Control+K");
  await expect(commandDialog(page)).toHaveCount(0);
  await page.keyboard.press("?");
  const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
  await expect(help.getByRole("definition")).toHaveText(["CtrlK", "CtrlB", "?"]);
});
