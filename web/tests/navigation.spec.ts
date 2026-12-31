import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { openUserMenu, recordRequests } from "./support/dashboards";
import { administrator } from "./support/environment";
import {
  ENGLISH,
  expectPlace,
  expectSidebarWidth,
  NAVIGATION_LANGUAGES,
  PHONE,
  sidebarEdge,
  smallTargets,
} from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { leaveTab, PROFILE_URL, returnToTab } from "./support/session";
import { signIn, submitSignInForm } from "./support/signIn";
import {
  addMember,
  createUserWithPermission,
  createWorkspace,
  transferOwnership,
} from "./support/workspaces";
import { switchTo } from "./support/workspaceSwitching";

for (const text of NAVIGATION_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("leads through a workspace, back and to the same page after a reload", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const { slug } = await createWorkspace(request, owner, "Atlas");
      const navigation = page.getByRole("navigation", { name: text.staffNavigation });
      const home = { title: "Atlas", breadcrumbs: ["Atlas"], current: text.home };
      const members = {
        title: text.members,
        breadcrumbs: ["Atlas", text.team, text.members],
        current: text.members,
      };
      const settings = {
        title: text.settings,
        breadcrumbs: ["Atlas", text.management, text.settings],
        current: text.settings,
      };
      await page.goto("/login");
      await submitSignInForm(page, owner, text);
      await expect(navigation.getByRole("link")).toHaveText([text.overview]);
      await expectPlace(
        page,
        { title: text.staff, breadcrumbs: [text.staff], current: text.overview },
        text,
      );

      await page.getByRole("main").getByRole("link", { name: "Atlas" }).click();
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
      await expectPlace(page, home, text);
      await navigation.getByRole("link", { name: text.members }).click();
      await expectPlace(page, members, text);
      await navigation.getByRole("link", { name: text.settings, exact: true }).click();
      await expect(page).toHaveURL(`/${slug}/settings`);
      await expectPlace(page, settings, text);

      await page.goBack();
      await expect(page).toHaveURL(`/${slug}/members`);
      await expectPlace(page, members, text);
      await page.goForward();
      await expectPlace(page, settings, text);
      await page.reload();
      await expect(page).toHaveURL(`/${slug}/settings`);
      await expectPlace(page, settings, text);
      await expect(page.getByRole("heading", { name: text.settings, exact: true })).toBeVisible();

      await page
        .getByRole("navigation", { name: text.breadcrumbs })
        .getByRole("link", { name: "Atlas" })
        .click();
      await expect(page).toHaveURL(`/${slug}`);
      await expectPlace(page, home, text);
    });

    test("leads through the groups of administration", async ({ page }) => {
      const navigation = page.getByRole("navigation", { name: text.administration });
      const users = {
        title: text.users,
        breadcrumbs: [text.administrator, text.accessManagement, text.users],
        current: text.users,
      };
      await page.goto("/login");
      await submitSignInForm(page, administrator, text);
      await expect(navigation.getByRole("link")).toHaveText([...text.administrationLinks]);
      for (const [group, links] of Object.entries(text.administrationGroups)) {
        await expect(navigation.getByRole("list", { name: group }).getByRole("link")).toHaveText(
          links,
        );
      }
      const overview = {
        title: text.administrator,
        breadcrumbs: [text.administrator],
        current: text.overview,
      };
      await expectPlace(page, overview, text);

      await navigation.getByRole("link", { name: text.users }).click();
      await expect(page).toHaveURL("/admin/users");
      await expectPlace(page, users, text);
      await page.goBack();
      await expectPlace(page, overview, text);
      await page.goto("/admin/users");
      await expectPlace(page, users, text);
    });

    test("shows a member no settings, not even at their address", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner, "Atlas");
      await addMember(request, workspace, owner, member);
      await page.goto(`/${workspace.slug}/settings`);
      await submitSignInForm(page, member, text);

      await expect(page.getByText(text.settingsNotPermitted)).toBeVisible();
      await expect(page.getByRole("main").getByRole("textbox")).toHaveCount(0);
      await expect(
        page.getByRole("navigation", { name: text.staffNavigation }).getByRole("link"),
      ).toHaveText([
        text.home,
        text.inbox,
        text.myWork,
        text.work,
        text.projects,
        text.timesheets,
        text.analytics,
        text.members,
        text.access,
        text.trash,
      ]);

      await page.goto("/admin/users");
      await expect(page).toHaveURL("/");
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
    });

    test("changes the sidebar with the pointer, the keyboard and single presses", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const { slug } = await createWorkspace(request, owner);
      await page.goto(`/${slug}`);
      await submitSignInForm(page, owner, text);
      // Until the workspace has opened, another sidebar is in its place.
      await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
      const edge = sidebarEdge(page, text);
      await expect(edge).toHaveAttribute("aria-valuenow", "316");

      const box = await edge.boundingBox();
      if (!box) throw new Error("The sidebar has no edge.");
      const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];
      await page.mouse.move(x, y);
      await page.mouse.down();
      await page.mouse.move(x + 30, y);
      await page.mouse.move(x + 60, y);
      await page.mouse.up();
      await page.mouse.move(x + 200, y);
      await expect(edge).toHaveAttribute("aria-valuenow", "376");

      await edge.focus();
      await page.keyboard.press("ArrowRight");
      await expect(edge).toHaveAttribute("aria-valuenow", "396");
      await page.keyboard.press("ArrowLeft");
      await page.keyboard.press("ArrowLeft");
      await expect(edge).toHaveAttribute("aria-valuenow", "356");
      await page.keyboard.press("End");
      await expect(edge).toHaveAttribute("aria-valuenow", "480");
      await page.keyboard.press("ArrowRight");
      await expect(edge).toHaveAttribute("aria-valuenow", "480");
      await page.keyboard.press("Home");
      await expect(edge).toHaveAttribute("aria-valuenow", "200");

      const wider = page.getByRole("button", { name: text.wider });
      await wider.click();
      await wider.click();
      await page.getByRole("button", { name: text.narrower }).click();
      await expect(edge).toHaveAttribute("aria-valuenow", "220");

      const toggle = page.getByRole("button", { name: text.sidebar, exact: true });
      const navigation = page.getByRole("navigation", { name: text.staffNavigation });
      await toggle.click();
      await expect(toggle).toHaveAttribute("aria-expanded", "false");
      await expect(navigation).toBeHidden();
      expect((await page.getByRole("main").boundingBox())?.width).toBe(1280 - 44);
      await page.reload();
      await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
      await expect(navigation).toBeHidden();
      await toggle.press("Enter");
      await expect(navigation).toBeVisible();
      await expect(edge).toHaveAttribute("aria-valuenow", "220");
    });

    test.describe("by touch on a phone", () => {
      test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

      test("reaches the destinations of a workspace", async ({ page, request }) => {
        const owner = await createUser(request, ["user"]);
        const { slug } = await createWorkspace(request, owner, "Atlas");
        const drawer = page.getByRole("dialog", { name: text.staffNavigation });
        const frequent = page.getByRole("navigation", { name: text.frequent });
        await page.goto(`/${slug}`);
        await submitSignInForm(page, owner, text);
        await expect(frequent.getByRole("link")).toHaveText([
          text.home,
          text.inbox,
          text.work,
          text.projects,
        ]);

        await page.getByRole("button", { name: text.menu }).tap();
        await expect(drawer.getByRole("navigation").getByRole("link")).toHaveText([
          text.project,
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
        await drawer.getByRole("link", { name: text.settings, exact: true }).tap();
        await expect(drawer).toBeHidden();
        await expect(page).toHaveURL(`/${slug}/settings`);
        await expectPlace(
          page,
          {
            title: text.settings,
            breadcrumbs: ["Atlas", text.management, text.settings],
            current: null,
          },
          text,
        );

        await frequent.getByRole("link", { name: text.inbox }).tap();
        await expect(page).toHaveURL(`/${slug}/inbox`);
        await page.goBack();
        await expect(page).toHaveURL(`/${slug}/settings`);
      });

      test("reaches every destination of administration", async ({ page }) => {
        await page.goto("/login");
        await submitSignInForm(page, administrator, text);
        const drawer = page.getByRole("dialog", { name: text.administration });
        const frequent = page.getByRole("navigation", { name: text.frequent });
        await expect(frequent.getByRole("link")).toHaveText([...text.frequentAdministration]);

        await page.getByRole("button", { name: text.menu }).tap();
        await expect(drawer.getByRole("navigation").getByRole("link")).toHaveText([
          ...text.administrationLinks,
        ]);
        await drawer.getByRole("link", { name: text.users }).tap();
        await expect(page).toHaveURL("/admin/users");
        await expect(drawer).toBeHidden();
      });
    });

    test("keeps what belongs to the user in one menu", async ({ page, request }) => {
      await page.goto("/login");
      await submitSignInForm(page, await createUser(request, ["user", "admin"]), text);
      await page.getByRole("button", { name: text.staff }).click();
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      const header = page.getByRole("banner");
      const preferences = header.getByRole("button", { name: text.preferences });
      await openUserMenu(page);
      await expect(header.getByRole("paragraph")).toHaveText("Grace Hopper");
      await expect(header.getByRole("button", { name: text.switchToAdministrator })).toBeVisible();

      await preferences.click();
      await expect(page.getByRole("dialog", { name: text.preferences })).toBeVisible();
      await page.keyboard.press("Escape");
      await expect(page.getByRole("dialog")).toHaveCount(0);
      await expect(preferences).toBeFocused();
      await page.keyboard.press("Escape");
      await expect(preferences).toBeHidden();

      await openUserMenu(page);
      await header.getByRole("button", { name: text.signOut }).click();
      await expect(page.getByRole("heading", { name: text.signIn })).toBeVisible();
    });
  });
}

