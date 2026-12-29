import { expect, test } from "@playwright/test";
import type {
  APIRequestContext,
  Browser,
  BrowserContextOptions,
  Locator,
  Page,
} from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { barOn, dayCell, drag, dragByTouch } from "./support/calendar";
import { runCommand } from "./support/commands";
import { expectDelivered, setFollowing } from "./support/inbox";
import { blockLiveLine } from "./support/liveUpdates";
import { PHONE } from "./support/navigation";
import { openPreferences, savePreferences } from "./support/preferences";
import { createView, viewTabs } from "./support/savedViews";
import { submitSignInForm } from "./support/signIn";
import { expectTouchTargets } from "./support/targets";
import {
  allowTransition,
  changeWorkItem,
  createWorkItem,
  createWorkplace,
  readWorkItem,
} from "./support/workItems";
import { addMemberWith, changeRole } from "./support/workspaceRoles";
import { createWorkspace, removeMember } from "./support/workspaces";

// The clocks in these zones always show the same time, and the first one is a day ahead.
const KIRITIMATI = "Pacific/Kiritimati";
const HONOLULU = "Pacific/Honolulu";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    title: "My Work",
    groups: {
      today: "Today",
      overdue: "Overdue",
      upcoming: "Upcoming",
      noDueDate: "No due date",
      created: "Created by me",
      subscribed: "Subscribed",
      delegated: "Delegated by me",
      completed: "Completed",
    },
    groupNavigation: "Groups of My Work",
    count: (count: number) => (count === 1 ? "1 work item" : `${count} work items`),
    nothingToday: "Nothing assigned to you is due today.",
    layouts: ["List", "Board", "Calendar"],
    undated: "Without dates",
    changeDates: (key: string) => `Change dates of ${key}`,
    due: "Due date",
    saveDates: "Save dates",
    close: "Close",
    refused: "The dates of ATL-1 are not changed.",
    forbidden: "You may not change these dates.",
    saveView: "Save as view",
    viewName: "Name",
    submitView: "Save view",
    viewActions: "Actions for the view Late flyers",
    share: "Share",
    everybody: "Everybody here",
    menu: "Menu",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    title: "Pekerjaan Saya",
    groups: {
      today: "Hari ini",
      overdue: "Terlambat",
      upcoming: "Mendatang",
      noDueDate: "Tanpa tenggat",
      created: "Saya buat",
      subscribed: "Saya ikuti",
      delegated: "Saya delegasikan",
      completed: "Selesai",
    },
    groupNavigation: "Kelompok Pekerjaan Saya",
    count: (count: number) => `${count} item kerja`,
    nothingToday: "Tidak ada tugas Anda yang jatuh tempo hari ini.",
    layouts: ["Daftar", "Papan", "Kalender"],
    undated: "Tanpa tanggal",
    changeDates: (key: string) => `Ubah tanggal ${key}`,
    due: "Tenggat",
    saveDates: "Simpan tanggal",
    close: "Tutup",
    refused: "Tanggal ATL-1 tidak diubah.",
    forbidden: "Anda tidak boleh mengubah tanggal ini.",
    saveView: "Simpan sebagai tampilan",
    viewName: "Nama",
    submitView: "Simpan tampilan",
    viewActions: "Tindakan untuk tampilan Late flyers",
    share: "Bagikan",
    everybody: "Semua orang di sini",
    menu: "Menu",
  },
] as const;
type Text = (typeof LANGUAGES)[number];
type Group = keyof Text["groups"];
const [ENGLISH] = LANGUAGES;

const MEMBER_PERMISSIONS = [
  "folder.view",
  "work_item.view",
  "work_item.view_field",
  "work_item.edit_field",
  "work_item.create",
] as const;

/** The day that many days after the present one in Kiritimati, such as "2026-12-31". */
function dayInKiritimati(days: number): string {
  const then = new Date(Date.now() + days * 24 * 60 * 60 * 1000);
  return new Intl.DateTimeFormat("en-CA", { timeZone: KIRITIMATI }).format(then);
}

