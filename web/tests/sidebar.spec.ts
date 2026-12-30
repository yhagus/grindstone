import { expect, test } from "@playwright/test";
import type { Locator } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { openUserMenu, refuseOnce } from "./support/dashboards";
import { apiUrl } from "./support/environment";
import { expectSidebarWidth, PHONE, sidebarEdge } from "./support/navigation";
import {
  chooseLanguage,
  navigationUrl,
  readHiddenWidth,
  readNavigation,
  saveNavigation,
  savePreferences,
} from "./support/preferences";
import { holdAnswer, leaveTab, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import { addMemberWith, assignRoles, changeRole } from "./support/workspaceRoles";
import { addMember, createWorkspace, transferOwnership } from "./support/workspaces";
import { switchTo } from "./support/workspaceSwitching";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    navigation: "Staff navigation",
    menu: "Menu",
    home: "Home",
    inbox: "Inbox",
    myWork: "My Work",
    work: "Work items",
    projects: "Projects",
    workflows: "Workflows",
    itemSettings: "Work item settings",
    fields: "Custom fields",
    timesheets: "Timesheets",
    analytics: "Analytics",
    automation: "Automation",
    recurring: "Recurring work items",
    trash: "Trash",

    members: "Members",
    roles: "Roles",
    access: "Access",
    settings: "Settings",
    team: "Team",
    management: "Management",
    favorites: "Favorites",
    addMembers: "Add Members to favorites",
    addRoles: "Add Roles to favorites",
    addAccess: "Add Access to favorites",
    addSettings: "Add Settings to favorites",
    removeMembers: "Remove Members from favorites",
    removeSettings: "Remove Settings from favorites",
    noFavorites:
      "No favorites yet. Press the star beside a screen in the sidebar to add it, or use the menu beside a project, folder, list or page.",
    search: "Search navigation",
    results: "Search results",
    nothing: "Nothing matches “xyz”.",
    customize: "Customize sidebar",
    hidden: "1 hidden",
    hideTeam: "Hide Team",
    showTeam: "Show Team",
    teamUp: "Move Team up",
    managementUp: "Move Management up",
    managementMoved: "Management is now 1 of 2.",
    settingsUp: "Move Settings up",
    unsaved: "Your latest choices are not saved yet. They still apply here.",
    tryAgain: "Try again",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    navigation: "Navigasi Staf",
    menu: "Menu",
    home: "Beranda",
    inbox: "Kotak masuk",
    myWork: "Pekerjaan Saya",
    work: "Item kerja",
    projects: "Proyek",
    workflows: "Alur kerja",
    itemSettings: "Pengaturan item kerja",
    fields: "Bidang khusus",
    timesheets: "Lembar waktu",
    analytics: "Analitik",
    automation: "Otomatisasi",
    recurring: "Item kerja berulang",
    trash: "Sampah",

    members: "Anggota",
    roles: "Peran",
    access: "Akses",
    settings: "Pengaturan",
    team: "Tim",
    management: "Pengelolaan",
    favorites: "Favorit",
    addMembers: "Tambahkan Anggota ke favorit",
    addRoles: "Tambahkan Peran ke favorit",
    addAccess: "Tambahkan Akses ke favorit",
    addSettings: "Tambahkan Pengaturan ke favorit",
    removeMembers: "Hapus Anggota dari favorit",
    removeSettings: "Hapus Pengaturan dari favorit",
    noFavorites:
      "Belum ada favorit. Tekan bintang di samping sebuah layar di bilah sisi untuk menambahkannya, atau gunakan menu di samping proyek, folder, daftar, atau halaman.",
    search: "Cari navigasi",
    results: "Hasil pencarian",
    nothing: "Tidak ada yang cocok dengan “xyz”.",
    customize: "Atur bilah sisi",
    hidden: "1 disembunyikan",
    hideTeam: "Sembunyikan Tim",
    showTeam: "Tampilkan Tim",
    teamUp: "Naikkan Tim",
    managementUp: "Naikkan Pengelolaan",
    managementMoved: "Pengelolaan sekarang ke-1 dari 2.",
    settingsUp: "Naikkan Pengaturan",
    unsaved: "Pilihan terbaru Anda belum tersimpan. Pilihan itu tetap berlaku di sini.",
    tryAgain: "Coba lagi",
  },
] as const;
const [ENGLISH] = LANGUAGES;