test("keeps a width for each of two workspaces and for administration", async ({
  page,
  context,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  await createWorkspace(request, owner, "Borealis");
  await page.goto(`/${atlas.slug}`);
  await submitSignInForm(page, owner);
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
  const other = await context.newPage();
  await other.goto(`/${atlas.slug}`);
  await switchTo(other, "Borealis");
  await expect(other.getByRole("heading", { name: "Borealis" })).toBeVisible();

  await sidebarEdge(page).press("End");
  await expectSidebarWidth(page, 480);
  await sidebarEdge(other).press("ArrowRight");
  await expectSidebarWidth(other, 336);

  await page.reload();
  await expectSidebarWidth(page, 480);
  await switchTo(page, "Borealis");
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await expectSidebarWidth(page, 336);
  await switchTo(page, "Atlas");
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
  await expectSidebarWidth(page, 480);
  await page.goto("/");
  await expectSidebarWidth(page, 316);
});

test("resizes the sidebar by touch", async ({ browser, request }) => {
  const context = await browser.newContext({
    viewport: { width: 1024, height: 768 },
    hasTouch: true,
  });
  const page = await context.newPage();
  await page.goto("/login");
  await submitSignInForm(page, await createUser(request, ["user"]));
  const box = await sidebarEdge(page).boundingBox();
  if (!box) throw new Error("The sidebar has no edge.");
  const [x, y] = [box.x + box.width / 2, 300];

  const devtools = await context.newCDPSession(page);
  const touch = (type: "touchStart" | "touchMove" | "touchEnd", touchPoints: object[]) =>
    devtools.send("Input.dispatchTouchEvent", { type, touchPoints: touchPoints as never });
  await touch("touchStart", [{ x, y }]);
  await touch("touchMove", [{ x: x + 25, y }]);
  await touch("touchMove", [{ x: x + 50, y }]);
  await touch("touchEnd", []);

  await expectSidebarWidth(page, 366);
  await context.close();
});

test("loads the profile once when a dashboard opens after the sign-in", async ({ page }) => {
  const requests = recordRequests(page, "GET", PROFILE_URL);
  await signIn(page, administrator);
  await expect(page.getByRole("region", { name: "Your profile" })).toContainText("admin");

  // The other request is from the sign-in, which asks for the identities of the user.
  expect(requests).toHaveLength(2);
});

test("folds a group and unfolds it for the page that is in it", async ({ page }) => {
  await signIn(page, administrator);
  const navigation = page.getByRole("navigation", { name: "Administration" });
  const group = navigation.getByRole("button", { name: "Access Management" });
  const users = navigation.getByRole("link", { name: "Users" });
  await expect(users).toBeVisible();

  await group.press("Enter");
  await expect(group).toHaveAttribute("aria-expanded", "false");
  await expect(users).toBeHidden();
  await page.reload();
  await expect(navigation.getByRole("link", { name: "Workspaces" })).toBeVisible();
  await expect(users).toBeHidden();

  await page.goto("/admin/users");
  await expect(users).toHaveAttribute("aria-current", "page");
  await expect(users).toBeVisible();
});

test("offers only the screens that a role permits", async ({ page, request }) => {
  await page.goto("/login");
  await submitSignInForm(page, await createUserWithPermission(request, "settings:read"));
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
});

test("offers the creation of a workspace to those who may", async ({ page, request }) => {
  await page.goto("/login");
  await submitSignInForm(page, await createUserWithPermission(request, "workspaces:create"));
  await page
    .getByRole("navigation", { name: "Staff navigation" })
    .getByRole("link", { name: "Create a workspace" })
    .click();
  await expect(page).toHaveURL("/workspaces/new");
  await expectPlace(
    page,
    {
      title: "Create a workspace",
      breadcrumbs: ["Staff dashboard", "Create a workspace"],
      current: "Create a workspace",
    },
    ENGLISH,
  );
});

test("takes the settings from a former owner who returns to the tab", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const successor = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner, "Atlas");
  await addMember(request, workspace, owner, successor);
  await page.goto(`/${workspace.slug}/settings`);
  await submitSignInForm(page, owner);
  const save = page.getByRole("button", { name: "Save changes" });
  const settings = page
    .getByRole("navigation", { name: "Staff navigation" })
    .getByRole("link", { name: "Settings", exact: true });
  await expect(save).toBeVisible();
  await expect(settings).toBeVisible();

  await leaveTab(page);
  await transferOwnership(request, workspace, owner, successor);
  await returnToTab(page);

  await expect(settings).toHaveCount(0);
  await expect(save).toHaveCount(0);
  await expect(page.getByText(ENGLISH.settingsNotPermitted)).toBeVisible();
});

