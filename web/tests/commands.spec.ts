import { expect, test } from "@playwright/test";
import type { Locator } from "@playwright/test";

import { createUser, replaceRoles, setIdentity } from "./support/accounts";
import {
  chooseCommand,
  COMMAND_LANGUAGES,
  commandDialog,
  ENGLISH,
  openCommands,
  runCommand,
} from "./support/commands";
import { findFaintParts } from "./support/contrast";
import {
  LANGUAGES,
  openUserMenu,
  selectIdentity,
  signInWithBothIdentities,
} from "./support/dashboards";
import { administrator, apiUrl } from "./support/environment";
import { PHONE } from "./support/navigation";
import { saveNavigation } from "./support/preferences";
import { holdAnswer, PROFILE_URL } from "./support/session";
import { signIn, submitSignInForm } from "./support/signIn";
import { addMemberWith, changeRole } from "./support/workspaceRoles";
import {
  addMember,
  createUserWithPermission,
  createWorkspace,
  removeMember,
  transferOwnership,
} from "./support/workspaces";

const WORKSPACES_URL = `${apiUrl}/api/v1/workspaces?*`;

/** What the pages for signing in say in the language of `locale`. */
function language(locale: string) {
  return LANGUAGES.find((each) => each.locale === locale);
}

/** The names of the commands in each group, without what else a row says. */
async function readGroups(commands: Locator): Promise<Record<string, string[]>> {
  const groups: Record<string, string[]> = {};
  for (const group of await commands.getByRole("group").all()) {
    const title = await group.locator("[data-slot=command-group-title]").innerText();
    groups[title] = await group.locator("[data-slot=command-label]").allInnerTexts();
  }
  return groups;
}

async function highlighted(commands: Locator): Promise<string> {
  return commands.locator("[role=option][data-highlighted] [data-slot=command-label]").innerText();
}