const OWN_PERMISSIONS_URL = `${apiUrl}/api/v1/workspaces/*/members/*/effective-permissions?*`;

/** The links of the group `name` in the navigation. */
function linksOf(navigation: Locator, name: string): Locator {
  return navigation.getByRole("list", { name }).getByRole("link");
}

/** Expects the titles of the sections, from top to bottom. */
async function expectSections(navigation: Locator, titles: string[]): Promise<void> {
  await expect(
    navigation.locator("button[aria-expanded][aria-controls]:not([aria-haspopup])"),
  ).toHaveText(titles);
}

function favorite(id: string) {
  return { type: "destination" as const, id };
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("arranges the sidebar by keyboard and restores it on another device", async ({
      page,
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await page.goto(`/${workspace.slug}`);
      await submitSignInForm(page, owner, text);
      const navigation = page.getByRole("navigation", { name: text.navigation });
      await expectSections(navigation, [text.team, text.management]);

      await navigation.getByRole("button", { name: text.addMembers }).press("Enter");
      await navigation.getByRole("button", { name: text.addSettings }).press("Space");
      await expect(linksOf(navigation, text.favorites)).toHaveText([text.members, text.settings]);
      await expectSections(navigation, [text.favorites, text.team, text.management]);

      await navigation.getByRole("button", { name: text.customize }).press("Enter");
      const dialog = page.getByRole("dialog", { name: text.customize });
      // The first section has no place above it.
      const teamUp = dialog.getByRole("button", { name: text.teamUp });
      await teamUp.press("Enter");
      await expect(teamUp).toBeFocused();
      await expect(dialog.getByRole("status").first()).toBeEmpty();
      const settingsUp = dialog.getByRole("button", { name: text.settingsUp });
      await settingsUp.press("Enter");
      await expect(settingsUp).toBeFocused();
      const managementUp = dialog.getByRole("button", { name: text.managementUp });
      await managementUp.press("Enter");
      await expect(managementUp).toBeFocused();
      await expect(dialog.getByRole("status").first()).toHaveText(text.managementMoved);
      await dialog.getByRole("button", { name: text.hideTeam }).press("Enter");
      await expect(dialog.getByRole("button", { name: text.showTeam })).toBeFocused();
      await page.keyboard.press("Escape");
      await expect(navigation.getByRole("button", { name: text.customize })).toBeFocused();

      await expectSections(navigation, [text.favorites, text.management]);
      await expect(linksOf(navigation, text.favorites)).toHaveText([text.settings, text.members]);
      await expect(navigation.getByText(text.hidden)).toBeVisible();
      await navigation.getByRole("button", { name: text.management, exact: true }).press("Enter");
      await page.getByRole("separator").press("End");
      await expect
        .poll(() => readNavigation(request, owner, workspace.id))
        .toEqual({
          sidebarWidth: 480,
          collapsed: false,
          expandedBranches: [],
          collapsedGroups: ["management"],
          hiddenSections: ["team"],
          sectionOrder: ["management", "team"],
          favorites: [favorite("settings"), favorite("members")],
        });

      const other = await browser.newContext({ locale: text.locale });
      const device = await other.newPage();
      await device.goto(`/${workspace.slug}`);
      await submitSignInForm(device, owner, text);
      const restored = device.getByRole("navigation", { name: text.navigation });
      await expectSections(restored, [text.favorites, text.management]);
      await expect(linksOf(restored, text.favorites)).toHaveText([text.settings, text.members]);
      await expect(
        restored.getByRole("button", { name: text.management, exact: true }),
      ).toHaveAttribute("aria-expanded", "false");
      await expect(device.getByRole("separator")).toHaveAttribute("aria-valuenow", "480");
      await other.close();
    });

    test("finds a hidden section, opens it and shows it again", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await saveNavigation(request, owner, workspace.id, { hiddenSections: ["team"] });
      await page.goto(`/${workspace.slug}`);
      await submitSignInForm(page, owner, text);
      const navigation = page.getByRole("navigation", { name: text.navigation });
      await expect(navigation.getByRole("link")).toHaveText([
        text.home,
        text.inbox,
        text.myWork,
        text.work,
        text.projects,
        text.timesheets,
        text.analytics,
        text.roles,
        text.workflows,
        text.automation,
        text.itemSettings,
        text.fields,
        text.recurring,
        text.access,
        text.settings,
        text.trash,
      ]);

      const search = navigation.getByRole("searchbox", { name: text.search });
      await search.fill("xyz");
      await expect(navigation.getByRole("status")).toHaveText(text.nothing);
      await search.press("Escape");
      await expect(navigation.getByRole("link")).toHaveText([
        text.home,
        text.inbox,
        text.myWork,
        text.work,
        text.projects,
        text.timesheets,
        text.analytics,
        text.roles,
        text.workflows,
        text.automation,
        text.itemSettings,
        text.fields,
        text.recurring,
        text.access,
        text.settings,
        text.trash,
      ]);
      await search.fill(text.members.toUpperCase().slice(0, 4));
      await expect(linksOf(navigation, text.results)).toHaveText([text.members]);
      await search.press("Enter");
      await expect(page).toHaveURL(`/${workspace.slug}/members`);
      await expect(page.getByRole("heading", { name: text.members, exact: true })).toBeVisible();
      await expect(search).toHaveValue("");

      await navigation.getByRole("button", { name: text.customize }).click();
      await page.getByRole("button", { name: text.showTeam }).click();
      await page.keyboard.press("Escape");
      await expect(navigation.getByRole("link")).toHaveText([
        text.home,
        text.inbox,
        text.myWork,
        text.work,
        text.projects,
        text.timesheets,
        text.analytics,
        text.members,
        text.roles,
        text.workflows,
        text.automation,
        text.itemSettings,
        text.fields,
        text.recurring,
        text.access,
        text.settings,
        text.trash,
      ]);
    });

    test("takes the favorites that a role edit closes, and brings them back", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const role = await addMemberWith(request, workspace, owner, member, [
        "workspace.manage_roles",
        "workspace.update",
      ]);
      await page.goto(`/${workspace.slug}`);
      await submitSignInForm(page, member, text);
      const navigation = page.getByRole("navigation", { name: text.navigation });
      for (const name of [text.addRoles, text.addAccess, text.addSettings]) {
        await navigation.getByRole("button", { name }).click();
      }
      const favorites = linksOf(navigation, text.favorites);
      await expect(favorites).toHaveText([text.roles, text.access, text.settings]);
      await expect
        .poll(async () => (await readNavigation(request, member, workspace.id)).favorites)
        .toEqual([favorite("roles"), favorite("access"), favorite("settings")]);

      await leaveTab(page);
      await changeRole(request, workspace, owner, role.name, { permissions: [] });
      await returnToTab(page);
      await expect(favorites).toHaveText([text.access]);
      await expect(linksOf(navigation, text.management)).toHaveText([text.access, text.trash]);
      await page.reload();
      await expect(favorites).toHaveText([text.access]);

      await leaveTab(page);
      await changeRole(request, workspace, owner, role.name, {
        permissions: ["workspace.manage_roles", "workspace.update"],
      });
      await returnToTab(page);
      await expect(favorites).toHaveText([text.roles, text.access, text.settings]);
    });

    test("keeps an arrangement that was not saved until it is", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await page.goto(`/${workspace.slug}`);
      await submitSignInForm(page, owner, text);
      const navigation = page.getByRole("navigation", { name: text.navigation });
      await expectSections(navigation, [text.team, text.management]);
      await page.route(navigationUrl(workspace.id), (route) => route.abort());

      await navigation.getByRole("button", { name: text.addMembers }).click();
      const notice = page.getByRole("alert");
      await expect(notice).toContainText(text.unsaved);
      await page.getByRole("separator").press("End");
      await expect(linksOf(navigation, text.favorites)).toHaveText([text.members]);

      await page.unroute(navigationUrl(workspace.id));
      await notice.getByRole("button", { name: text.tryAgain }).click();
      await expect(notice).toHaveCount(0);
      expect(await readNavigation(request, owner, workspace.id)).toMatchObject({
        sidebarWidth: 480,
        favorites: [favorite("members")],
      });
    });

    test.describe("by touch on a phone", () => {
      test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

      test("finds, pins, orders and removes favorites", async ({ page, request }) => {
        const owner = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        await page.goto(`/${workspace.slug}`);
        await submitSignInForm(page, owner, text);
        await page.getByRole("button", { name: text.menu }).tap();
        const drawer = page.getByRole("dialog", { name: text.navigation });
        const search = drawer.getByRole("searchbox", { name: text.search });

        await search.tap();
        await search.fill(text.members);
        await expect(linksOf(drawer, text.results)).toHaveText([text.members]);
        await drawer.getByRole("button", { name: text.addMembers }).tap();
        await search.fill("");
        await drawer.getByRole("button", { name: text.addSettings }).tap();
        await expect(linksOf(drawer, text.favorites)).toHaveText([text.members, text.settings]);

        await drawer.getByRole("button", { name: text.customize }).tap();
        const dialog = page.getByRole("dialog", { name: text.customize });
        await dialog.getByRole("button", { name: text.settingsUp }).tap();
        expect(await readHiddenWidth(dialog)).toBe(0);
        await dialog.getByRole("button", { name: text.removeMembers }).tap();
        await expect(dialog.getByRole("button", { name: text.removeSettings })).toBeVisible();
        await page.keyboard.press("Escape");
        await expect(linksOf(drawer, text.favorites)).toHaveText([text.settings]);

        await drawer
          .getByRole("list", { name: text.favorites })
          .getByRole("button", { name: text.removeSettings })
          .tap();
        await expect(drawer.getByRole("list", { name: text.favorites })).toHaveCount(0);
        await drawer.getByRole("button", { name: text.customize }).tap();
        await expect(dialog.getByText(text.noFavorites)).toBeVisible();
        await expect
          .poll(async () => (await readNavigation(request, owner, workspace.id)).favorites)
          .toEqual([]);
      });
    });
  });
}

