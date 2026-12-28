import { expect, test } from "@playwright/test";
import type { Browser, Locator, Page } from "@playwright/test";

import type { components } from "../app/generated/api";
import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { openLive } from "./support/boards";
import { apiUrl } from "./support/environment";
import { expectSubscribed, watchLiveLine } from "./support/liveUpdates";
import { createView, readView } from "./support/savedViews";
import { submitSignInForm } from "./support/signIn";
import { expectTouchTargets } from "./support/targets";
import {
  changeWorkItem,
  createManyWorkItems,
  createProject,
  createWorkItem,
  createWorkplace,
  readWorkItem,
} from "./support/workItems";
import { assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

type WorkItem = components["schemas"]["v1WorkItemView"];

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    timeline: "Timeline",
    all: "All work items",
    nobody: "No value",
    undated: "Without dates",
    march: "March 2026",
    april: "April 2026",
    february: "February 2026",
    week: "9 Mar 2026 – 15 Mar 2026",
    quarter: "1 Jan 2026 – 31 Mar 2026",
    nextMonth: "Next month",
    today: "Today",
    scales: { week: "Week", quarter: "Quarter" },
    count: (count: number) => (count === 1 ? "1 work item" : `${count} work items`),
    atLeast: (count: number) => `at least ${count} work items`,
    unknown: "not known yet",
    incomplete: "Not every work item is loaded.",
    shownOf: "Only 50 of 55 work items on these days are shown.",
    more: "Show more work items",
    span: (first: string, last: string) => `${first} to ${last}`,
    due: (day: string) => `Due ${day}`,
    change: (key: string) => `Change dates of ${key}`,
    dueDate: "Due date",
    save: "Save dates",
    refused: "The dates of ATL-1 are not changed.",
    changed: "Somebody changed the work item in the meantime. You see its present dates.",
    keep: "Keep the present dates",
    group: "Group: Assignees",
    groupBy: "Group by",
    priority: "Priority",
    saveView: "Save changes",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    timeline: "Linimasa",
    all: "Semua item kerja",
    nobody: "Tanpa nilai",
    undated: "Tanpa tanggal",
    march: "Maret 2026",
    april: "April 2026",
    february: "Februari 2026",
    week: "9 Mar 2026 – 15 Mar 2026",
    quarter: "1 Jan 2026 – 31 Mar 2026",
    nextMonth: "Bulan berikutnya",
    today: "Hari ini",
    scales: { week: "Minggu", quarter: "Kuartal" },
    count: (count: number) => `${count} item kerja`,
    atLeast: (count: number) => `sedikitnya ${count} item kerja`,
    unknown: "belum diketahui",
    incomplete: "Belum semua item kerja dimuat.",
    shownOf: "Hanya 50 dari 55 item kerja pada hari-hari ini yang ditampilkan.",
    more: "Tampilkan lebih banyak item kerja",
    span: (first: string, last: string) => `${first} sampai ${last}`,
    due: (day: string) => `Tenggat ${day}`,
    change: (key: string) => `Ubah tanggal ${key}`,
    dueDate: "Tenggat",
    save: "Simpan tanggal",
    refused: "Tanggal ATL-1 tidak diubah.",
    changed: "Seseorang mengubah item kerja ini sementara itu. Anda melihat tanggal terbarunya.",
    keep: "Pertahankan tanggal sekarang",
    group: "Grup: Penerima tugas",
    groupBy: "Kelompokkan menurut",
    priority: "Prioritas",
    saveView: "Simpan perubahan",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

/** March 2026 in weeks from Monday, as a screen reader hears them. */
const WEEKS_OF_MARCH = [
  ["1 Mar 2026", "1 Mar 2026"],
  ["2 Mar 2026", "8 Mar 2026"],
  ["9 Mar 2026", "15 Mar 2026"],
  ["16 Mar 2026", "22 Mar 2026"],
  ["23 Mar 2026", "29 Mar 2026"],
  ["30 Mar 2026", "31 Mar 2026"],
] as const;
type Counts = [number, number, number, number, number, number];

function chartOf(page: Page, text: Text): Locator {
  return page.getByRole("region", { name: text.timeline, exact: true });
}

function rowsOf(page: Page, text: Text): Locator {
  return chartOf(page, text).locator("[aria-posinset]");
}

/** The row of a resource, or the one for all work items. */
function rowOf(page: Page, text: Text, name: string): Locator {
  return rowsOf(page, text).filter({ has: page.getByRole("heading", { name, exact: true }) });
}

/** The bar in a row, or the sign for its only date, with the dates that it says. */
function barIn(row: Locator, title: string, dates = ".*"): Locator {
  const name = new RegExp(`^ATL-\\d+: ${title}, Pending, ${dates}$`);
  return row.getByRole("link", { name });
}

/** Expects what a row says about March: how many work items in all of it, and in each of its weeks. */
async function expectMarch(
  page: Page,
  text: Text,
  name: string,
  total: number,
  counts: Counts,
): Promise<void> {
  const row = rowOf(page, text, name);
  await expect(row.getByRole("list").getByRole("listitem")).toHaveText(
    WEEKS_OF_MARCH.map(([first, last], index) => {
      const days = first === last ? first : text.span(first, last);
      const count = counts[index] ?? 0;
      return `${count}${days}: ${text.count(count)}`;
    }),
  );
  await expect(row.getByText(text.count(total), { exact: true })).toBeVisible();
}

function undatedOf(page: Page, text: Text): Locator {
  return page.getByRole("main").getByRole("region", { name: text.undated });
}

function periodOf(page: Page): Locator {
  return page.getByRole("main").getByRole("heading", { level: 3, name: /2026$/ });
}

async function signInAndOpen(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(path);
}

async function openTimeline(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await signInAndOpen(page, user, text, path);
  await expect(chartOf(page, text)).toHaveAttribute("aria-busy", "false");
}

/** Opens the page as somebody else, or in another time zone, in a browser of their own. */
async function openElsewhere(
  browser: Browser,
  user: Account,
  text: Text,
  path: string,
  timezoneId = "Asia/Jakarta",
): Promise<Page> {
  const context = await browser.newContext({ locale: text.locale, timezoneId });
  const page = await context.newPage();
  await signInAndOpen(page, user, text, path);
  return page;
}

async function boxOf(
  target: Locator,
): Promise<{ x: number; y: number; width: number; height: number }> {
  const box = await target.boundingBox();
  if (!box) throw new Error("It is not on the page.");
  return box;
}

/** Where a day of March is in the chart, by the week from the 2nd to the 8th. */
async function findDayInMarch(page: Page, day: number): Promise<{ x: number; width: number }> {
  const week = await boxOf(page.locator('time[datetime="2026-03-02"]'));
  const width = week.width / 7;
  return { x: week.x + (day - 2 + 0.5) * width, width };
}

async function dragTo(page: Page, dragged: Locator, x: number, line: Locator): Promise<void> {
  await dragged.scrollIntoViewIfNeeded();
  const from = await boxOf(dragged);
  const to = await boxOf(line);
  await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(x, to.y + to.height / 2, { steps: 8 });
  await page.mouse.up();
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("shows whose work the Calendar has, counts it, and changes only dates by drag and by keys", async ({
      page,
      browser,
      request,
    }) => {
      // Two browsers follow each other through several changes.
      test.slow();
      const owner = await createUser(request, ["user"], "Olivia Owner");
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, ada);
      const role = await createRole(request, workspace, owner, "Works", [
        "work_item.view",
        "work_item.view_field",
      ]);
      await assignRoles(request, workspace, owner, ada, [role]);
      const { listId, members } = await createWorkplace(
        request,
        workspace,
        owner,
        [],
        ({ members: ids }) => {
          const [adaId = "", ownerId = ""] = [ids[ada.email], ids[owner.email]];
          return [
            {
              title: "Print flyers",
              startDate: "2026-03-09",
              dueDate: "2026-03-12",
              assignees: [adaId, ownerId],
            },
            {
              title: "Write texts",
              startDate: "2026-03-11",
              dueDate: "2026-03-17",
              assignees: [adaId],
            },
            { title: "Pay the deposit", dueDate: "2026-03-20", assignees: [ownerId] },
            { title: "Book a room", assignees: [adaId] },
          ];
        },
      );
      const list = `/${workspace.slug}/lists/${listId}`;
      await openTimeline(page, owner, text, `${list}?view=timeline&date=2026-03-10`);
      const calendar = await openElsewhere(
        browser,
        owner,
        text,
        `${list}?view=calendar&date=2026-03-10`,
      );
      const calendarDay = (day: string, title: string) =>
        calendar.locator(`[role=gridcell][data-day="${day}"]`).getByRole("link", { name: title });

      await expect(chartOf(page, text).getByRole("heading", { level: 4 })).toHaveText([
        text.all,
        "Ada Lovelace",
        "Olivia Owner",
      ]);
      await expectMarch(page, text, text.all, 3, [0, 0, 2, 2, 0, 0]);
      await expectMarch(page, text, "Ada Lovelace", 2, [0, 0, 2, 1, 0, 0]);
      await expectMarch(page, text, "Olivia Owner", 2, [0, 0, 1, 1, 0, 0]);
      await expect(calendarDay("2026-03-09", "Print flyers")).toBeVisible();
      await expect(calendarDay("2026-03-11", "Write texts")).toBeVisible();
      await expect(calendarDay("2026-03-20", "Pay the deposit")).toBeVisible();
      for (const each of [page, calendar]) {
        await expect(undatedOf(each, text).getByRole("link")).toHaveText(["Book a room"]);
      }

      // Both are on the 11th and 12th, so one stands below the other.
      const adasRow = rowOf(page, text, "Ada Lovelace");
      const ownersRow = rowOf(page, text, "Olivia Owner");
      const adasFlyers = barIn(adasRow, "Print flyers");
      const [upper, lower] = [await boxOf(adasFlyers), await boxOf(barIn(adasRow, "Write texts"))];
      expect(lower.y).toBeGreaterThanOrEqual(upper.y + upper.height);

      // Five days later, and dropped in the row of somebody else.
      const { width: dayWidth } = await findDayInMarch(page, 2);
      const from = await boxOf(adasFlyers);
      await dragTo(page, adasFlyers, from.x + from.width / 2 + 5 * dayWidth, ownersRow);
      const moved = text.span("14 Mar 2026", "17 Mar 2026");
      await expect(barIn(adasRow, "Print flyers", moved)).toBeFocused();
      await expect(barIn(ownersRow, "Print flyers", moved)).toBeVisible();
      await expect(calendarDay("2026-03-14", "Print flyers")).toBeVisible();
      await expectMarch(page, text, text.all, 3, [0, 0, 2, 3, 0, 0]);
      await expectMarch(page, text, "Ada Lovelace", 2, [0, 0, 2, 2, 0, 0]);
      await expectMarch(page, text, "Olivia Owner", 2, [0, 0, 1, 2, 0, 0]);

      await page.keyboard.press("Shift+ArrowRight");
      await page.keyboard.press("Alt+Shift+ArrowRight");
      const later = text.span("15 Mar 2026", "19 Mar 2026");
      await expect(barIn(adasRow, "Print flyers", later)).toBeFocused();
      await expect(calendarDay("2026-03-15", "Print flyers")).toBeVisible();

      const { x } = await findDayInMarch(page, 24);
      const room = undatedOf(page, text).getByRole("link", { name: "Book a room" });
      await dragTo(page, room, x, ownersRow);
      await expect(barIn(adasRow, "Book a room", text.due("24 Mar 2026"))).toBeFocused();
      await expect(barIn(ownersRow, "Book a room")).toHaveCount(0);
      await expect(calendarDay("2026-03-24", "Book a room")).toBeVisible();

      await page.reload();
      await expect(barIn(adasRow, "Print flyers", later)).toBeVisible();
      await expect(barIn(ownersRow, "Print flyers", later)).toBeVisible();
      await expectMarch(page, text, "Ada Lovelace", 3, [0, 0, 2, 2, 1, 0]);
      await expectMarch(page, text, text.all, 4, [0, 0, 2, 3, 1, 0]);
      const flyers = await readWorkItem(request, workspace, owner, "ATL-1");
      expect([flyers.startDate, flyers.dueDate]).toEqual(["2026-03-15", "2026-03-19"]);
      expect(flyers.assignees?.map(({ id }) => id).toSorted()).toEqual(
        [members[ada.email], members[owner.email]].toSorted(),
      );

      // Somebody else hands the work over, and nothing was reloaded.
      await changeWorkItem(request, workspace, owner, "ATL-2", {
        assignees: [members[owner.email] ?? ""],
      });
      await expect(barIn(ownersRow, "Write texts")).toBeVisible();
      await expectMarch(page, text, "Ada Lovelace", 2, [0, 0, 1, 1, 1, 0]);
    });

    test("has the same days and numbers on both sides of UTC, and today where the user is", async ({
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"], "Olivia Owner");
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-02-27", dueDate: "2026-03-01" },
        { title: "Book a room", dueDate: "2026-03-08" },
      ]);
      const path = `/${workspace.slug}/lists/${listId}?view=timeline`;
      const march = `${path}&date=2026-03-14`;
      const west = await openElsewhere(browser, owner, text, march, "Pacific/Honolulu");
      const east = await openElsewhere(browser, owner, text, march, "Pacific/Auckland");
      for (const page of [west, east]) {
        await expectMarch(page, text, text.nobody, 2, [1, 1, 0, 0, 0, 0]);
      }

      await barIn(rowOf(west, text, text.nobody), "Book a room").press("Shift+ArrowRight");
      const moved = text.due("9 Mar 2026");
      await expect(barIn(rowOf(east, text, text.nobody), "Book a room", moved)).toBeVisible();
      for (const page of [west, east]) {
        await page.reload();
        await expectMarch(page, text, text.nobody, 2, [1, 0, 1, 0, 0, 0]);
      }
      expect((await readWorkItem(request, workspace, owner, "ATL-2")).dueDate).toBe("2026-03-09");

      // At this moment, it is still February in the west.
      for (const page of [west, east]) {
        await page.goto(path);
        await page.clock.setFixedTime(new Date("2026-03-01T05:00:00Z"));
        await page.reload();
      }
      await expect(periodOf(west)).toHaveText(text.february);
      await expect(barIn(rowsOf(west, text), "Book a room")).toHaveCount(0);
      await expect(barIn(rowsOf(west, text), "Print flyers")).toBeVisible();
      await expect(periodOf(east)).toHaveText(text.march);
      await expect(barIn(rowsOf(east, text), "Book a room")).toBeVisible();
    });

    test("tells nothing of hidden assignees and of projects out of reach", async ({
      page,
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"], "Olivia Owner");
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const vera = await createUser(request, ["user"], "Vera Viewer");
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, ada);
      await addMember(request, workspace, owner, vera);
      const working = await createRole(request, workspace, owner, "Works", [
        "work_item.view",
        "work_item.view_field",
      ]);
      await assignRoles(request, workspace, owner, ada, [working]);
      // Whose work it is, she sees only of her own.
      const reading = await createRole(request, workspace, owner, "Reads", [
        "work_item.view",
        { permission: "work_item.view_field", condition: "ALL", target: "start_date" },
        { permission: "work_item.view_field", condition: "ALL", target: "due_date" },
        { permission: "work_item.view_field", condition: "ASSIGNED_TO_ME", target: "assignees" },
      ]);
      const { projectId, listId, members } = await createWorkplace(
        request,
        workspace,
        owner,
        [],
        () => [],
      );
      await assignRoles(request, workspace, owner, vera, [reading], projectId);
      const boreal = await createProject(request, workspace, owner, "Boreal", "BOR");
      const [adaId = "", veraId = ""] = [members[ada.email], members[vera.email]];
      for (const item of [
        { listId, title: "Print flyers", dueDate: "2026-03-10", assignees: [adaId, veraId] },
        {
          listId,
          title: "Write texts",
          startDate: "2026-03-10",
          dueDate: "2026-03-17",
          assignees: [adaId],
        },
        { listId, title: "Book a room", dueDate: "2026-03-20", assignees: [] },
        { listId: boreal, title: "Secret merger", dueDate: "2026-03-10", assignees: [adaId] },
      ]) {
        await createWorkItem(request, workspace, owner, item);
      }

      const answers: Promise<string>[] = [];
      page.on("response", (response) => {
        if (response.url().startsWith(`${apiUrl}/api/v1/workspaces`)) {
          answers.push(response.text().catch(() => ""));
        }
      });
      const path = `/${workspace.slug}/work-items?view=timeline&date=2026-03-10`;
      await openTimeline(page, vera, text, path);
      await expectMarch(page, text, text.all, 3, [0, 0, 2, 2, 0, 0]);
      await expectMarch(page, text, "Ada Lovelace", 1, [0, 0, 1, 0, 0, 0]);
      await expectMarch(page, text, "Vera Viewer", 1, [0, 0, 1, 0, 0, 0]);
      await expectMarch(page, text, text.nobody, 2, [0, 0, 1, 2, 0, 0]);
      await expect(rowsOf(page, text)).toHaveCount(4);
      const texts = barIn(rowsOf(page, text), "Write texts");
      await expect(texts).toHaveCount(1);
      await expect(barIn(rowOf(page, text, text.nobody), "Write texts")).toBeVisible();
      // Neither the list of a row nor the open work item says whose it is.
      for (const [name, count, keys] of [
        [text.nobody, 2, ["ATL-2", "ATL-3"]],
        ["Ada Lovelace", 1, ["ATL-1"]],
      ] as const) {
        const opener = { name: `${name}: ${text.count(count)}` };
        await rowOf(page, text, name).getByRole("button", opener).click();
        const listed = page.getByRole("dialog").getByRole("listitem");
        await expect(listed).toHaveText(keys.map((key) => new RegExp(`^${key}: `)));
        await page.keyboard.press("Escape");
      }
      const openedAnswer = page.waitForResponse(/\/work-item-addresses\/ATL-2$/);
      await texts.click();
      const panel = page.getByRole("region", { name: /ATL-2/ });
      await expect(panel).toContainText("Write texts");
      await expect(panel).toContainText("10 Mar 2026");
      await expect(panel).not.toContainText("Ada Lovelace");
      const received = (await Promise.all(answers)).join("\n");
      const opened: WorkItem = await (await openedAnswer).json();
      expect(opened.title).toBe("Write texts");
      expect(opened.assignees).toBeUndefined();
      expect(received).toContain("Write texts");
      expect(received).not.toContain("Secret merger");
      expect(received).not.toContain("Boreal");

      const full = await openElsewhere(browser, owner, text, path);
      await expectMarch(full, text, text.all, 4, [0, 0, 3, 2, 0, 0]);
      await expectMarch(full, text, "Ada Lovelace", 3, [0, 0, 3, 1, 0, 0]);
      await expectMarch(full, text, "Vera Viewer", 1, [0, 0, 1, 0, 0, 0]);
      await expectMarch(full, text, text.nobody, 1, [0, 0, 0, 1, 0, 0]);
      await barIn(rowOf(full, text, "Ada Lovelace"), "Write texts").click();
      await expect(full.getByRole("region", { name: /ATL-2/ })).toContainText("Ada Lovelace");
    });

    test("does not replace present dates with a stale edit", async ({ page, request }) => {
      const owner = await createUser(request, ["user"], "Olivia Owner");
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-03-09", dueDate: "2026-03-12" },
      ]);
      // Without the live connection, the page does not learn of the change of somebody else.
      await page.routeWebSocket(/\/api\/v1\/live/, (route) => route.close());
      const path = `/${workspace.slug}/lists/${listId}?view=timeline&date=2026-03-10`;
      await openTimeline(page, owner, text, path);
      await changeWorkItem(request, workspace, owner, "ATL-1", { dueDate: "2026-03-17" });

      const row = rowOf(page, text, text.nobody);
      const flyers = barIn(row, "Print flyers");
      const { x, width } = await boxOf(flyers);
      const { width: dayWidth } = await findDayInMarch(page, 2);
      await dragTo(page, flyers, x + width / 2 + 12 * dayWidth, row);
      const refusal = page.getByRole("alert").filter({ hasText: text.refused });
      await expect(refusal).toContainText(text.changed);
      const present = text.span("9 Mar 2026", "17 Mar 2026");
      await expect(barIn(row, "Print flyers", present)).toBeFocused();
      await expectMarch(page, text, text.nobody, 1, [0, 0, 1, 1, 0, 0]);
      const kept = await readWorkItem(request, workspace, owner, "ATL-1");
      expect([kept.startDate, kept.dueDate]).toEqual(["2026-03-09", "2026-03-17"]);
      await refusal.getByRole("button", { name: text.keep }).click();
      await expect(flyers).toBeFocused();
    });

    test("saves another period and resource in the view, and goes through the periods", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"], "Olivia Owner");
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], ({ priorities }) => [
        { title: "Print flyers", dueDate: "2026-03-10", priorityId: priorities.High },
        { title: "Write texts", startDate: "2026-03-13", dueDate: "2026-04-02" },
      ]);
      const view = await createView(request, workspace, owner, {
        listId,
        name: "Plan",
        visibility: "personal",
        layout: "timeline",
        definition: {},
      });
      const path = `/${workspace.slug}/lists/${listId}?tab=${view.id}`;
      await openTimeline(page, owner, text, `${path}&date=2026-03-10`);
      await expect(periodOf(page)).toHaveText(text.march);
      await page.getByRole("button", { name: text.group }).click();
      await page.getByLabel(text.groupBy).selectOption(text.priority);
      await expect(rowOf(page, text, "High")).toBeVisible();

      await page.getByRole("radiogroup").getByText(text.scales.week, { exact: true }).click();
      await expect(periodOf(page)).toHaveText(text.week);
      await expect(rowOf(page, text, "High").getByRole("list").getByRole("listitem")).toHaveText([
        `09 Mar 2026: ${text.count(0)}`,
        `110 Mar 2026: ${text.count(1)}`,
        `011 Mar 2026: ${text.count(0)}`,
        `012 Mar 2026: ${text.count(0)}`,
        `013 Mar 2026: ${text.count(0)}`,
        `014 Mar 2026: ${text.count(0)}`,
        `015 Mar 2026: ${text.count(0)}`,
      ]);
      await page.getByRole("radiogroup").getByText(text.scales.quarter, { exact: true }).click();
      await expect(periodOf(page)).toHaveText(text.quarter);
      await expect(rowOf(page, text, text.all).getByRole("list").getByRole("listitem")).toHaveText([
        `0${text.span("1 Jan 2026", "31 Jan 2026")}: ${text.count(0)}`,
        `0${text.span("1 Feb 2026", "28 Feb 2026")}: ${text.count(0)}`,
        `2${text.span("1 Mar 2026", "31 Mar 2026")}: ${text.count(2)}`,
      ]);
      await page.getByRole("button", { name: text.saveView }).click();
      await expect(page).not.toHaveURL(/timeline=/);
      const saved = await readView(request, workspace, owner, view.id);
      expect(saved.definition.options).toEqual({ timeline: { scale: "quarter" } });
      expect(saved.definition.groupBy).toBe("priority");

      await page.goto(`${path}&timeline=month&date=2026-03-10`);
      await page.getByRole("button", { name: text.nextMonth }).click();
      await expect(periodOf(page)).toHaveText(text.april);
      await expect(chartOf(page, text).locator("[data-bar]").getByRole("link")).toHaveCount(1);
      await page.getByRole("button", { name: text.today, exact: true }).click();
      await expect(page).not.toHaveURL(/date=/);
      await expect(chartOf(page, text).locator("[data-today]")).toHaveCount(1);
    });

    test("never gives a number as complete while work items are missing", async ({
      page,
      request,
    }) => {
      test.slow();
      const owner = await createUser(request, ["user"], "Olivia Owner");
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => []);
      // The API sends the work items of at most 50 groups at once, and here each day is one.
      const january = Array.from({ length: 31 }, (_, index) => ({ month: "01", day: index + 1 }));
      const february = Array.from({ length: 24 }, (_, index) => ({ month: "02", day: index + 1 }));
      await createManyWorkItems(
        request,
        workspace,
        owner,
        [...january, ...february].map(({ month, day }) => ({
          listId,
          title: `Task ${month}-${day}`,
          dueDate: `2026-${month}-${String(day).padStart(2, "0")}`,
        })),
      );
      const path = `/${workspace.slug}/lists/${listId}?view=timeline&timeline=quarter&group=due_date&date=2026-02-10`;
      await openTimeline(page, owner, text, path);
      const numbers = rowOf(page, text, text.all).getByRole("list").getByRole("listitem");
      const [january1, february1, march1] = [
        text.span("1 Jan 2026", "31 Jan 2026"),
        text.span("1 Feb 2026", "28 Feb 2026"),
        text.span("1 Mar 2026", "31 Mar 2026"),
      ];
      await expect(page.getByText(text.incomplete)).toBeVisible();
      await expect(page.getByText(text.shownOf)).toBeVisible();
      await expect(rowOf(page, text, text.all)).toContainText(text.count(55));
      await expect(numbers).toHaveText([
        `≥ 31${january1}: ${text.atLeast(31)}`,
        `≥ 19${february1}: ${text.atLeast(19)}`,
        `?${march1}: ${text.unknown}`,
      ]);

      const more = page.getByRole("button", { name: text.more, exact: true });
      for (const left of [4, 3, 2, 1]) {
        await more.click();
        await expect(numbers.nth(1)).toHaveText(
          `≥ ${24 - left}${february1}: ${text.atLeast(24 - left)}`,
        );
        await expect(more).toBeFocused();
      }
      // The button goes, and the focus goes on to what came last.
      await more.click();
      await expect(barIn(chartOf(page, text), "Task 02-24")).toBeFocused();
      await chartOf(page, text).evaluate((chart) => chart.scrollTo({ top: 0 }));
      await expect(numbers.nth(1)).toHaveText(`24${february1}: ${text.count(24)}`);
      await expect(page.getByText(text.incomplete)).toHaveCount(0);
      await expect(numbers.nth(0)).toHaveText(`31${january1}: ${text.count(31)}`);
      await expect(numbers.nth(2)).toHaveText(`0${march1}: ${text.count(0)}`);
    });

    test.describe("by touch on a tablet", () => {
      test.use({ hasTouch: true, isMobile: true, viewport: { width: 1024, height: 768 } });

      test("has targets for a finger that keep apart, also for work on neighbouring days", async ({
        page,
        request,
      }) => {
        const owner = await createUser(request, ["user"], "Olivia Owner");
        const workspace = await createWorkspace(request, owner);
        const { listId } = await createWorkplace(request, workspace, owner, [], () => [
          { title: "Draft", startDate: "2026-03-09", dueDate: "2026-03-20" },
          { title: "Review", startDate: "2026-03-21", dueDate: "2026-03-22" },
          { title: "Print", dueDate: "2026-03-23" },
          { title: "Send", dueDate: "2026-03-24" },
        ]);
        const path = `/${workspace.slug}/lists/${listId}?view=timeline&date=2026-03-10`;
        await openTimeline(page, owner, text, path);
        for (const scale of ["month", "quarter"]) {
          await page.goto(`${path}&timeline=${scale}`);
          await expect(chartOf(page, text).locator("[data-bar]")).toHaveCount(4);
          await expectTouchTargets(
            chartOf(page, text).locator("[data-bar] a, [data-bar] [data-end]"),
          );
        }
      });
    });

    test.describe("by touch on a phone", () => {
      test.use({ hasTouch: true, isMobile: true, viewport: { width: 390, height: 844 } });

      test("reads whose work it is, moves a bar and schedules undated work", async ({
        page,
        browser,
        context,
        request,
      }) => {
        const owner = await createUser(request, ["user"], "Olivia Owner");
        const workspace = await createWorkspace(request, owner);
        const { listId } = await createWorkplace(request, workspace, owner, [], ({ members }) => [
          {
            title: "Print flyers",
            startDate: "2026-03-10",
            dueDate: "2026-03-12",
            assignees: [members[owner.email] ?? ""],
          },
          { title: "Book a room", assignees: [] },
        ]);
        const path = `/${workspace.slug}/lists/${listId}?view=timeline&timeline=week&date=2026-03-10`;
        await openTimeline(page, owner, text, path);
        const { page: viewer } = await openLive(browser, owner, path, text);
        const followed = barIn(rowOf(viewer, text, "Olivia Owner"), "Print flyers");
        await expect(followed).toHaveAccessibleName(/10 Mar 2026.*12 Mar 2026$/);
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
        const row = rowOf(page, text, "Olivia Owner");
        await expect(row.getByText(text.count(1), { exact: true })).toBeVisible();
        await expect(row.getByRole("list").getByRole("listitem").nth(1)).toHaveText(
          `110 Mar 2026: ${text.count(1)}`,
        );

        const flyers = barIn(row, "Print flyers");
        await flyers.evaluate((element) => element.scrollIntoView({ block: "center" }));
        const box = await boxOf(flyers);
        const { width } = await boxOf(page.locator('time[datetime="2026-03-11"]'));
        const start = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
        const client = await context.newCDPSession(page);
        const touch = (
          type: "touchStart" | "touchMove" | "touchEnd",
          touchPoints: { x: number; y: number }[],
        ) => client.send("Input.dispatchTouchEvent", { type, touchPoints });
        await touch("touchStart", [start]);
        await expect(page.locator("p.fixed")).toBeVisible();
        await touch("touchMove", [{ x: start.x + width / 2, y: start.y }]);
        await touch("touchMove", [{ x: start.x + 2 * width, y: start.y }]);
        await touch("touchEnd", []);
        const moved = text.span("12 Mar 2026", "14 Mar 2026");
        await expect(barIn(row, "Print flyers", moved)).toBeFocused();
        await expect(followed).toHaveAccessibleName(/12 Mar 2026.*14 Mar 2026$/);
        await expect
          .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).dueDate)
          .toBe("2026-03-14");

        await undatedOf(page, text)
          .getByRole("button", { name: text.change("ATL-2") })
          .tap();
        await page.getByRole("dialog").getByLabel(text.dueDate).fill("2026-03-13");
        await page.getByRole("dialog").getByRole("button", { name: text.save }).tap();
        const nobody = rowOf(page, text, text.nobody);
        await expect(barIn(nobody, "Book a room", text.due("13 Mar 2026"))).toBeFocused();

        // Without a drag, the number of the row leads to the dates.
        await row.getByRole("button", { name: `Olivia Owner: ${text.count(1)}` }).tap();
        const list = page.getByRole("dialog");
        await expect(list.getByRole("listitem")).toHaveText([`ATL-1: Print flyers${moved}`]);
        await list.getByRole("button", { name: text.change("ATL-1") }).tap();
        await page.getByRole("dialog").getByLabel(text.dueDate).fill("2026-03-15");
        await page.getByRole("dialog").getByRole("button", { name: text.save }).tap();
        const longer = text.span("12 Mar 2026", "15 Mar 2026");
        await expect(barIn(row, "Print flyers", longer)).toBeFocused();

        await page.reload();
        await expect(barIn(row, "Print flyers", longer)).toBeVisible();
        await expect(barIn(nobody, "Book a room")).toBeVisible();
        const kept = await readWorkItem(request, workspace, owner, "ATL-1");
        expect([kept.startDate, kept.dueDate]).toEqual(["2026-03-12", "2026-03-15"]);
      });
    });
  });
}