test("leaves the way out of a workspace that is not available", async ({ page, request }) => {
  await page.goto("/no-such-workspace");
  await submitSignInForm(page, await createUser(request, ["user"]));
  await expect(page.getByRole("heading", { name: "This workspace" })).toBeVisible();
  await expect(
    page.getByRole("navigation", { name: "Staff navigation" }).getByRole("link"),
  ).toHaveText(["Overview"]);

  await page
    .getByRole("navigation", { name: "Breadcrumbs" })
    .getByRole("link", { name: "Staff dashboard" })
    .click();
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
});

test.describe("on a narrow screen", () => {
  test.use({ viewport: PHONE });

  test("keeps the focus in the drawer and returns it", async ({ page }) => {
    await signIn(page, administrator);
    const menu = page.getByRole("button", { name: "Menu" });
    const drawer = page.getByRole("dialog", { name: "Administration" });
    await menu.press("Enter");
    await expect(drawer).toBeVisible();

    const stops = await drawer.locator("a, button").count();
    for (let stop = 0; stop <= stops; stop++) {
      await page.keyboard.press("Tab");
      await expect(drawer.locator(":focus")).toHaveCount(1);
    }
    await page.keyboard.press("Escape");
    await expect(drawer).toBeHidden();
    await expect(menu).toBeFocused();

    await page.keyboard.press("Enter");
    await drawer.getByRole("link", { name: "Users" }).press("Enter");
    await expect(page.getByRole("heading", { name: "Users" })).toBeVisible();
    await expect(drawer).toBeHidden();
    await expect(page.getByRole("main")).toBeFocused();

    // Also for the link to the page that is open already.
    await menu.press("Enter");
    await drawer.getByRole("link", { name: "Users" }).press("Enter");
    await expect(drawer).toBeHidden();
    await expect(menu).toBeFocused();
    await expect(page).toHaveURL("/admin/users");
    await page.getByRole("main").focus();

    await page.keyboard.press("Shift+Tab");
    await menu.press("Enter");
    await page.goBack();
    await expect(page).toHaveURL("/admin");
    await expect(drawer).toBeHidden();
  });

  test("keeps the bottom clear", async ({ page, request }) => {
    const account = await createUser(request, ["admin"]);
    await savePreferences(request, account, { density: "compact", fontSize: "small" });
    await signIn(page, account);
    await expect(page.locator("html")).toHaveCSS("font-size", "15px");
    const frequent = page.getByRole("navigation", { name: "Frequent destinations" });
    await expect(frequent.getByRole("link")).toHaveCount(4);
    const devtools = await page.context().newCDPSession(page);
    await devtools.send("Emulation.setSafeAreaInsetsOverride", { insets: { bottom: 34 } });

    // Both the health summary and the profile contribute to the full scroll height.
    await expect(page.getByRole("main").getByText("Active consumers")).toBeVisible();
    await expect(page.getByRole("region", { name: "Your profile" })).toContainText(account.email);

    await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight));
    const bar = await frequent.boundingBox();
    const main = await page.getByRole("main").boundingBox();
    const link = await frequent.getByRole("link").first().boundingBox();
    if (!bar || !main || !link) throw new Error("Something is not on the page.");
    // Both edges are rounded to whole device pixels.
    expect(main.y + main.height).toBeLessThan(bar.y + 1);
    expect(bar.y + bar.height).toBeCloseTo(PHONE.height, 0);
    expect(link.y + link.height).toBeLessThanOrEqual(PHONE.height - 34);
    await page.screenshot({ path: test.info().outputPath("overview-phone.png") });
  });
});