test("keeps the sidebars of two workspaces apart on every device", async ({
  page,
  browser,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  const borealis = await createWorkspace(request, owner, "Borealis");
  await page.goto(`/${atlas.slug}`);
  await submitSignInForm(page, owner);
  const navigation = page.getByRole("navigation", { name: "Staff navigation" });
  // The sidebar takes no changes before the workspace is there.
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
  await sidebarEdge(page).press("End");
  await expectSidebarWidth(page, 480);
  await navigation.getByRole("button", { name: "Add Members to favorites" }).click();
  await switchTo(page, "Borealis");
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await expectSidebarWidth(page, 316);
  await expect(navigation.getByRole("list", { name: "Favorites" })).toHaveCount(0);
  await sidebarEdge(page).press("ArrowRight");
  await page.getByRole("button", { name: "Team", exact: true }).click();
  await expect
    .poll(() => readNavigation(request, owner, borealis.id))
    .toMatchObject({ sidebarWidth: 336, collapsedGroups: ["team"], favorites: [] });

  const other = await browser.newContext();
  const device = await other.newPage();
  await device.goto(`/${atlas.slug}`);
  await submitSignInForm(device, owner);
  await expectSidebarWidth(device, 480);
  await expect(
    device.getByRole("navigation", { name: "Staff navigation" }).getByRole("link"),
  ).toHaveText([
    "Home",
    "Inbox",
    "My Work",
    "Work items",
    "Projects",
    "Timesheets",
    "Analytics",
    "Members",
    "Members",
    "Roles",
    "Workflows",
    "Automation",
    "Work item settings",
    "Custom fields",
    "Recurring work items",
    "Access",
    "Settings",
    "Trash",
  ]);
  await switchTo(device, "Borealis");
  await expectSidebarWidth(device, 336);
  await expect(device.getByRole("button", { name: "Team", exact: true })).toHaveAttribute(
    "aria-expanded",
    "false",
  );
  await other.close();
});

test("shows where the focus goes when the last favorite is removed", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await saveNavigation(request, owner, workspace.id, { favorites: [favorite("members")] });
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  await page.getByRole("button", { name: "Customize sidebar" }).press("Enter");
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("button", { name: "Remove Members from favorites" }).press("Enter");

  const title = dialog.getByRole("heading", { name: "Favorites" });
  await expect(title).toBeFocused();
  await expect(title).toHaveCSS("outline-style", "solid");
});

