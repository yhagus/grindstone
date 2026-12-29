import { expect, test } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../app/generated/api";
import { createUser } from "./support/accounts";
import {
  chooseCommand,
  COMMAND_LANGUAGES,
  commandDialog,
  openCommands,
  runCommand,
} from "./support/commands";
import { PHONE } from "./support/navigation";
import { saveNavigation } from "./support/preferences";
import { submitSignInForm } from "./support/signIn";
import { createRole, permissionBox, ROLE_LANGUAGES } from "./support/workspaceRoles";
import type { RoleText } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";
import { openSwitcher, switchTo } from "./support/workspaceSwitching";

type Workspace = components["schemas"]["v1WorkspaceView"];

const [ENGLISH] = ROLE_LANGUAGES;

/** Opens a role of the workspace Atlas as its owner, who also has Borealis, and starts an edit. */
async function startEdit(page: Page, request: APIRequestContext, text: RoleText = ENGLISH) {
  const owner = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  const borealis = await createWorkspace(request, owner, "Borealis");
  await saveNavigation(request, owner, atlas.id, {
    favorites: [{ type: "destination", id: "members" }],
  });
  const role = await createRole(request, atlas, owner, "Developer");
  await page.goto(`/${atlas.slug}/roles/${role.id}`);
  await submitSignInForm(page, owner, text);
  const edited = permissionBox(page, text.permissions.invite);
  await edited.check();
  return { atlas, borealis, roleUrl: `/${atlas.slug}/roles/${role.id}`, edited };
}

function leaveQuestion(page: Page, text: RoleText = ENGLISH): Locator {
  return page.getByRole("dialog", { name: text.leaveQuestion });
}

/** Expects the question to be the only dialog and to hold the focus. */
async function expectQuestion(page: Page, text: RoleText = ENGLISH): Promise<void> {
  await expect(leaveQuestion(page, text)).toBeVisible();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await expect(leaveQuestion(page, text).locator(":focus")).toHaveCount(1);
}

async function expectMembers(page: Page, workspace: Workspace, title: string): Promise<void> {
  await expect(page.getByRole("heading", { name: title, exact: true })).toBeVisible();
  await expect(page).toHaveURL(`/${workspace.slug}/members`);
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("main")).toBeFocused();
}

for (const text of ROLE_LANGUAGES) {
  const commandText = COMMAND_LANGUAGES.find(({ locale }) => locale === text.locale);

  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("asks before a command leaves an edit behind", async ({ page, request }) => {
      if (!commandText) throw new Error(`No commands in ${text.locale}.`);
      const { atlas, roleUrl, edited } = await startEdit(page, request, text);
      await edited.focus();

      await runCommand(page, commandText.members, commandText);
      await expectQuestion(page, text);
      await leaveQuestion(page, text).getByRole("button", { name: text.stay }).click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
      await expect(page).toHaveURL(roleUrl);
      await expect(edited).toBeChecked();
      await expect(edited).toBeFocused();

      await runCommand(page, commandText.members, commandText);
      await leaveQuestion(page, text).getByRole("button", { name: text.leave }).click();
      await expectMembers(page, atlas, commandText.members);
    });
  });
}

test("asks before a favorite or another workspace replaces an edit", async ({ page, request }) => {
  const { borealis, roleUrl, edited } = await startEdit(page, request);
  const favorite = page.getByRole("list", { name: "Favorites" }).getByRole("link");

  await favorite.click();
  await expectQuestion(page);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(favorite).toBeFocused();

  await switchTo(page, "Borealis");
  await expectQuestion(page);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page).toHaveURL(roleUrl);
  await expect(edited).toBeChecked();

  const switcher = await openSwitcher(page);
  await switcher.getByRole("link", { name: "Borealis" }).click();
  await leaveQuestion(page).getByRole("button", { name: "Leave page" }).click();
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await expect(page).toHaveURL(`/${borealis.slug}`);
});

test("puts the commands in place of the question, and asks again", async ({ page, request }) => {
  const { atlas, roleUrl, edited } = await startEdit(page, request);
  await edited.focus();
  await runCommand(page, "Home");
  await expectQuestion(page);

  const commands = commandDialog(page);
  await page.keyboard.press("ControlOrMeta+K");
  await expect(commands.getByRole("combobox")).toBeFocused();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await page.keyboard.press("Escape");
  await expect(commands).toHaveCount(0);
  await expect(page).toHaveURL(roleUrl);
  await expect(edited).toBeFocused();
  await expect(edited).toBeChecked();

  await runCommand(page, "Home");
  await expectQuestion(page);
  await page.keyboard.press("ControlOrMeta+K");
  await chooseCommand(commands, "Members");
  await expectQuestion(page);
  await leaveQuestion(page).getByRole("button", { name: "Leave page" }).click();
  await expectMembers(page, atlas, "Members");
});

test("leaves the keys to the fields of a role", async ({ page, request }) => {
  await startEdit(page, request);
  const search = page.getByRole("searchbox", { name: "Search permissions" });
  await search.click();
  await page.keyboard.type("cpsa/jk?");
  await expect(search).toHaveValue("cpsa/jk?");
  const description = page.getByLabel("Description");
  await description.click();
  await page.keyboard.type("Why? c/j");
  await expect(description).toHaveValue("Why? c/j");
  await expect(page.getByRole("dialog")).toHaveCount(0);

  await openCommands(page);
  await page.keyboard.press("Escape");
  await expect(commandDialog(page)).toHaveCount(0);
  await expect(description).toBeFocused();
});

test.describe("on a phone", () => {
  test.use({ viewport: PHONE, hasTouch: true });

  test("asks before the drawer and the bottom navigation leave an edit", async ({
    page,
    request,
  }) => {
    const { atlas, roleUrl, edited } = await startEdit(page, request);
    await page.getByRole("button", { name: "Menu" }).tap();
    const drawer = page.getByRole("dialog", { name: "Staff navigation" });
    await drawer.getByRole("list", { name: "Favorites" }).getByRole("link").tap();
    await expectQuestion(page);
    await leaveQuestion(page).getByRole("button", { name: "Keep editing" }).tap();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page).toHaveURL(roleUrl);
    await expect(edited).toBeChecked();
    // The link that had the focus is gone with the drawer.
    await expect(page.getByRole("main")).toBeFocused();

    await page
      .getByRole("navigation", { name: "Frequent destinations" })
      .getByRole("link", { name: "Projects" })
      .tap();
    await expectQuestion(page);
    await leaveQuestion(page).getByRole("button", { name: "Leave page" }).tap();
    await expect(page).toHaveURL(`/${atlas.slug}/projects`);
    await expect(page.getByRole("heading", { name: "Projects", exact: true })).toBeVisible();
  });
});