test("shows all work in one row to somebody who may never view the assignees", async ({
  page,
  request,
}) => {
  const [text] = LANGUAGES;
  const owner = await createUser(request, ["user"], "Olivia Owner");
  const vera = await createUser(request, ["user"], "Vera Viewer");
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, vera);
  const role = await createRole(request, workspace, owner, "Reads", [
    "work_item.view",
    { permission: "work_item.view_field", condition: "ALL", target: "due_date" },
  ]);
  await assignRoles(request, workspace, owner, vera, [role]);
  const { listId } = await createWorkplace(request, workspace, owner, [], ({ members }) => [
    { title: "Print flyers", dueDate: "2026-03-10", assignees: [members[owner.email] ?? ""] },
    { title: "Book a room", dueDate: "2026-03-20", assignees: [] },
  ]);
  const path = `/${workspace.slug}/lists/${listId}?view=timeline&date=2026-03-10`;
  await openTimeline(page, vera, text, path);
  await expectMarch(page, text, text.nobody, 2, [0, 0, 1, 1, 0, 0]);
  await expect(rowsOf(page, text)).toHaveCount(2);
  await expect(page.getByRole("alert")).toHaveCount(0);
});

/** Keeps the answers to queries that `isHeld` picks from the page until the returned function is called. */
async function holdQueries(page: Page, isHeld: (body: string) => boolean): Promise<() => void> {
  const { promise: released, resolve: release } = Promise.withResolvers<void>();
  await page.route("**/work-item-query", async (route) => {
    if (isHeld(route.request().postData() ?? "")) await released;
    await route.fallback();
  });
  return release;
}