test("keeps the sidebar of a dashboard from the next user of the device", async ({
  page,
  request,
}) => {
  await page.goto("/login");
  await submitSignInForm(page, await createUser(request, ["user"]));
  await sidebarEdge(page).press("End");
  await expectSidebarWidth(page, 480);
  await page.reload();
  await expectSidebarWidth(page, 480);
  await openUserMenu(page);
  await page.getByRole("banner").getByRole("button", { name: "Sign out" }).click();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  expect(await page.evaluate(() => Object.keys(localStorage).join())).not.toContain("sidebar:");

  await submitSignInForm(page, await createUser(request, ["user"]));
  await expectSidebarWidth(page, 316);
  await openUserMenu(page);
  await page.getByRole("banner").getByRole("button", { name: "Sign out" }).click();

  await submitSignInForm(page, await createUser(request, ["admin"]));
  await sidebarEdge(page).press("End");
  await expectSidebarWidth(page, 480);
  await openUserMenu(page);
  await page.getByRole("banner").getByRole("button", { name: "Sign out" }).click();
  await submitSignInForm(page, await createUser(request, ["admin"]));
  await expectSidebarWidth(page, 316);
});

test("saves a drag once and keeps its end when the user leaves at once", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  await expectSidebarWidth(page, 316);
  const saves: string[] = [];
  page.on("request", (sent) => {
    if (sent.method() === "PATCH") saves.push(sent.url());
  });
  const box = await sidebarEdge(page).boundingBox();
  if (!box) throw new Error("The sidebar has no edge.");
  const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];

  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x + 100, y, { steps: 25 });
  await page.mouse.up();
  await expect
    .poll(async () => (await readNavigation(request, owner, workspace.id)).sidebarWidth)
    .toBe(416);
  expect(saves).toEqual([navigationUrl(workspace.id)]);

  await page.getByRole("button", { name: "Narrower sidebar" }).click();
  await page.goto("about:blank");
  await expect
    .poll(async () => (await readNavigation(request, owner, workspace.id)).sidebarWidth)
    .toBe(396);
});