for (const text of COMMAND_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("goes to a hidden screen and to another workspace by keyboard", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const atlas = await createWorkspace(request, owner, "Atlas");
      const borealis = await createWorkspace(request, owner, "Borealis");
      await saveNavigation(request, owner, atlas.id, { hiddenSections: ["team"] });
      await page.goto(`/${atlas.slug}`);
      await submitSignInForm(page, owner, text);
      await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();

      const commands = await openCommands(page, text);
      await expect(commands.getByRole("option")).toHaveCount(16);
      expect(await readGroups(commands)).toEqual(text.groupsInWorkspace);

      const [first, second, third] = Object.values(text.groupsInWorkspace)[0] ?? [];
      await expect.poll(() => highlighted(commands)).toBe(first);
      await page.keyboard.press("ArrowDown");
      await page.keyboard.press("ArrowDown");
      await expect.poll(() => highlighted(commands)).toBe(third);
      await page.keyboard.press("ArrowUp");
      await expect.poll(() => highlighted(commands)).toBe(second);
      await page.keyboard.press("End");
      await expect.poll(() => highlighted(commands)).toBe(text.switchToBorealis);
      await page.keyboard.press("ArrowDown");
      await expect.poll(() => highlighted(commands)).toBe(first);

      await page.keyboard.type("member xyz");
      await expect(commands.getByText(text.nothing)).toBeVisible();
      await page.keyboard.press("ControlOrMeta+A");
      await page.keyboard.type(text.members.toUpperCase());
      await expect(commands.getByRole("status")).toHaveText(text.found);
      await page.keyboard.press("Enter");

      await expect(page.getByRole("heading", { name: text.members, exact: true })).toBeVisible();
      await expect(page).toHaveURL(`/${atlas.slug}/members`);
      await expect(commands).toHaveCount(0);
      await expect(page.getByRole("main")).toBeFocused();

      await runCommand(page, text.switchToBorealis, text);
      await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
      await expect(page).toHaveURL(`/${borealis.slug}`);
      await expect(page.getByRole("main")).toBeFocused();
    });

    test("runs what belongs to the user and returns the focus", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const atlas = await createWorkspace(request, owner, "Atlas");
      await page.goto(`/${atlas.slug}`);
      await submitSignInForm(page, owner, text);
      const origin = page.getByRole("button", { name: text.sidebar, exact: true });
      await expect(origin).toHaveAttribute("aria-expanded", "true");
      await origin.focus();

      await runCommand(page, text.dark, text);
      await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
      await expect(origin).toBeFocused();

      await runCommand(page, text.toggleSidebar, text);
      await expect(origin).toHaveAttribute("aria-expanded", "false");
      await expect(origin).toBeFocused();

      for (const name of [text.preferences, text.customize, text.shortcuts]) {
        await runCommand(page, name, text);
        const dialog = page.getByRole("dialog", { name, exact: true });
        await expect(dialog).toBeVisible();
        await expect(page.getByRole("dialog")).toHaveCount(1);
        await page.keyboard.press("Escape");
        await expect(page.getByRole("dialog")).toHaveCount(0);
        await expect(origin).toBeFocused();
      }

      await openCommands(page, text);
      await page.keyboard.press("Escape");
      await expect(commandDialog(page, text)).toHaveCount(0);
      await expect(origin).toBeFocused();
      await openCommands(page, text);
      await page.keyboard.press("ControlOrMeta+K");
      await expect(commandDialog(page, text)).toHaveCount(0);
      await expect(origin).toBeFocused();

      await runCommand(page, text.signOut, text);
      await expect(page.getByRole("main").getByRole("status")).toHaveText(text.signedOut);
      await expect(page.getByRole("dialog")).toHaveCount(0);
    });

    test("goes to every screen of administration and to the other dashboard", async ({
      page,
      request,
    }) => {
      await signInWithBothIdentities(page, request, language(text.locale));
      await page.getByRole("button", { name: text.administrator }).click();
      await expect(page.getByRole("heading", { name: text.administrator })).toBeVisible();
      const commands = await openCommands(page, text);
      await expect
        .poll(async () => Object.values(await readGroups(commands))[0])
        .toEqual(text.administrationScreens);
      expect(Object.keys(await readGroups(commands))).toHaveLength(2);

      await chooseCommand(commands, text.switchToStaff);

      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
      await expect(page.getByRole("main")).toBeFocused();
      const staffCommands = await openCommands(page, text);
      await expect(
        staffCommands.getByRole("option", { name: text.administrationScreens[1] }),
      ).toHaveCount(0);
      await expect(staffCommands.getByText(text.workspacesFailed)).toHaveCount(0);
    });

    test("opens nothing for a member who was removed meanwhile", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const atlas = await createWorkspace(request, owner, "Atlas");
      const borealis = await createWorkspace(request, owner, "Borealis");
      await addMember(request, atlas, owner, member);
      await addMember(request, borealis, owner, member);
      await page.goto(`/${atlas.slug}`);
      await submitSignInForm(page, member, text);
      const commands = await openCommands(page, text);
      await expect(commands.getByRole("option", { name: text.switchToBorealis })).toBeVisible();

      await removeMember(request, borealis, owner, member);
      await chooseCommand(commands, text.switchToBorealis);
      await expect(commands.getByRole("alert")).toHaveText(text.switchRefused);
      await expect(commands).toBeInViewport({ ratio: 1 });
      await expect(commands.getByRole("combobox")).toHaveValue("");
      await expect(commands.getByRole("option", { name: text.switchToBorealis })).toHaveCount(0);
      await expect(page).toHaveURL(`/${atlas.slug}`);

      await removeMember(request, atlas, owner, member);
      await chooseCommand(commands, text.members);
      await expect(commands.getByRole("alert")).toHaveText(text.membersRefused);
      await page.keyboard.press("Escape");
      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
      await expect(page).toHaveURL(`/${atlas.slug}`);
      await expect(page.getByText("Atlas")).toHaveCount(0);
    });

    test("opens no settings for an owner who handed the workspace over", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const successor = await createUser(request, ["user"]);
      const atlas = await createWorkspace(request, owner, "Atlas");
      await addMember(request, atlas, owner, successor);
      await page.goto(`/${atlas.slug}`);
      await submitSignInForm(page, owner, text);
      const commands = await openCommands(page, text);
      await expect(commands.getByRole("option", { name: text.settings })).toBeVisible();

      await transferOwnership(request, atlas, owner, successor);
      await chooseCommand(commands, text.settings);

      await expect(commands.getByRole("alert")).toHaveText(text.settingsRefused);
      await expect(page).toHaveURL(`/${atlas.slug}`);
      await page.keyboard.press("Escape");
      const again = await openCommands(page, text);
      await expect(again.getByRole("alert")).toHaveCount(0);
      await expect(again.getByRole("option", { name: text.members })).toBeVisible();
      await expect(again.getByRole("option", { name: text.settings })).toHaveCount(0);
    });

    test("opens nothing that a role edit has just taken from the member", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const atlas = await createWorkspace(request, owner, "Atlas");
      const role = await addMemberWith(request, atlas, owner, member, [
        "workspace.manage_roles",
        "workspace.update",
      ]);
      await page.goto(`/${atlas.slug}`);
      await submitSignInForm(page, member, text);
      const commands = await openCommands(page, text);
      await expect(commands.getByRole("option", { name: text.settings })).toBeVisible();

      await changeRole(request, atlas, owner, role.name, {
        permissions: ["workspace.manage_roles"],
      });
      await chooseCommand(commands, text.settings);
      await expect(commands.getByRole("alert")).toHaveText(text.settingsRefused);
      await expect(commands.getByRole("option", { name: text.settings })).toHaveCount(0);

      await changeRole(request, atlas, owner, role.name, { permissions: [] });
      await chooseCommand(commands, text.roles);
      await expect(commands.getByRole("alert")).toHaveText(text.rolesRefused);
      await expect(commands.getByRole("option", { name: text.roles })).toHaveCount(0);
      await expect(page).toHaveURL(`/${atlas.slug}`);

      await chooseCommand(commands, text.access);
      await expect(page.getByRole("heading", { name: text.access, exact: true })).toBeVisible();
      await expect(page).toHaveURL(`/${atlas.slug}/access`);
    });

    test("explains a lost dashboard on the one that is left", async ({ page, request }) => {
      const account = await signInWithBothIdentities(page, request, language(text.locale));
      await page.getByRole("button", { name: text.administrator }).click();
      const users = text.administrationScreens[1];
      const commands = await openCommands(page, text);
      await expect(commands.getByRole("option", { name: users })).toBeVisible();

      await setIdentity(request, account, "administrator", false);
      await chooseCommand(commands, users);

      await expect(
        page.getByRole("heading", { name: text.staff, includeHidden: true }),
      ).toBeVisible();
      await expect(page).toHaveURL("/");
      await expect(commandDialog(page, text).getByRole("alert")).toHaveText(text.usersRefused);
    });
  });
}