/** Ada owns the workspace Atlas. Ben is a member whose preferences say that he is in Kiritimati. */
async function createPeople(request: APIRequestContext) {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const ben = await createUser(request, ["user"], "Ben Carter");
  const workspace = await createWorkspace(request, ada);
  const role = await addMemberWith(request, workspace, ada, ben, [...MEMBER_PERMISSIONS]);
  await savePreferences(request, ben, { timeZone: KIRITIMATI });
  return { ada, ben, workspace, role };
}

/** Opens a page in a browser in Honolulu. */
async function openInHonolulu(
  browser: Browser,
  user: Account,
  path: string,
  text: Text = ENGLISH,
  options: BrowserContextOptions = {},
): Promise<Page> {
  const context = await browser.newContext({
    locale: text.locale,
    timezoneId: HONOLULU,
    ...options,
  });
  const page = await context.newPage();
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  await expect(page).toHaveURL("/");
  await page.goto(path);
  return page;
}

function groupLink(page: Page, group: Group, text: Text = ENGLISH): Locator {
  return page
    .getByRole("navigation", { name: text.groupNavigation })
    .getByRole("link", { name: new RegExp(`^${text.groups[group]}(?=$| \\d)`) });
}

async function expectCount(page: Page, group: Group, count: number, text: Text = ENGLISH) {
  await expect(groupLink(page, group, text)).toHaveAccessibleName(
    `${text.groups[group]} ${text.count(count)}`,
  );
}

/** Expects the open group to have exactly these work items, by the start of each row or card. */
async function expectKeys(page: Page, keys: readonly string[]): Promise<void> {
  const shown = page.getByRole("main").locator("[data-place]");
  await expect
    .poll(async () => {
      const texts = await shown.allTextContents();
      return texts.map((text) => /[A-Z]+-\d+/.exec(text)?.[0]).toSorted();
    })
    .toEqual(keys);
}