test("takes a favorite away with the ownership", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const successor = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, successor);
  await saveNavigation(request, owner, workspace.id, {
    favorites: [favorite("settings"), favorite("home")],
  });
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  const navigation = page.getByRole("navigation", { name: "Staff navigation" });
  await expect(linksOf(navigation, "Favorites")).toHaveText(["Settings", "Home"]);

  await leaveTab(page);
  await transferOwnership(request, workspace, owner, successor);
  await returnToTab(page);

  await expect(linksOf(navigation, "Favorites")).toHaveText(["Home"]);
  await navigation.getByRole("searchbox").fill("sett");
  await expect(navigation.getByRole("status")).toHaveText("Nothing matches “sett”.");
  await page.reload();
  await expect(linksOf(navigation, "Favorites")).toHaveText(["Home"]);
});

test("loads the favorites again when the API refuses an outdated list", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const successor = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, successor);
  await saveNavigation(request, owner, workspace.id, {
    favorites: [favorite("settings"), favorite("home")],
  });
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  const navigation = page.getByRole("navigation", { name: "Staff navigation" });
  await expect(linksOf(navigation, "Favorites")).toHaveText(["Settings", "Home"]);

  await transferOwnership(request, workspace, owner, successor);
  await navigation.getByRole("button", { name: "Add Members to favorites" }).click();

  await expect(linksOf(navigation, "Favorites")).toHaveText(["Home", "Members"]);
  await expect(navigation.getByRole("link", { name: "Settings", exact: true })).toHaveCount(0);
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect
    .poll(async () => (await readNavigation(request, owner, workspace.id)).favorites)
    .toEqual([favorite("home"), favorite("members")]);
});