for (const { device, viewport } of [
  { device: "phone", viewport: PHONE },
  { device: "tablet", viewport: { width: 1024, height: 768 } },
]) {
  test.describe(`by touch on a ${device}`, () => {
    test.use({ viewport, hasTouch: true });

    test("makes every target of the frame large enough for a finger", async ({ page, request }) => {
      const owner = await createUserWithPermission(request, "workspaces:create");
      await savePreferences(request, owner, { density: "compact", fontSize: "small" });
      const { slug } = await createWorkspace(request, owner);
      await page.goto(`/${slug}`);
      await submitSignInForm(page, owner);
      await expect(page.locator("html")).toHaveCSS("font-size", "15px");
      await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
      expect(await smallTargets(page, "header, nav:not([aria-label=Breadcrumbs])")).toEqual([]);

      await openUserMenu(page);
      expect(await smallTargets(page, "header")).toEqual([]);
      for (const name of ["Preferences", "Keyboard shortcuts"]) {
        await page.getByRole("button", { name }).tap();
        await expect(page.getByRole("dialog", { name })).toBeVisible();
        expect(await smallTargets(page, "[role=dialog]")).toEqual([]);
        await page.keyboard.press("Escape");
        await expect(page.getByRole("dialog")).toHaveCount(0);
      }
      await page.keyboard.press("Escape");

      const menu = page.getByRole("button", { name: "Menu" });
      if (device === "phone") {
        await menu.tap();
        await expect(page.getByRole("dialog", { name: "Staff navigation" })).toBeVisible();
        expect(await smallTargets(page, "[role=dialog]")).toEqual([]);
      }
      await page.getByRole("button", { name: "Customize sidebar" }).tap();
      const settings = page.getByRole("dialog", { name: "Customize sidebar" });
      await expect(settings).toBeVisible();
      expect(await smallTargets(page, "[role=dialog]")).toEqual([]);
    });
  });
}