async function openGroup(page: Page, group: Group, text: Text = ENGLISH): Promise<void> {
  await groupLink(page, group, text).click();
  await expect(groupLink(page, group, text)).toHaveAttribute("aria-current", "page");
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test("groups the work by the day of the person, not of the browser", async ({
      browser,
      request,
    }) => {
      const { ada, ben, workspace } = await createPeople(request);
      const cem = await createUser(request, ["user"], "Cem Demir");
      await addMemberWith(request, workspace, ada, cem, [...MEMBER_PERMISSIONS]);
      const { listId, statuses, members } = await createWorkplace(
        request,
        workspace,
        ada,
        [],
        ({ members: ids }) => {
          const assignees = [ids[ben.email] ?? ""];
          return [
            { title: "Send the invoice", assignees, dueDate: dayInKiritimati(-1) },
            { title: "Print flyers", assignees, dueDate: dayInKiritimati(0) },
            { title: "Book a room", assignees, dueDate: dayInKiritimati(1) },
            { title: "Read the brief", assignees },
            { title: "Order paper", assignees, dueDate: dayInKiritimati(0) },
          ];
        },
      );
      const toDone = [statuses.Pending, statuses.Done] as const;
      await allowTransition(request, workspace, ada, listId, [...toDone]);
      await changeWorkItem(request, workspace, ada, "ATL-5", {
        statusId: statuses.Done,
        expectedStatusId: statuses.Pending,
      });
      await createWorkItem(request, workspace, ben, { listId, title: "Call the printer" });
      await createWorkItem(request, workspace, ada, { listId, title: "Paint the wall" });
      const followed = await readWorkItem(request, workspace, ben, "ATL-7");
      await setFollowing(request, workspace, ben, followed.id, true);
      await createWorkItem(request, workspace, ada, { listId, title: "Clean the desk" });
      await changeWorkItem(request, workspace, ben, "ATL-8", {
        assignees: [members[cem.email] ?? ""],
      });

      const page = await openInHonolulu(browser, ben, `/${workspace.slug}/my-work`, text);
      await expect(page.getByRole("heading", { level: 1, name: text.title })).toBeVisible();
      const expected = [
        ["today", ["ATL-2"]],
        ["overdue", ["ATL-1"]],
        ["upcoming", ["ATL-3"]],
        ["noDueDate", ["ATL-4"]],
        ["created", ["ATL-6"]],
        ["subscribed", ["ATL-1", "ATL-2", "ATL-3", "ATL-4", "ATL-6", "ATL-7"]],
        ["delegated", ["ATL-8"]],
        ["completed", ["ATL-5"]],
      ] as const;
      await expect(groupLink(page, "today", text)).toHaveAttribute("aria-current", "page");
      for (const [group, keys] of expected) {
        await openGroup(page, group, text);
        await expectKeys(page, keys);
        await expectCount(page, group, keys.length, text);
      }
      // The open group is in the address.
      await page.reload();
      await expect(groupLink(page, "completed", text)).toHaveAttribute("aria-current", "page");
      await expectKeys(page, ["ATL-5"]);
      await page.goBack();
      await expectKeys(page, ["ATL-8"]);

      await changeWorkItem(request, workspace, ada, "ATL-2", { dueDate: "" });
      await openGroup(page, "today", text);
      await expect(page.getByText(text.nothingToday)).toBeVisible();
      await expectCount(page, "today", 0, text);
      await expectCount(page, "noDueDate", 2, text);
    });

    test("plans from Calendar, List and Board, and each work item goes to its group", async ({
      browser,
      request,
    }) => {
      const { ada, ben, workspace } = await createPeople(request);
      await createWorkplace(request, workspace, ada, [], ({ members }) => {
        const assignees = [members[ben.email] ?? ""];
        return [
          { title: "Print flyers", assignees, dueDate: dayInKiritimati(0) },
          { title: "Book a room", assignees },
          { title: "Send the invoice", assignees, dueDate: dayInKiritimati(-1) },
        ];
      });
      const readDueDate = async (key: string) =>
        (await readWorkItem(request, workspace, ben, key)).dueDate;
      const path = `/${workspace.slug}/my-work`;
      const tomorrow = dayInKiritimati(1);
      const nextWeek = dayInKiritimati(7);

      const calendar = `${path}?view=calendar&work=no_due_date&date=${tomorrow}`;
      // A drag needs every week of the month on the screen.
      const viewport = { width: 1280, height: 1400 };
      const page = await openInHonolulu(browser, ben, calendar, text, { viewport });
      for (const layout of text.layouts) {
        await expect(page.getByRole("button", { name: layout, exact: true })).toBeVisible();
      }
      await expect(page.getByRole("button", { name: "Gantt" })).toHaveCount(0);
      await expect(page.getByRole("grid")).toHaveAttribute("aria-busy", "false");
      const undated = page.getByRole("region", { name: text.undated });
      await drag(page, undated.getByRole("link", { name: "Book a room" }), dayCell(page, tomorrow));
      await expectCount(page, "noDueDate", 0, text);
      await expectCount(page, "upcoming", 1, text);
      expect(await readDueDate("ATL-2")).toBe(tomorrow);
      await openGroup(page, "upcoming", text);
      await expect(barOn(page, tomorrow, "Book a room")).toBeVisible();

      // By keyboard, from today to next week.
      await page.goto(`${path}?view=calendar`);
      await barOn(page, dayInKiritimati(0), "Print flyers").press("F2");
      await page.getByRole("dialog").getByLabel(text.due).fill(nextWeek);
      await page.keyboard.press("Enter");
      await expectCount(page, "today", 0, text);
      await expectCount(page, "upcoming", 2, text);
      expect(await readDueDate("ATL-1")).toBe(nextWeek);

      await page.getByRole("button", { name: text.layouts[0], exact: true }).click();
      await openGroup(page, "upcoming", text);
      await expectKeys(page, ["ATL-1", "ATL-2"]);
      const row = page.getByRole("row").filter({ hasText: "ATL-1" });
      await row.getByRole("button", { name: text.due }).press("Enter");
      const editor = page.getByRole("dialog");
      await editor.locator("[name=dueDate]").fill(dayInKiritimati(0));
      await editor.getByRole("button", { name: text.close }).press("Enter");
      await expectCount(page, "upcoming", 1, text);
      await expectCount(page, "today", 1, text);
      // The row stays as long as the focus is in it.
      await expect(row.getByRole("button", { name: text.due })).toBeFocused();
      await groupLink(page, "upcoming", text).focus();
      await expectKeys(page, ["ATL-2"]);

      await openGroup(page, "overdue", text);
      await page.getByRole("button", { name: text.layouts[1], exact: true }).click();
      await page.getByRole("main").getByRole("link", { name: "Send the invoice" }).click();
      await page.locator("[name=dueDate]").fill(dayInKiritimati(0));
      await page.locator("[name=dueDate]").blur();
      await expectCount(page, "overdue", 0, text);
      await expectCount(page, "today", 2, text);
      await page.keyboard.press("Escape");
      await expect(page).not.toHaveURL(/item=/);
      await openGroup(page, "today", text);
      await expectKeys(page, ["ATL-1", "ATL-3"]);
      expect(await readDueDate("ATL-3")).toBe(dayInKiritimati(0));
    });

    test("restores a saved selection, in its workspace and for its owner alone", async ({
      browser,
      request,
    }) => {
      const { ada, ben, workspace } = await createPeople(request);
      await createWorkplace(request, workspace, ada, [], ({ members }) => {
        const assignees = [members[ben.email] ?? "", members[ada.email] ?? ""];
        return [
          { title: "Print flyers", assignees, dueDate: dayInKiritimati(-1) },
          { title: "Book a room", assignees, dueDate: dayInKiritimati(-1) },
        ];
      });
      const borealis = await createWorkspace(request, ada, "Borealis");
      await addMemberWith(request, borealis, ada, ben, [...MEMBER_PERMISSIONS]);
      await createWorkplace(request, borealis, ada, [], ({ members }) => [
        { title: "Order paper", assignees: [members[ada.email] ?? ""] },
        {
          title: "Old flyers",
          assignees: [members[ben.email] ?? ""],
          dueDate: dayInKiritimati(-3),
        },
      ]);

      const path = `/${workspace.slug}/my-work`;
      const page = await openInHonolulu(browser, ben, path, text);
      const main = page.getByRole("main");
      await openGroup(page, "overdue", text);
      await page.getByRole("button", { name: text.layouts[1], exact: true }).click();
      await main.getByRole("searchbox").fill("flyers");
      await main.getByRole("searchbox").press("Enter");
      await expectKeys(page, ["ATL-1"]);
      await page.getByRole("button", { name: text.saveView, exact: true }).click();
      const dialog = page.getByRole("dialog");
      await dialog.getByLabel(text.viewName).fill("Late flyers");
      await expect(dialog.getByText(text.everybody)).toHaveCount(0);
      await dialog.getByRole("button", { name: text.submitView }).click();
      const saved = viewTabs(page).filter({ hasText: "Late flyers" });
      await expect(saved).toHaveAttribute("aria-current", "page");
      await page.getByRole("button", { name: text.viewActions }).click();
      await expect(page.getByRole("menuitem")).not.toHaveCount(0);
      await expect(page.getByRole("menuitem", { name: text.share })).toHaveCount(0);

      // Another visit begins with today, and the saved selection is one step away.
      await page.goto(path);
      await expect(groupLink(page, "today", text)).toHaveAttribute("aria-current", "page");
      await saved.click();
      await expect(groupLink(page, "overdue", text)).toHaveAttribute("aria-current", "page");
      await expect(main.getByRole("searchbox")).toHaveValue("flyers");
      await expectKeys(page, ["ATL-1"]);
      await expect(
        page.getByRole("button", { name: text.layouts[1], exact: true }),
      ).toHaveAttribute("aria-pressed", "true");

      await page.goto(`/${borealis.slug}/my-work?work=overdue`);
      await expectKeys(page, ["ATL-2"]);
      await expect(main.getByRole("link", { name: "Old flyers" })).toBeVisible();
      await expect(viewTabs(page)).toHaveCount(1);
      await expectCount(page, "noDueDate", 0, text);
      await page.context().close();

      const adaPage = await openInHonolulu(browser, ada, path, text);
      // For her, who is in Honolulu, they are due today.
      await expectKeys(adaPage, ["ATL-1", "ATL-2"]);
      await expect(viewTabs(adaPage)).toHaveCount(1);
    });

    test("plans by touch on a phone, and a forbidden change keeps the old date", async ({
      browser,
      request,
    }) => {
      const { ada, ben, workspace, role } = await createPeople(request);
      const tomorrow = dayInKiritimati(1);
      await createWorkplace(request, workspace, ada, [], ({ members }) => {
        const assignees = [members[ben.email] ?? ""];
        return [
          { title: "Print flyers", assignees, dueDate: tomorrow },
          { title: "Book a room", assignees },
        ];
      });
      // High enough for the last week and the list below it.
      const viewport = { width: PHONE.width, height: 844 };
      const phone = { viewport, hasTouch: true, isMobile: true };
      const page = await openInHonolulu(browser, ben, `/${workspace.slug}`, text, phone);
      await page.getByRole("button", { name: text.menu, exact: true }).tap();
      await page.getByRole("dialog").getByRole("link", { name: text.title }).tap();
      await expect(page).toHaveURL(`/${workspace.slug}/my-work`);

      // Without the live connection, the page does not learn that Ben lost a permission.
      await blockLiveLine(page);
      const search = `?view=calendar&date=${tomorrow}`;
      await page.goto(`/${workspace.slug}/my-work${search}&work=no_due_date`);
      await expectCount(page, "noDueDate", 1, text);
      await expectTouchTargets(
        page.getByRole("navigation", { name: text.groupNavigation }).getByRole("link"),
      );
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(PHONE.width);
      await page.getByRole("button", { name: text.changeDates("ATL-2") }).tap();
      await page.getByRole("dialog").getByLabel(text.due).fill(tomorrow);
      await page.getByRole("dialog").getByRole("button", { name: text.saveDates }).tap();
      await expectCount(page, "noDueDate", 0, text);
      await groupLink(page, "upcoming", text).tap();
      await expectCount(page, "upcoming", 2, text);

      await changeRole(request, workspace, ada, role.name, {
        permissions: MEMBER_PERMISSIONS.filter((one) => one !== "work_item.edit_field"),
      });
      await dayCell(page, tomorrow).tap();
      const flyers = page.getByRole("region").getByRole("link", { name: "Print flyers" });
      const elsewhere = page.locator(`[role=gridcell]:not([data-day="${tomorrow}"])`).last();
      await dragByTouch(await page.context().newCDPSession(page), flyers, elsewhere);
      const refusal = page.getByRole("alert").filter({ hasText: text.refused });
      await expect(refusal).toContainText(text.forbidden);
      expect((await readWorkItem(request, workspace, ben, "ATL-1")).dueDate).toBe(tomorrow);
      await expectCount(page, "upcoming", 2, text);
    });
  });
}

