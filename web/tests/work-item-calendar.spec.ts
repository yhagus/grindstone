import { expect, test } from "@playwright/test";
import type { Browser, CDPSession, Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { savePreferences } from "./support/preferences";
import { createView, readView } from "./support/savedViews";
import { submitSignInForm } from "./support/signIn";
import { expectTouchTargets } from "./support/targets";
import {
  changeWorkItem,
  createManyWorkItems,
  createWorkplace,
  readWorkItem,
} from "./support/workItems";
import { addMemberWith, changeRole } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    march: "March 2026",
    april: "April 2026",
    week: "9 Mar 2026 – 15 Mar 2026",
    weekScale: "Week",
    next: "Next month",
    previous: "Previous month",
    today: "Today",
    weekdays: ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"],
    fromSunday: ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"],
    undated: "Without dates",
    saturday14: "Saturday, 14 Mar 2026",
    wednesday15: "Wednesday, 15 Apr 2026",
    monday16: "Monday, 16 Mar 2026",
    count: (count: number) => ["no work items", "1 work item"][count] ?? `${count} work items`,
    more: "+2 more",
    change: (key: string) => `Change dates of ${key}`,
    start: "Start date",
    due: "Due date",
    save: "Save dates",
    weekLater: "1 week later",
    grid: "Calendar, March 2026",
    showMore: "Show more work items",
    fromTo: (first: string, last: string) => `${first} to ${last}`,
    clear: "Remove dates",
    refused: "The dates of ATL-1 are not changed.",
    changed: "Somebody changed the work item in the meantime. You see its present dates.",
    forbidden: "You may not change these dates.",
    retry: "Try again",
    keep: "Keep the present dates",
    saveView: "Save changes",
    group: "Group",
    order: "The start date cannot be after the due date.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    march: "Maret 2026",
    april: "April 2026",
    week: "9 Mar 2026 – 15 Mar 2026",
    weekScale: "Minggu",
    next: "Bulan berikutnya",
    previous: "Bulan sebelumnya",
    today: "Hari ini",
    weekdays: ["Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"],
    fromSunday: ["Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"],
    undated: "Tanpa tanggal",
    saturday14: "Sabtu, 14 Mar 2026",
    wednesday15: "Rabu, 15 Apr 2026",
    monday16: "Senin, 16 Mar 2026",
    count: (count: number) => (count === 0 ? "tidak ada item kerja" : `${count} item kerja`),
    more: "+2 lagi",
    change: (key: string) => `Ubah tanggal ${key}`,
    start: "Tanggal mulai",
    due: "Tenggat",
    save: "Simpan tanggal",
    weekLater: "1 minggu lebih lambat",
    grid: "Kalender, Maret 2026",
    showMore: "Tampilkan lebih banyak item kerja",
    fromTo: (first: string, last: string) => `${first} sampai ${last}`,
    clear: "Hapus tanggal",
    refused: "Tanggal ATL-1 tidak diubah.",
    changed: "Seseorang mengubah item kerja ini sementara itu. Anda melihat tanggal terbarunya.",
    forbidden: "Anda tidak boleh mengubah tanggal ini.",
    retry: "Coba lagi",
    keep: "Pertahankan tanggal sekarang",
    saveView: "Simpan perubahan",
    group: "Grup",
    order: "Tanggal mulai tidak boleh setelah tenggat.",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

async function signInAndOpen(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(path);
  await expect(page.getByRole("grid")).toHaveAttribute("aria-busy", "false");
}

/** Opens the page as somebody in a time zone, in a browser of their own. */
async function openIn(
  browser: Browser,
  timezoneId: string,
  user: Account,
  text: Text,
  path: string,
): Promise<Page> {
  const context = await browser.newContext({ locale: text.locale, timezoneId });
  const page = await context.newPage();
  await signInAndOpen(page, user, text, path);
  return page;
}

function dayCell(page: Page, day: string): Locator {
  return page.locator(`[role=gridcell][data-day="${day}"]`);
}

/** The bar of a work item in a week that it begins or goes on in, by the first of its days there. */
function barOn(page: Page, day: string, title: string): Locator {
  return dayCell(page, day).getByRole("link", { name: new RegExp(`^ATL-\\d+: ${title}, `) });
}

/** One of the lists beside the days, by its heading. */
function listOf(page: Page, name: string): Locator {
  return page.getByRole("main").getByRole("region", { name });
}

/** The month or week that the calendar names. */
function periodOf(page: Page): Locator {
  return page.getByRole("main").getByRole("heading", { level: 3, name: /2026$/ });
}

async function centerOf(target: Locator): Promise<{ x: number; y: number }> {
  const box = await target.boundingBox();
  if (!box) throw new Error("It is not on the page.");
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}

async function drag(page: Page, dragged: Locator, target: Locator): Promise<void> {
  await dragged.scrollIntoViewIfNeeded();
  const from = await centerOf(dragged);
  const to = await centerOf(target);
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  await page.mouse.move(to.x, to.y, { steps: 8 });
  await page.mouse.up();
}

/** Holds a finger on `dragged` until it can be dragged, and leads it to `target`. */
async function dragByTouch(client: CDPSession, dragged: Locator, target: Locator): Promise<void> {
  // The notice about the lost live connection can cover what is at the bottom of the screen.
  await dragged.evaluate((element) => element.scrollIntoView({ block: "center" }));
  const from = await centerOf(dragged);
  const to = await centerOf(target);
  const touch = (
    type: "touchStart" | "touchMove" | "touchEnd",
    points: { x: number; y: number }[],
  ) => client.send("Input.dispatchTouchEvent", { type, touchPoints: points });
  await touch("touchStart", [from]);
  await expect(dragged.page().locator("p.fixed")).toBeVisible();
  for (const part of [0.25, 0.5, 0.75, 1]) {
    await touch("touchMove", [
      { x: from.x + (to.x - from.x) * part, y: from.y + (to.y - from.y) * part },
    ]);
  }
  await touch("touchEnd", []);
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("schedules undated work by drag and by control, the same on both sides of UTC", async ({
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers" },
        { title: "Book a room" },
      ]);
      const path = `/${workspace.slug}/lists/${listId}?view=calendar&date=2026-03-14`;
      const west = await openIn(browser, "Pacific/Honolulu", owner, text, path);
      const east = await openIn(browser, "Pacific/Auckland", owner, text, path);
      await expect(listOf(west, text.undated).getByRole("link")).toHaveText([
        "Book a room",
        "Print flyers",
      ]);

      await drag(
        west,
        listOf(west, text.undated).getByRole("link", { name: "Print flyers" }),
        dayCell(west, "2026-03-05"),
      );
      await expect(barOn(west, "2026-03-05", "Print flyers")).toBeFocused();
      await expect(barOn(east, "2026-03-05", "Print flyers")).toBeVisible();
      await expect(listOf(east, text.undated).getByRole("link")).toHaveText(["Book a room"]);

      await east.getByRole("button", { name: text.change("ATL-2") }).click();
      const editor = east.getByRole("dialog");
      await expect(editor.getByLabel(text.due)).toBeFocused();
      await editor.getByLabel(text.start).fill("2026-03-31");
      await editor.getByLabel(text.due).fill("2026-03-30");
      await editor.getByRole("button", { name: text.save }).click();
      await expect(editor.getByText(text.order)).toBeVisible();
      await editor.getByLabel(text.due).fill("2026-04-02");
      await editor.getByRole("button", { name: text.save }).click();
      await expect(barOn(west, "2026-03-31", "Book a room")).toBeVisible();

      // The buttons say what the dates are now, before anything is saved.
      await barOn(east, "2026-03-31", "Book a room").press("F2");
      await editor.getByRole("button", { name: text.weekLater }).click();
      await expect(
        editor.getByRole("status").getByText(text.fromTo("7 Apr 2026", "9 Apr 2026")),
      ).toBeAttached();
      await east.keyboard.press("Escape");
      await expect(editor).toHaveCount(0);

      // A drag of a bar moves both dates and keeps the length.
      await drag(west, barOn(west, "2026-03-31", "Book a room"), dayCell(west, "2026-03-25"));
      await expect(barOn(west, "2026-03-24", "Book a room")).toBeFocused();

      // The other browser shows only what is stored.
      await expect(barOn(east, "2026-03-24", "Book a room")).toBeVisible();

      for (const page of [west, east]) {
        await page.reload();
        await expect(barOn(page, "2026-03-05", "Print flyers")).toBeVisible();
        await expect(barOn(page, "2026-03-24", "Book a room")).toBeVisible();
        for (const [day, count] of [
          ["2026-03-04", 0],
          ["2026-03-05", 1],
          ["2026-03-23", 0],
          ["2026-03-24", 1],
          ["2026-03-26", 1],
          ["2026-03-27", 0],
        ] as const) {
          await expect(dayCell(page, day)).toHaveAccessibleName(
            new RegExp(`, ${text.count(count)}$`),
          );
        }
      }
      const flyers = await readWorkItem(request, workspace, owner, "ATL-1");
      expect([flyers.startDate, flyers.dueDate]).toEqual(["", "2026-03-05"]);
      const room = await readWorkItem(request, workspace, owner, "ATL-2");
      expect([room.startDate, room.dueDate]).toEqual(["2026-03-24", "2026-03-26"]);
    });

    test("keeps the dates after a stale change by keyboard, says why and lets the user try again", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-03-10", dueDate: "2026-03-11" },
      ]);
      const path = `/${workspace.slug}/lists/${listId}?view=calendar&date=2026-03-10`;
      await signInAndOpen(page, owner, text, path);
      const { keyboard } = page;
      await page.getByRole("grid").press("j");
      await expect(barOn(page, "2026-03-10", "Print flyers")).toBeFocused();
      await keyboard.press("F2");
      const editor = page.getByRole("dialog");
      await expect(editor.getByLabel(text.due)).toBeFocused();
      await changeWorkItem(request, workspace, owner, "ATL-1", { dueDate: "2026-03-12" });
      await editor.getByRole("button", { name: text.weekLater }).press("Enter");
      await expect(editor.getByLabel(text.start)).toHaveValue("2026-03-17");
      await editor.getByRole("button", { name: text.save }).press("Enter");

      const refusal = page.getByRole("alert").filter({ hasText: text.refused });
      await expect(refusal).toContainText(text.changed);
      const bar = barOn(page, "2026-03-10", "Print flyers");
      await expect(bar).toBeFocused();
      await expect(bar).toHaveAccessibleDescription(new RegExp(text.changed));
      await expect(dayCell(page, "2026-03-12")).toHaveAccessibleName(
        new RegExp(`, ${text.count(1)}$`),
      );
      const kept = await readWorkItem(request, workspace, owner, "ATL-1");
      expect([kept.startDate, kept.dueDate]).toEqual(["2026-03-10", "2026-03-12"]);

      // The control still has what was refused.
      await keyboard.press("F2");
      await expect(editor.getByLabel(text.start)).toHaveValue("2026-03-17");
      await keyboard.press("Escape");
      await expect(bar).toBeFocused();
      await refusal.getByRole("button", { name: text.retry }).press("Enter");
      await expect(refusal).toHaveCount(0);
      await expect(barOn(page, "2026-03-17", "Print flyers")).toBeFocused();
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).dueDate)
        .toBe("2026-03-18");
    });

    test("moves over the days, opens and clears with the keyboard only", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-03-30", dueDate: "2026-04-02" },
        { title: "Book a room", dueDate: "2026-04-15" },
      ]);
      const path = `/${workspace.slug}/lists/${listId}?view=calendar&date=2026-03-14`;
      await signInAndOpen(page, owner, text, path);
      const { keyboard } = page;
      const heading = periodOf(page);
      await expect(heading).toHaveText(text.march);
      await expect(page.getByRole("grid", { name: text.grid, exact: true })).toBeVisible();
      await expect(barOn(page, "2026-03-30", "Print flyers")).toHaveAccessibleName(
        `ATL-1: Print flyers, Pending, ${text.fromTo("30 Mar 2026", "2 Apr 2026")}`,
      );

      await dayCell(page, "2026-03-14").focus();
      await expect(page.getByRole("grid").locator("[tabindex='0']")).toHaveCount(1);
      for (const [key, day] of [
        ["ArrowRight", "2026-03-15"],
        ["ArrowDown", "2026-03-22"],
        ["Home", "2026-03-16"],
        ["End", "2026-03-22"],
        ["ArrowUp", "2026-03-15"],
        ["PageUp", "2026-02-15"],
        ["PageDown", "2026-03-15"],
      ] as const) {
        await keyboard.press(key);
        await expect(dayCell(page, day)).toBeFocused();
      }
      await keyboard.press("PageDown");
      await expect(heading).toHaveText(text.april);
      await expect(page).toHaveURL(/date=2026-04-15/);
      await expect(dayCell(page, "2026-04-15")).toBeFocused();
      await expect(dayCell(page, "2026-04-15")).toHaveAccessibleName(
        new RegExp(`15 Apr 2026, ${text.count(1)}$`),
      );

      await keyboard.press("Enter");
      const inList = listOf(page, text.wednesday15).getByRole("link", { name: "Book a room" });
      await expect(inList).toBeFocused();
      await keyboard.press("Enter");
      await expect(page).toHaveURL(/item=ATL-2/);
      await keyboard.press("Escape");
      await expect(page).not.toHaveURL(/item=/);
      await expect(inList).toBeFocused();
      await keyboard.press("Escape");
      await expect(dayCell(page, "2026-04-15")).toBeFocused();

      // K goes to the one before, which began in another month.
      await keyboard.press("k");
      await expect(barOn(page, "2026-03-30", "Print flyers")).toBeFocused();
      await keyboard.press("F2");
      await page.getByRole("dialog").getByRole("button", { name: text.clear }).press("Enter");
      await expect(page.getByRole("dialog").getByLabel(text.due)).toBeFocused();
      await expect(page.getByRole("dialog").getByLabel(text.due)).toHaveValue("");
      await keyboard.press("Enter");
      const undated = listOf(page, text.undated).getByRole("link", { name: "Print flyers" });
      await expect(undated).toBeFocused();
      await expect
        .poll(async () => {
          const { startDate, dueDate } = await readWorkItem(request, workspace, owner, "ATL-1");
          return [startDate, dueDate];
        })
        .toEqual(["", ""]);

      // Dates out of sight take the calendar along.
      await keyboard.press("F2");
      await page.getByRole("dialog").getByLabel(text.due).fill("2026-07-01");
      await keyboard.press("Enter");
      await expect(page).toHaveURL(/date=2026-07-01/);
      await expect(barOn(page, "2026-07-01", "Print flyers")).toBeFocused();
    });

    test("shows a border of months, weeks from the preferred day and today where the user is", async ({
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-02-27", dueDate: "2026-03-03" },
      ]);
      const view = await createView(request, workspace, owner, {
        listId,
        name: "Plan",
        visibility: "personal",
        layout: "calendar",
        definition: {},
      });
      const path = `/${workspace.slug}/lists/${listId}?tab=${view.id}`;
      const page = await openIn(
        browser,
        "Pacific/Auckland",
        owner,
        text,
        `${path}&date=2026-03-14`,
      );
      const headings = page.getByRole("columnheader");
      await expect(headings).toHaveText([...text.weekdays]);
      await expect(page.getByRole("button", { name: text.group, exact: true })).toHaveCount(0);
      // The week before March has its first days, and the bar goes on in the next one.
      await expect(barOn(page, "2026-02-27", "Print flyers")).toBeVisible();
      await expect(barOn(page, "2026-03-02", "Print flyers")).toBeVisible();
      await page.getByRole("button", { name: text.previous }).click();
      await expect(barOn(page, "2026-02-27", "Print flyers")).toBeVisible();
      await page.getByRole("button", { name: text.next }).click();
      await expect(periodOf(page)).toHaveText(text.march);

      await dayCell(page, "2026-03-14").click({ position: { x: 5, y: 60 } });
      await page.getByRole("radiogroup").getByText(text.weekScale, { exact: true }).click();
      await expect(periodOf(page)).toHaveText(text.week);
      await expect(page).toHaveURL(/calendar=week/);
      await expect(page.getByRole("gridcell")).toHaveCount(7);
      await page.getByRole("button", { name: text.saveView }).click();
      await expect(page).not.toHaveURL(/calendar=week/);
      const saved = await readView(request, workspace, owner, view.id);
      expect(saved.definition.options).toEqual({ calendar: { scale: "week" } });
      await page.reload();
      await expect(periodOf(page)).toHaveText(text.week);

      await savePreferences(request, owner, { firstWeekday: "sunday" });
      const contexts = [
        ["Pacific/Honolulu", "2026-02-28"],
        ["Pacific/Auckland", "2026-03-01"],
      ] as const;
      for (const [zone, today] of contexts) {
        const context = await browser.newContext({ locale: text.locale, timezoneId: zone });
        const other = await context.newPage();
        await signInAndOpen(other, owner, text, path);
        await expect(other.getByRole("columnheader")).toHaveText([...text.fromSunday]);
        await other.clock.setFixedTime(new Date("2026-03-01T05:00:00Z"));
        await other.reload();
        await expect(other.locator("[role=gridcell][aria-current=date]")).toHaveAttribute(
          "data-day",
          today,
        );
      }
    });

    test("shows what a full day has beyond its bars, and narrows with the search", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const titles = ["Draft", "Review", "Print", "Fold", "Send"];
      const { listId } = await createWorkplace(request, workspace, owner, [], () =>
        titles.map((title) => ({ title, dueDate: "2026-03-14" })),
      );
      const path = `/${workspace.slug}/lists/${listId}?view=calendar&date=2026-03-02&sort=title`;
      await signInAndOpen(page, owner, text, path);
      const day = dayCell(page, "2026-03-14");
      await expect(day.getByRole("link")).toHaveText(["Draft", "Fold", "Print"]);
      await day.getByText(text.more).click();
      const list = listOf(page, text.saturday14);
      await expect(list.getByRole("link")).toHaveText(["Draft", "Fold", "Print", "Review", "Send"]);
      await expect(list.getByRole("link", { name: "Review" })).toBeFocused();

      await page.getByRole("main").getByRole("searchbox").fill("Fold");
      await page.getByRole("main").getByRole("searchbox").press("Enter");
      await expect(day.getByRole("link")).toHaveText(["Fold"]);
      await expect(day.getByText(text.more)).toHaveCount(0);
    });

    test("keeps the focus when the last work items without dates are shown", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => []);
      const titles = Array.from({ length: 60 }, (_, index) => `Task ${index + 101}`);
      await createManyWorkItems(
        request,
        workspace,
        owner,
        titles.map((title) => ({ listId, title })),
      );
      const path = `/${workspace.slug}/lists/${listId}?view=calendar&date=2026-03-14&sort=title`;
      await signInAndOpen(page, owner, text, path);
      const undated = listOf(page, text.undated);
      await expect(undated.getByRole("link")).toHaveCount(50);
      await undated.getByRole("button", { name: text.showMore }).press("Enter");
      await expect(undated.getByRole("link", { name: "Task 151" })).toBeFocused();
      await expect(undated.getByRole("link")).toHaveCount(60);
    });

    test.describe("by touch on a tablet", () => {
      test.use({ hasTouch: true, isMobile: true, viewport: { width: 1024, height: 768 } });

      test("has targets for a finger that keep apart", async ({ page, request }) => {
        const owner = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        const { listId } = await createWorkplace(request, workspace, owner, [], () =>
          ["Draft", "Review", "Print", "Fold", "Send"].map((title) => ({
            title,
            dueDate: "2026-03-14",
          })),
        );
        const path = `/${workspace.slug}/lists/${listId}?view=calendar&date=2026-03-02`;
        await signInAndOpen(page, owner, text, path);
        const day = dayCell(page, "2026-03-14");
        await expect(day.getByRole("link")).toHaveCount(2);
        await expectTouchTargets(day.locator("a, button"));
      });
    });

    test.describe("by touch on a phone", () => {
      test.use({ hasTouch: true, isMobile: true, viewport: { width: 390, height: 844 } });

      test("reads a day as a list, schedules there, and explains a forbidden change", async ({
        page,
        context,
        request,
      }) => {
        const owner = await createUser(request, ["user"]);
        const member = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        const role = await addMemberWith(request, workspace, owner, member, [
          "work_item.view",
          "work_item.view_field",
          "work_item.edit_field",
        ]);
        const { listId } = await createWorkplace(request, workspace, owner, [], () => [
          { title: "Print flyers", startDate: "2026-03-13", dueDate: "2026-03-14" },
          { title: "Book a room" },
        ]);
        // Without the live connection, the page does not learn that the member lost a permission.
        await page.routeWebSocket(/\/api\/v1\/live/, (route) => route.close());
        const path = `/${workspace.slug}/lists/${listId}?view=calendar&date=2026-03-12`;
        await signInAndOpen(page, member, text, path);
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
        await expect(page.getByRole("grid").getByRole("link")).toHaveCount(0);
        await dayCell(page, "2026-03-14").tap();
        const saturday = listOf(page, text.saturday14);
        const flyers = saturday.getByRole("link", { name: "Print flyers" });
        await expect(flyers).toBeVisible();

        await page.getByRole("button", { name: text.change("ATL-2") }).tap();
        await page.getByRole("dialog").getByLabel(text.due).fill("2026-03-16");
        await page.getByRole("dialog").getByRole("button", { name: text.save }).tap();
        const monday = listOf(page, text.monday16);
        await expect(monday.getByRole("link", { name: "Book a room" })).toBeVisible();

        const client = await context.newCDPSession(page);
        await dayCell(page, "2026-03-14").tap();
        await dragByTouch(client, flyers, dayCell(page, "2026-03-16"));
        await expect(monday.getByRole("link")).toHaveText(["Print flyers", "Book a room"]);
        await expect
          .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).startDate)
          .toBe("2026-03-15");

        await changeRole(request, workspace, owner, role.name, {
          permissions: ["work_item.view", "work_item.view_field"],
        });
        const moved = monday.getByRole("link", { name: "Print flyers" });
        await dragByTouch(client, moved, dayCell(page, "2026-03-20"));
        const refusal = page.getByRole("alert").filter({ hasText: text.refused });
        await expect(refusal).toContainText(text.forbidden);
        await expect(refusal).toBeInViewport();
        await expect(
          page.getByRole("region").getByRole("link", { name: "Print flyers" }),
        ).toBeFocused();
        const kept = await readWorkItem(request, workspace, owner, "ATL-1");
        expect([kept.startDate, kept.dueDate]).toEqual(["2026-03-15", "2026-03-16"]);
        await refusal.getByRole("button", { name: text.keep }).tap();
        await expect(refusal).toHaveCount(0);
      });
    });
  });
}

test("follows somebody else without taking the focus from a work item", async ({
  page,
  request,
}) => {
  const [text] = LANGUAGES;
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { listId } = await createWorkplace(request, workspace, owner, [], () => [
    { title: "Print flyers", dueDate: "2026-03-05" },
    { title: "Book a room", dueDate: "2026-03-10" },
  ]);
  const path = `/${workspace.slug}/lists/${listId}?view=calendar&date=2026-03-14`;
  await signInAndOpen(page, owner, text, path);
  await barOn(page, "2026-03-05", "Print flyers").focus();
  await changeWorkItem(request, workspace, owner, "ATL-2", { dueDate: "2026-03-05" });
  await expect(barOn(page, "2026-03-05", "Book a room")).toBeVisible();
  await expect(barOn(page, "2026-03-05", "Print flyers")).toBeFocused();
  // The focus goes along with the work item that it is on.
  await changeWorkItem(request, workspace, owner, "ATL-1", { dueDate: "2026-03-20" });
  await expect(barOn(page, "2026-03-20", "Print flyers")).toBeFocused();
});