for (const theme of ["light", "dark"] as const) {
  test(`stays readable in the ${theme} theme`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: theme });
    await signIn(page, administrator);
    await page.getByRole("link", { name: "Users" }).click();
    await expect(page.getByRole("heading", { name: "Users" })).toBeVisible();
    await expect(page.getByRole("main").getByRole("listitem").first()).toBeVisible();
    await page.getByRole("button", { name: "Wider sidebar" }).focus();
    await page.keyboard.press("Tab");
    await expect(sidebarEdge(page)).toBeFocused();
    expect(await findFaintParts(page)).toEqual([]);
    await page.getByRole("link", { name: "Workspaces" }).focus();
    expect(await findFaintParts(page)).toEqual([]);
    await page.getByRole("button", { name: "Account:" }).press("Enter");
    expect(await findFaintParts(page)).toEqual([]);

    await page.setViewportSize(PHONE);
    await page.getByRole("button", { name: "Menu" }).press("Enter");
    await expect(page.getByRole("dialog", { name: "Administration" })).toBeVisible();
    expect(await findFaintParts(page, "[role=dialog]")).toEqual([]);
    await page.keyboard.press("Escape");
    await page.getByRole("link", { name: "Sessions" }).focus();
    expect(await findFaintParts(page)).toEqual([]);
  });
}