test("takes the list of users off the screen with the permission", async ({ page, request }) => {
  const account = await createUserWithPermission(request, "users:read", "sessions:read");
  await signIn(page, account);
  await runCommand(page, "Users");
  const rows = page.getByRole("main").getByRole("listitem");
  await expect(rows.first()).toBeVisible();
  const commands = await openCommands(page);
  await expect(commands.getByRole("option", { name: "Identities" })).toBeVisible();

  await replaceRoles(request, account, ["admin"]);
  await replaceRoles(request, account, []);
  await chooseCommand(commands, "Identities");

  await expect(page).not.toHaveURL("/admin/identities");
  await expect(rows).toHaveCount(0);
});

test("runs nothing that was dismissed before the API answered", async ({ page }) => {
  await signIn(page, administrator);
  const commands = await openCommands(page);
  await expect(commands.getByRole("option", { name: "Users" })).toBeVisible();
  await page.waitForLoadState("networkidle");
  const answer = await holdAnswer(page, PROFILE_URL);

  await chooseCommand(commands, "Users");
  await expect(commands.getByRole("status")).toHaveText("Checking your access");
  await answer.answered;
  await page.keyboard.press("Escape");
  await expect(commands).toHaveCount(0);
  const arrival = page.waitForResponse(PROFILE_URL);
  answer.release();
  await (await arrival).finished();
  await page.evaluate(() => window.useNuxtApp().$api.GET("/api/v1/auth/me"));

  await expect(page).toHaveURL("/admin");
  await expect(page.getByRole("dialog")).toHaveCount(0);
});

test("runs nothing of a workspace that the user left meanwhile", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  const borealis = await createWorkspace(request, owner, "Borealis");
  await page.goto(`/${borealis.slug}`);
  await submitSignInForm(page, owner);
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await runCommand(page, "Switch to Atlas");
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
  const commands = await openCommands(page);
  await expect(commands.getByRole("option", { name: "Switch to Borealis" })).toBeVisible();
  const answer = await holdAnswer(page, `${apiUrl}/api/v1/workspace-addresses/${atlas.slug}`);

  await chooseCommand(commands, "Members");
  await answer.answered;
  await page.goBack();
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  answer.release();
  await page.evaluate(() => window.useNuxtApp().$api.GET("/api/v1/auth/me"));

  await expect(page).toHaveURL(`/${borealis.slug}`);
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await runCommand(page, "Members");
  await expect(page).toHaveURL(`/${borealis.slug}/members`);
});