test("keeps the numbers, an open list and the focus while more work items load", async ({
  page,
  request,
}) => {
  const [text] = LANGUAGES;
  const owner = await createUser(request, ["user"], "Olivia Owner");
  const workspace = await createWorkspace(request, owner);
  const { listId } = await createWorkplace(request, workspace, owner, [], () => []);
  const tasks = Array.from({ length: 25 }, (_, index) => ({
    listId,
    title: `Task ${index + 1}`,
    dueDate: "2026-03-10",
  }));
  await createManyWorkItems(request, workspace, owner, tasks);
  const line = await watchLiveLine(page);
  const path = `/${workspace.slug}/lists/${listId}?view=timeline&date=2026-03-10`;
  await openTimeline(page, owner, text, path);
  await expectSubscribed(line);
  await expectMarch(page, text, text.nobody, 25, [0, 0, 25, 0, 0, 0]);
  const row = rowOf(page, text, text.nobody);
  await row.getByRole("button", { name: `${text.nobody}: ${text.count(25)}` }).click();
  const list = page.getByRole("dialog");
  // The oldest work item gives its place in the first part to the new one, and that has one of the first keys.
  const dates = list.getByRole("button", { name: text.change("ATL-25") });
  await dates.focus();

  const release = await holdQueries(page, (body) => body.includes('"cursor"'));
  await createWorkItem(request, workspace, owner, {
    listId,
    title: "Task 26",
    dueDate: "2026-03-10",
  });
  await expect(chartOf(page, text)).toHaveAttribute("aria-busy", "true");
  const week = row.getByRole("list").getByRole("listitem").nth(2);
  const days = text.span("9 Mar 2026", "15 Mar 2026");
  await expect(week).toHaveText(`≥ 25${days}: ${text.atLeast(25)}`);
  await expect(row.getByText(text.count(26), { exact: true })).toBeVisible();
  await expect(dates).toBeFocused();

  release();
  await expectMarch(page, text, text.nobody, 26, [0, 0, 26, 0, 0, 0]);
  await expect(dates).toBeFocused();
});