test("drops a favorite that a role edit closed when the API refuses the list", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const role = await addMemberWith(request, workspace, owner, member, [
    "workspace.manage_roles",
    "workspace.update",
  ]);
  await saveNavigation(request, member, workspace.id, {
    favorites: [favorite("roles"), favorite("settings"), favorite("access")],
  });
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, member);
  const navigation = page.getByRole("navigation", { name: "Staff navigation" });
  await expect(linksOf(navigation, "Favorites")).toHaveText(["Roles", "Settings", "Access"]);

  await changeRole(request, workspace, owner, role.name, {
    permissions: ["workspace.manage_roles"],
  });
  await navigation.getByRole("button", { name: "Add Members to favorites" }).click();

  await expect(linksOf(navigation, "Favorites")).toHaveText(["Roles", "Access", "Members"]);
  await expect(linksOf(navigation, "Management")).toHaveText([
    "Roles",
    "Workflows",
    "Access",
    "Trash",
  ]);
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect
    .poll(async () => (await readNavigation(request, member, workspace.id)).favorites)
    .toEqual([favorite("roles"), favorite("access"), favorite("members")]);
});

test("leaves an owner without roles the roles, but not the settings", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await saveNavigation(request, owner, workspace.id, {
    favorites: [favorite("settings"), favorite("roles")],
  });
  await assignRoles(request, workspace, owner, owner, []);
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);

  const navigation = page.getByRole("navigation", { name: "Staff navigation" });
  await expect(linksOf(navigation, "Favorites")).toHaveText(["Roles"]);
  await expect(linksOf(navigation, "Management")).toHaveText([
    "Roles",
    "Workflows",
    "Access",
    "Trash",
  ]);
  await navigation.getByRole("button", { name: "Add Home to favorites" }).click();
  await expect
    .poll(async () => (await readNavigation(request, owner, workspace.id)).favorites)
    .toEqual([favorite("roles"), favorite("home")]);
});

test("follows another tab in the same workspace", async ({ page, context, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  await expectSidebarWidth(page, 316);
  const other = await context.newPage();
  await other.goto(`/${workspace.slug}`);
  await expectSidebarWidth(other, 316);

  await sidebarEdge(page).press("End");
  await expectSidebarWidth(other, 480);
  await other.getByRole("button", { name: "Add Members to favorites" }).click();
  await expect(
    linksOf(page.getByRole("navigation", { name: "Staff navigation" }), "Favorites"),
  ).toHaveText(["Members"]);

  await expect
    .poll(() => readNavigation(request, owner, workspace.id))
    .toMatchObject({ sidebarWidth: 480, favorites: [favorite("members")] });
});

test("keeps the whole arrangement while the permissions are on their way", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await saveNavigation(request, owner, workspace.id, {
    favorites: [favorite("home"), favorite("settings"), favorite("members")],
    hiddenSections: ["team"],
    sectionOrder: ["management", "team"],
  });
  const answer = await holdAnswer(page, OWN_PERMISSIONS_URL);
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  await answer.answered;
  const navigation = page.getByRole("navigation", { name: "Staff navigation" });
  await expect(linksOf(navigation, "Favorites")).toHaveText(["Home", "Members"]);
  await expect(linksOf(navigation, "Management")).toHaveText(["Access", "Trash"]);

  await navigation.getByRole("button", { name: "Customize sidebar" }).click();
  const dialog = page.getByRole("dialog", { name: "Customize sidebar" });
  await dialog.getByRole("button", { name: "Move Members up" }).click();
  await dialog.getByRole("button", { name: "Remove Home from favorites" }).click();
  await dialog.getByRole("button", { name: "Move Team up" }).click();
  await dialog.getByRole("button", { name: "Show Team" }).click();
  await page.keyboard.press("Escape");
  await expect
    .poll(() => readNavigation(request, owner, workspace.id))
    .toMatchObject({
      favorites: [favorite("members"), favorite("settings")],
      hiddenSections: [],
      sectionOrder: ["team", "management"],
    });
  answer.release();

  await expect(linksOf(navigation, "Favorites")).toHaveText(["Members", "Settings"]);
  await expect(linksOf(navigation, "Management")).toHaveText([
    "Roles",
    "Workflows",
    "Automation",
    "Work item settings",
    "Custom fields",
    "Recurring work items",
    "Access",
    "Settings",
    "Trash",
  ]);
});