for (const text of LANGUAGES) {
  test(`changes dates by touch in List and Board on a phone, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { ada, ben, workspace } = await createPeople(request);
    await createWorkplace(request, workspace, ada, [], ({ members }) => {
      const assignees = [members[ben.email] ?? ""];
      return [
        { title: "Print flyers", assignees, dueDate: dayInKiritimati(0) },
        { title: "Send the invoice", assignees, dueDate: dayInKiritimati(-1) },
      ];
    });
    const readDueDate = async (key: string) =>
      (await readWorkItem(request, workspace, ben, key)).dueDate;
    const phone = { viewport: PHONE, hasTouch: true, isMobile: true };
    const path = `/${workspace.slug}/my-work`;
    const page = await openInHonolulu(browser, ben, path, text, phone);
    const row = page.getByRole("row").filter({ hasText: "ATL-1" });
    await row.getByRole("button", { name: text.due }).tap();
    const editor = page.getByRole("dialog");
    await editor.locator("[name=dueDate]").fill(dayInKiritimati(1));
    await editor.getByRole("button", { name: text.close }).tap();
    await expectCount(page, "today", 0, text);
    await expectCount(page, "upcoming", 1, text);
    expect(await readDueDate("ATL-1")).toBe(dayInKiritimati(1));

    await groupLink(page, "overdue", text).tap();
    await page.getByRole("button", { name: text.layouts[1], exact: true }).tap();
    const card = page.getByRole("main").getByRole("link", { name: "Send the invoice" });
    await expect(card).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(PHONE.width);
    await card.tap();
    await page.locator("[name=dueDate]").fill(dayInKiritimati(0));
    await page.locator("[name=dueDate]").blur();
    await expectCount(page, "overdue", 0, text);
    await expectCount(page, "today", 1, text);
    expect(await readDueDate("ATL-2")).toBe(dayInKiritimati(0));
  });
}

test("the day begins at midnight where the person is, not where the device is", async ({
  browser,
  request,
}) => {
  const { ada, ben, workspace } = await createPeople(request);
  await savePreferences(request, ben, { timeZone: "Asia/Tokyo" });
  const inTokyo = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Tokyo" });
  const today = inTokyo.format(new Date());
  await createWorkplace(request, workspace, ada, [], ({ members }) => [
    { title: "Print flyers", assignees: [members[ben.email] ?? ""], dueDate: today },
  ]);
  // In New York, the next midnight is then 13 or 14 hours away.
  const context = await browser.newContext({ locale: "en-US", timezoneId: "America/New_York" });
  const page = await context.newPage();
  await page.goto("/login");
  await submitSignInForm(page, ben, ENGLISH);
  await expect(page).toHaveURL("/");
  // Without the live connection, only the new day makes the page ask again.
  await blockLiveLine(page);
  await page.clock.install({ time: new Date(`${today}T00:00:00+09:00`).getTime() - 10 * 60_000 });
  await page.goto(`/${workspace.slug}/my-work`);
  await expectKeys(page, ["ATL-1"]);
  await changeWorkItem(request, workspace, ada, "ATL-1", { dueDate: "" });

  await page.clock.fastForward("05:00");
  // The page would have asked by the time that this has its answer.
  await page.evaluate(() => window.useNuxtApp().$api.GET("/api/v1/auth/me"));
  await expectKeys(page, ["ATL-1"]);
  await page.clock.fastForward("07:00");
  await expectKeys(page, []);
  await expectCount(page, "noDueDate", 1);
});

test("the groups follow midnight and the chosen time zone while the page is open", async ({
  browser,
  request,
}) => {
  const { ada, ben, workspace } = await createPeople(request);
  await createWorkplace(request, workspace, ada, [], ({ members }) => {
    const assignees = [members[ben.email] ?? ""];
    return [
      { title: "Print flyers", assignees, dueDate: dayInKiritimati(-1) },
      { title: "Book a room", assignees, dueDate: dayInKiritimati(0) },
    ];
  });
  const page = await openInHonolulu(browser, ben, `/${workspace.slug}/my-work`);
  await expectKeys(page, ["ATL-2"]);
  await expectCount(page, "overdue", 1);

  // In Honolulu, it is still the day before.
  const dialog = await openPreferences(page);
  await dialog.getByLabel("Time zone").selectOption(HONOLULU);
  await page.keyboard.press("Escape");
  await expectKeys(page, ["ATL-1"]);
  await expectCount(page, "overdue", 0);
  await expectCount(page, "upcoming", 1);

  await page.clock.install();
  await page.reload();
  await expectKeys(page, ["ATL-1"]);
  // The API is a day further from now on, as after midnight, and says nothing about it.
  await savePreferences(request, ben, { timeZone: KIRITIMATI });
  await page.clock.fastForward("24:02:00");
  await expectKeys(page, ["ATL-2"]);
  await expectCount(page, "overdue", 1);
  await expectCount(page, "upcoming", 0);
});

test("clearing the inbox leaves the work open", async ({ browser, request }) => {
  const { ada, ben, workspace } = await createPeople(request);
  await createWorkplace(request, workspace, ada, [], ({ members }) => [
    {
      title: "Print flyers",
      assignees: [members[ben.email] ?? ""],
      dueDate: dayInKiritimati(0),
    },
  ]);
  await expectDelivered(request, workspace, ben, 1);
  const page = await openInHonolulu(browser, ben, `/${workspace.slug}/inbox`);
  await page.getByRole("button", { name: "Archive: ATL-1: Print flyers" }).click();
  await expect(page.getByRole("main").getByText(/dealt with everything/)).toBeVisible();

  await page.getByRole("button", { name: "Add My Work to favorites" }).click();
  await runCommand(page, "My Work");
  await expect(page).toHaveURL(`/${workspace.slug}/my-work`);
  await expectKeys(page, ["ATL-1"]);
  await expectCount(page, "completed", 0);
  await expect(
    page.getByRole("list", { name: "Favorites" }).getByRole("link", { name: "My Work" }),
  ).toBeVisible();
  // It opens over the page, as in every list.
  await page.getByRole("main").getByRole("link", { name: "Print flyers" }).click();
  await expect(page).toHaveURL(/my-work\?item=ATL-1$/);
  await expect(page.getByRole("heading", { name: "Print flyers" })).toBeVisible();
});

test("a hidden due date and a lost membership keep what they hide out of My Work", async ({
  browser,
  request,
}) => {
  const { ada, ben, workspace, role } = await createPeople(request);
  await createWorkplace(request, workspace, ada, [], ({ members }) => [
    {
      title: "Print flyers",
      assignees: [members[ben.email] ?? ""],
      dueDate: dayInKiritimati(0),
    },
  ]);
  const dueSoon = { field: "due_date", operator: "is_not_empty" } as const;
  const view = await createView(request, workspace, ben, {
    inMyWork: true,
    name: "Planned",
    visibility: "personal",
    layout: "list",
    definition: { myWork: "today", filter: { condition: dueSoon } },
  });
  const path = `/${workspace.slug}/my-work`;
  const page = await openInHonolulu(browser, ben, `${path}?tab=${view.id}`);
  await expectKeys(page, ["ATL-1"]);

  await changeRole(request, workspace, ada, role.name, {
    permissions: [
      "folder.view",
      "work_item.view",
      { permission: "work_item.view_field", condition: "ALL", target: "assignees" },
    ],
  });
  await expect(page.getByText(/^The work items are not shown, because the filter/)).toBeVisible();
  await expectKeys(page, []);
  await expectCount(page, "today", 0);
  await viewTabs(page).first().click();
  await openGroup(page, "noDueDate");
  await expectKeys(page, ["ATL-1"]);

  await removeMember(request, workspace, ada, ben);
  await expect(
    page.getByRole("heading", { name: "This workspace is not available" }),
  ).toBeVisible();
  await expect(page.getByText("Print flyers")).toHaveCount(0);
});