test("keeps the button of a row and says no number while another period loads", async ({
  page,
  request,
}) => {
  const [text] = LANGUAGES;
  const owner = await createUser(request, ["user"], "Olivia Owner");
  const workspace = await createWorkspace(request, owner);
  const { listId } = await createWorkplace(request, workspace, owner, [], () => [
    { title: "Print flyers", startDate: "2026-03-30", dueDate: "2026-04-02" },
    { title: "Book a room", dueDate: "2026-04-10" },
  ]);
  const path = `/${workspace.slug}/lists/${listId}?view=timeline&date=2026-03-10`;
  await openTimeline(page, owner, text, path);
  const row = rowOf(page, text, text.nobody);
  await expect(row.getByRole("button", { name: `${text.nobody}: ${text.count(1)}` })).toBeVisible();

  const release = await holdQueries(page, (body) => body.includes("2026-04-30"));
  await page.getByRole("button", { name: text.nextMonth }).click();
  await expect(periodOf(page)).toHaveText(text.april);
  const button = row.getByRole("button", { name: `${text.nobody}: ${text.unknown}` });
  await button.focus();
  const week = row.getByRole("list").getByRole("listitem").first();
  await expect(week).toHaveText(`?${text.span("1 Apr 2026", "5 Apr 2026")}: ${text.unknown}`);

  release();
  const known = row.getByRole("button", { name: `${text.nobody}: ${text.count(2)}` });
  await expect(known).toBeFocused();
});