test("shows no workspaces that arrive after the switch to administration", async ({
  page,
  context,
  request,
}) => {
  const account = await signInWithBothIdentities(page, request);
  await createWorkspace(request, account, "Atlas");
  await page.getByRole("button", { name: "Staff dashboard" }).click();
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  const answer = await holdAnswer(page, WORKSPACES_URL);
  const commands = await openCommands(page);
  await answer.answered;
  await expect(commands.getByText("Loading your workspaces")).toBeVisible();

  const other = await context.newPage();
  await other.goto("/");
  await openUserMenu(other);
  await selectIdentity(other, "Switch to Administrator");
  await expect(
    page.getByRole("heading", { name: "Administrator dashboard", includeHidden: true }),
  ).toBeVisible();
  answer.release();

  const next = await openCommands(page);
  await expect(next.getByRole("option", { name: "Users" })).toBeVisible();
  await expect(next.getByRole("option", { name: "Atlas" })).toHaveCount(0);
  await expect(next.getByRole("option", { name: "Overview" })).toHaveCount(1);
});

test("does not run what is in effect already", async ({ page }) => {
  await signIn(page, administrator);
  const commands = await openCommands(page);
  const system = commands.getByRole("option", { name: "Theme: System" });
  await expect(system).toHaveAttribute("aria-disabled", "true");
  await expect(system).toContainText("Current");

  await system.click({ force: true });
  await expect(commands).toBeVisible();
  await chooseCommand(commands, "Theme: System");
  await expect(commands).toBeVisible();
});

test("leaves the workspaces out while they cannot be loaded", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  await createWorkspace(request, owner, "Atlas");
  await signIn(page, owner);
  await page.route(WORKSPACES_URL, (route) => route.abort());

  const commands = await openCommands(page);
  await expect(commands.getByText("Your workspaces could not be loaded.")).toBeVisible();
  await expect(commands.getByRole("option", { name: "Overview" })).toBeVisible();
  await page.unroute(WORKSPACES_URL);
  await page.keyboard.press("Escape");
  await runCommand(page, "Switch to Atlas");
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
});

test("offers the workspaces of every page of the API", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  for (const name of ["Atlas", "Borealis", "Cygnus"]) await createWorkspace(request, owner, name);
  await signIn(page, owner);
  await page.route(WORKSPACES_URL, (route) =>
    route.continue({ url: route.request().url().replace("limit=100", "limit=2") }),
  );

  const commands = await openCommands(page);
  await expect(commands.getByRole("option", { name: "Switch to" })).toHaveCount(3);
});

test.describe("on a phone", () => {
  test.use({ viewport: PHONE, hasTouch: true });

  test("runs commands by touch", async ({ page, request }) => {
    const owner = await createUser(request, ["user"]);
    const atlas = await createWorkspace(request, owner, "Atlas");
    await page.goto(`/${atlas.slug}`);
    await submitSignInForm(page, owner);
    const button = page.getByRole("banner").getByRole("button", { name: "Commands" });
    await button.tap();
    const commands = commandDialog(page);
    await expect(commands.getByRole("option", { name: "Switch to Atlas" })).toBeVisible();
    // There is no sidebar to show.
    await expect(commands.getByRole("option", { name: "Show or hide" })).toHaveCount(0);
    const small = await commands
      .getByRole("option")
      .evaluateAll((options) =>
        options
          .filter((option) => option.getBoundingClientRect().height < 44)
          .map((option) => option.textContent),
      );
    expect(small).toEqual([]);
    const box = await commands.boundingBox();
    expect(box?.x).toBeGreaterThanOrEqual(0);
    expect((box?.x ?? 0) + (box?.width ?? 999)).toBeLessThanOrEqual(PHONE.width);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(PHONE.width);

    await commands.getByRole("option", { name: "Members" }).tap();
    await expect(page.getByRole("heading", { name: "Members", exact: true })).toBeVisible();
    await expect(page.getByRole("main")).toBeFocused();
  });
});

for (const theme of ["light", "dark"] as const) {
  test(`stays readable in the ${theme} theme`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: theme });
    await signIn(page, administrator);
    const button = page.getByRole("banner").getByRole("button", { name: "Commands" });
    // The outline of the focus shows once the user has pressed a key.
    await page.keyboard.press("Tab");
    await button.focus();
    expect(await findFaintParts(page, "header")).toEqual([]);
    await button.press("Enter");
    const commands = commandDialog(page);
    await expect(commands.getByRole("option", { name: "Users" })).toBeVisible();
    expect(await findFaintParts(page, "[role=dialog]")).toEqual([]);
    await commands.getByRole("combobox").fill("nothing like this");
    await expect(
      commands.getByText(ENGLISH.nothing.replace("member xyz", "nothing like this")),
    ).toBeVisible();
    expect(await findFaintParts(page, "[role=dialog]")).toEqual([]);
    await page.keyboard.press("Escape");
    await runCommand(page, "Keyboard shortcuts");
    await expect(page.getByRole("dialog", { name: "Keyboard shortcuts" })).toBeVisible();
    expect(await findFaintParts(page, "[role=dialog]")).toEqual([]);
  });
}