test("hides a section without a change of permission", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, member);
  await saveNavigation(request, member, workspace.id, { hiddenSections: ["management", "team"] });
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, member);
  await expect(page.getByRole("heading", { name: "Members", exact: true })).toBeVisible();

  const navigation = page.getByRole("navigation", { name: "Staff navigation" });
  await navigation.getByRole("button", { name: "Customize sidebar" }).click();
  await expect(page.getByRole("dialog").getByRole("button", { name: /^Show/ })).toHaveText([
    "Show",
    "Show",
  ]);
  await page.goto(`/${workspace.slug}/settings`);
  await expect(
    page.getByText("You do not have permission to change the settings of this workspace."),
  ).toBeVisible();
});

test("keeps the device's copy when the account does not answer", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await saveNavigation(request, owner, workspace.id, { sidebarWidth: 400 });
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  await expectSidebarWidth(page, 400);

  await refuseOnce(page, navigationUrl(workspace.id), 500, "INTERNAL_ERROR");
  await page.reload();
  await expectSidebarWidth(page, 400);
});

test("searches the screens of administration too", async ({ page, request }) => {
  await page.goto("/login");
  await submitSignInForm(page, await createUser(request, ["admin"]));
  const navigation = page.getByRole("navigation", { name: "Administration" });
  await navigation.getByRole("searchbox", { name: "Search navigation" }).fill("in");
  await expect(linksOf(navigation, "Search results")).toHaveText([
    "Administrators",
    "Invitations",
    "General Settings",
    "Public Sharing",
  ]);
  await expect(navigation.getByRole("button")).toHaveCount(0);
});

for (const theme of ["light", "dark"] as const) {
  test(`stays readable in every part in the ${theme} theme`, async ({ page, request }) => {
    const owner = await createUser(request, ["user"]);
    const workspace = await createWorkspace(request, owner);
    await savePreferences(request, owner, { theme, sidebarAppearance: "accent" });
    await saveNavigation(request, owner, workspace.id, {
      favorites: [favorite("members"), favorite("home")],
      hiddenSections: ["management"],
    });
    await page.goto(`/${workspace.slug}/members`);
    await submitSignInForm(page, owner);
    const navigation = page.getByRole("navigation", { name: "Staff navigation" });
    await expect(linksOf(navigation, "Favorites")).toHaveText(["Members", "Home"]);
    await navigation.getByRole("searchbox").focus();
    expect(await findFaintParts(page)).toEqual([]);
    await page.keyboard.press("Tab");
    await page.keyboard.press("Tab");
    expect(await findFaintParts(page)).toEqual([]);
    await navigation.getByRole("button", { name: "Customize sidebar" }).press("Enter");
    await expect(page.getByRole("dialog")).toBeVisible();
    expect(await findFaintParts(page, "[role=dialog]")).toEqual([]);
  });
}

test("changes the names of the sidebar with the language", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await saveNavigation(request, owner, workspace.id, { favorites: [favorite("members")] });
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner, ENGLISH);
  const navigation = page.getByRole("navigation", { name: /^(Staff navigation|Navigasi Staf)$/ });
  await expectSections(navigation, ["Favorites", "Team", "Management"]);
  await chooseLanguage(page, "Bahasa Indonesia");
  await expectSections(navigation, ["Favorit", "Tim", "Pengelolaan"]);
});

test("a change while a workspace opens leaves the sidebar of the previous one alone", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner);
  const zephyr = await createWorkspace(request, owner, "Zephyr");
  await page.goto(`/login?redirect=/${atlas.slug}`);
  await submitSignInForm(page, owner);
  await expect(page.getByRole("heading", { name: "Atlas", level: 1 })).toBeVisible();
  await expectSidebarWidth(page, 316);

  const answer = await holdAnswer(page, `${apiUrl}/api/v1/workspace-addresses/${zephyr.slug}`);
  await switchTo(page, "Zephyr");
  await answer.answered;
  await page.getByRole("button", { name: "Wider sidebar" }).click();
  answer.release();
  await expect(page.getByRole("heading", { name: "Zephyr", level: 1 })).toBeVisible();
  await expectSidebarWidth(page, 316);

  // A change that is saved later shows that an earlier one would have arrived by now.
  await page.getByRole("button", { name: "Wider sidebar" }).click();
  await expect
    .poll(async () => (await readNavigation(request, owner, zephyr.id)).sidebarWidth)
    .toBe(336);
  expect((await readNavigation(request, owner, atlas.id)).sidebarWidth).toBe(316);
});
