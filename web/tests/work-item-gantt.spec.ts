import { expect, test } from "@playwright/test";
import type { APIRequestContext, Browser, CDPSession, Locator, Page } from "@playwright/test";

import { asUser, createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { createKind, deleteKind, linkWorkItems, readKind } from "./support/relationships";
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
    undated: "Without dates",
    march: "March 2026",
    april: "April 2026",
    quarter: "1 Jan 2026 – 31 Mar 2026",
    nextMonth: "Next month",
    nextQuarter: "Next quarter",
    today: "Today",
    weeks: "Weeks",
    total: (count: number) =>
      count === 1 ? "1 work item in this period" : `${count} work items in this period`,
    empty: "No work items in this period.",
    span: (first: string, last: string) => `${first} to ${last}`,
    due: (day: string) => `Due ${day}`,
    starts: (day: string) => `Starts ${day}`,
    change: (key: string) => `Change dates of ${key}`,
    dueDate: "Due date",
    save: "Save dates",
    refused: "The dates of ATL-1 are not changed.",
    forbidden: "You may not change these dates.",
    changed: "Somebody changed the work item in the meantime. You see its present dates.",
    keep: "Keep the present dates",
    oneDependency: (key: string) => `1 dependency of ${key}`,
    contradicted: "The dates contradict this order.",
    contradiction: "1 dependency contradicts the dates",
    dependencies: "Dependencies",
    noLine: "No line",
    oneDrawn: "Dependencies: 1",
    blockedFirst: "The one that reads “Blocked by” comes first",
    saveView: "Save changes",
    list: "List",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    undated: "Tanpa tanggal",
    march: "Maret 2026",
    april: "April 2026",
    quarter: "1 Jan 2026 – 31 Mar 2026",
    nextMonth: "Bulan berikutnya",
    nextQuarter: "Kuartal berikutnya",
    today: "Hari ini",
    weeks: "Minggu",
    total: (count: number) => `${count} item kerja dalam periode ini`,
    empty: "Tidak ada item kerja dalam periode ini.",
    span: (first: string, last: string) => `${first} sampai ${last}`,
    due: (day: string) => `Tenggat ${day}`,
    starts: (day: string) => `Mulai ${day}`,
    change: (key: string) => `Ubah tanggal ${key}`,
    dueDate: "Tenggat",
    save: "Simpan tanggal",
    refused: "Tanggal ATL-1 tidak diubah.",
    forbidden: "Anda tidak boleh mengubah tanggal ini.",
    changed: "Seseorang mengubah item kerja ini sementara itu. Anda melihat tanggal terbarunya.",
    keep: "Pertahankan tanggal sekarang",
    oneDependency: (key: string) => `1 ketergantungan ${key}`,
    contradicted: "Tanggalnya bertentangan dengan urutan ini.",
    contradiction: "1 ketergantungan bertentangan dengan tanggalnya",
    dependencies: "Ketergantungan",
    noLine: "Tanpa garis",
    oneDrawn: "Ketergantungan: 1",
    blockedFirst: "Yang bertuliskan “Blocked by” lebih dahulu",
    saveView: "Simpan perubahan",
    list: "Daftar",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

function chartOf(page: Page): Locator {
  return page.getByRole("region", { name: "Gantt" });
}

/** The bar of a work item, or the sign for its only date, with the dates that it says. */
function barOf(page: Page, title: string, dates = ".*"): Locator {
  const name = new RegExp(`^ATL-\\d+: ${title}, \\w+, ${dates}$`);
  return chartOf(page).getByRole("link", { name });
}

function undatedOf(page: Page, text: Text): Locator {
  return page.getByRole("main").getByRole("region", { name: text.undated });
}

/** The column of a day, or of the week or month that begins on it. */
function columnOf(page: Page, day: string): Locator {
  return chartOf(page).locator(`time[datetime="${day}"]`);
}

async function signInAndOpen(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(path);
}

async function openGantt(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await signInAndOpen(page, user, text, path);
  await expect(chartOf(page)).toHaveAttribute("aria-busy", "false");
}

async function openElsewhere(
  browser: Browser,
  user: Account,
  text: Text,
  path: string,
): Promise<Page> {
  const context = await browser.newContext({ locale: text.locale });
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

/** Takes something with the mouse and leaves it in the column of a day, at the height of `row`. */
async function dragToDay(page: Page, dragged: Locator, day: string, row?: Locator): Promise<void> {
  // The chart scrolls sideways, and both ends of the way have to be in sight.
  await (row ? columnOf(page, day) : dragged).evaluate((element) =>
    element.scrollIntoView({ block: "nearest", inline: "center" }),
  );
  await dragged.scrollIntoViewIfNeeded();
  const from = await boxOf(dragged);
  const start = { x: from.x + from.width / 2, y: from.y + from.height / 2 };
  const column = await boxOf(columnOf(page, day));
  const line = row ? await boxOf(row) : from;
  await page.mouse.move(start.x, start.y);
  await page.mouse.down();
  await page.mouse.move(column.x + column.width / 2, line.y + line.height / 2, { steps: 8 });
  await page.mouse.up();
}

/** The end of a bar with one of its dates, which shows a handle to whoever points at the bar. */
async function endOf(page: Page, title: string, end: "startDate" | "dueDate"): Promise<Locator> {
  await barOf(page, title).hover();
  return chartOf(page)
    .locator("[data-bar]")
    .filter({ has: page.getByRole("link", { name: new RegExp(`: ${title}, `) }) })
    .locator(`[data-end=${end}]`);
}

/** Holds a finger on a bar or on one of its ends until it can be dragged, and leads it over some days. */
async function dragByTouch(
  client: CDPSession,
  page: Page,
  dragged: Locator,
  days: number,
): Promise<void> {
  await dragged.evaluate((element) =>
    element.scrollIntoView({ block: "center", inline: "center" }),
  );
  const box = await boxOf(dragged);
  const start = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  const { width } = await boxOf(columnOf(page, "2026-03-12"));
  const touch = (
    type: "touchStart" | "touchMove" | "touchEnd",
    touchPoints: { x: number; y: number }[],
  ) => client.send("Input.dispatchTouchEvent", { type, touchPoints });
  await touch("touchStart", [start]);
  await expect(page.locator("p.fixed")).toBeVisible();
  for (const part of [0.5, 1]) {
    await touch("touchMove", [{ x: start.x + days * width * part, y: start.y }]);
  }
  await touch("touchEnd", []);
}

/** The ID of the only link of a work item, as somebody finds it who may view both ends. */
async function readLinkId(
  request: APIRequestContext,
  { id }: { id: string },
  actor: Account,
  itemId: string,
): Promise<string> {
  return asUser(request, actor, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/work-item-link-query`;
    const answer = await request.post(url, { headers, data: { itemIds: [itemId] } });
    const [link] = await answer.json();
    return link.id;
  });
}

/** Collects from now on what the live regions of the page say about days of March. */
async function collectAnnouncements(page: Page): Promise<() => Promise<string[]>> {
  const collected = await page.evaluateHandle(() => {
    const texts: string[] = [];
    new MutationObserver((changes) => {
      for (const { target } of changes) {
        const element = target instanceof Element ? target : target.parentElement;
        const said = element?.closest("[role=status]")?.textContent?.trim() ?? "";
        if (said.includes(" Mar 2026") && said !== texts.at(-1)) texts.push(said);
      }
    }).observe(document.body, { subtree: true, childList: true, characterData: true });
    return texts;
  });
  return () => collected.jsonValue();
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("shows what the Calendar changed, and changes dates by drag, by its ends and by keys", async ({
      page,
      browser,
      request,
    }) => {
      // Two browsers follow each other through eight changes.
      test.slow();
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-03-09", dueDate: "2026-03-12" },
        { title: "Book a room" },
        { title: "Pay the deposit", dueDate: "2026-03-20" },
      ]);
      const list = `/${workspace.slug}/lists/${listId}`;
      const gantt = `${list}?view=gantt&gantt=day&date=2026-03-10`;
      await openGantt(page, owner, text, gantt);
      const calendar = await openElsewhere(
        browser,
        owner,
        text,
        `${list}?view=calendar&date=2026-03-10`,
      );
      const calendarDay = (day: string, title: string) =>
        calendar.locator(`[role=gridcell][data-day="${day}"]`).getByRole("link", { name: title });
      await expect(barOf(page, "Pay the deposit", text.due("20 Mar 2026"))).toBeVisible();
      await expect(page.getByText(text.total(2), { exact: true })).toBeVisible();

      await calendar
        .getByRole("button", { name: text.change("ATL-1") })
        .first()
        .click();
      await calendar.getByRole("dialog").getByLabel(text.dueDate).fill("2026-03-13");
      await calendar.getByRole("dialog").getByRole("button", { name: text.save }).click();
      await expect(
        barOf(page, "Print flyers", text.span("9 Mar 2026", "13 Mar 2026")),
      ).toBeVisible();
      await page.reload();
      const flyers = barOf(page, "Print flyers");
      await expect(flyers).toHaveAccessibleName(
        `ATL-1: Print flyers, Pending, ${text.span("9 Mar 2026", "13 Mar 2026")}`,
      );

      // It was taken at its middle, the 11th, so both dates move by five days.
      await dragToDay(page, flyers, "2026-03-16");
      await expect(flyers).toHaveAccessibleName(
        `ATL-1: Print flyers, Pending, ${text.span("14 Mar 2026", "18 Mar 2026")}`,
      );
      await expect(flyers).toBeFocused();
      await expect(calendarDay("2026-03-14", "Print flyers")).toBeVisible();

      await dragToDay(page, await endOf(page, "Print flyers", "dueDate"), "2026-03-24");
      await expect(calendarDay("2026-03-23", "Print flyers")).toBeVisible();
      await dragToDay(page, await endOf(page, "Pay the deposit", "startDate"), "2026-03-17");
      await expect(barOf(page, "Pay the deposit")).toHaveAccessibleName(
        `ATL-3: Pay the deposit, Pending, ${text.span("17 Mar 2026", "20 Mar 2026")}`,
      );

      await dragToDay(
        page,
        undatedOf(page, text).getByRole("link", { name: "Book a room" }),
        "2026-03-05",
        flyers,
      );
      await expect(barOf(page, "Book a room", text.due("5 Mar 2026"))).toBeFocused();
      await expect(calendarDay("2026-03-05", "Book a room")).toBeVisible();

      const { keyboard } = page;
      await keyboard.press("Shift+ArrowRight");
      await keyboard.press("Shift+ArrowRight");
      await keyboard.press("Alt+Shift+ArrowUp");
      await expect(barOf(page, "Book a room", text.span("6 Mar 2026", "7 Mar 2026"))).toBeFocused();
      await keyboard.press("Alt+Shift+ArrowRight");
      await expect(calendarDay("2026-03-06", "Book a room")).toBeVisible();
      await expect(barOf(page, "Book a room", text.span("6 Mar 2026", "8 Mar 2026"))).toBeFocused();

      await expect
        .poll(async () => {
          const { startDate, dueDate } = await readWorkItem(request, workspace, owner, "ATL-2");
          return [startDate, dueDate];
        })
        .toEqual(["2026-03-06", "2026-03-08"]);
      await page.reload();
      await expect(barOf(page, "Book a room", text.span("6 Mar 2026", "8 Mar 2026"))).toBeVisible();
      const printed = await readWorkItem(request, workspace, owner, "ATL-1");
      expect(printed.startDate).toBe("2026-03-14");
    });

    test("draws the order between work items, marks what the dates contradict and names what is not shown", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-03-09", dueDate: "2026-03-12" },
        { title: "Write texts", startDate: "2026-03-02", dueDate: "2026-03-10" },
        { title: "Order paper", dueDate: "2026-02-02" },
        { title: "Hand out", dueDate: "2026-03-16" },
      ]);
      await linkWorkItems(request, workspace, owner, ["ATL-2", "Blocks", "ATL-1"]);
      await linkWorkItems(request, workspace, owner, ["ATL-1", "Depends on", "ATL-3"]);
      const blocks = await readKind(request, workspace, owner, "Blocks");
      const dependsOn = await readKind(request, workspace, owner, "Depends on");
      const view = await createView(request, workspace, owner, {
        listId,
        name: "Plan",
        visibility: "personal",
        layout: "gantt",
        definition: { options: { gantt: { scale: "day" } } },
      });
      const path = `/${workspace.slug}/lists/${listId}?tab=${view.id}&date=2026-03-10`;
      await openGantt(page, owner, text, path);

      const contradicted = chartOf(page).locator("[data-link=contradicted]");
      const plain = chartOf(page).locator("[data-link=plain]");
      await expect(contradicted).toHaveCount(1);
      await expect(plain).toHaveCount(0);
      await expect(page.getByText(text.contradiction, { exact: true })).toBeVisible();
      await expect(barOf(page, "Print flyers")).toHaveAccessibleDescription(
        `Blocked by ATL-2: Write texts (${text.span("2 Mar 2026", "10 Mar 2026")}). ${text.contradicted} ` +
          `Depends on ATL-3: Order paper (${text.due("2 Feb 2026")}).`,
      );
      // The dependencies come in addition, and take no place of what the bar says itself.
      await expect(barOf(page, "Print flyers")).toHaveAccessibleName(
        `ATL-1: Print flyers, Pending, ${text.span("9 Mar 2026", "12 Mar 2026")}`,
      );
      await expect(barOf(page, "Hand out")).toHaveAccessibleName(
        `ATL-4: Hand out, Pending, ${text.due("16 Mar 2026")}`,
      );

      // Somebody else makes room for it and adds another one, and nothing was reloaded.
      await changeWorkItem(request, workspace, owner, "ATL-2", { dueDate: "2026-03-06" });
      await expect(plain).toHaveCount(1);
      await expect(contradicted).toHaveCount(0);
      await expect(page.getByText(text.contradiction, { exact: true })).toHaveCount(0);
      await linkWorkItems(request, workspace, owner, ["ATL-1", "Blocks", "ATL-4"]);
      await expect(plain).toHaveCount(2);

      await page.getByRole("button", { name: new RegExp(`^1 .* ATL-4$`) }).click();
      const list = page.getByRole("dialog");
      await expect(list.getByRole("listitem")).toHaveText([
        `Blocked by ATL-1: Print flyers${text.span("9 Mar 2026", "12 Mar 2026")}`,
      ]);
      await list.getByRole("link", { name: "ATL-1: Print flyers" }).click();
      await expect(page).toHaveURL(/item=ATL-1/);
      await page.keyboard.press("Escape");
      await expect(page).not.toHaveURL(/item=/);

      await page.getByRole("button", { name: text.dependencies, exact: true }).click();
      await page.getByLabel("Blocks / Blocked by").selectOption(text.noLine);
      await expect(page.getByRole("button", { name: text.oneDrawn })).toBeVisible();
      await expect(plain).toHaveCount(0);
      await page.getByLabel("Blocks / Blocked by").selectOption(text.blockedFirst);
      await expect(contradicted).toHaveCount(2);
      await page.getByRole("button", { name: text.saveView }).click();
      await expect(page).not.toHaveURL(/links=/);
      const saved = await readView(request, workspace, owner, view.id);
      expect(saved.definition.options).toEqual({
        gantt: {
          scale: "day",
          links: [
            { kindId: dependsOn.id, first: "inward" },
            { kindId: blocks.id, first: "inward" },
          ],
        },
      });
      await page.reload();
      await expect(contradicted).toHaveCount(2);
    });

    test("groups the rows, goes through the periods and shows an undated work item in its group", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], ({ statuses }) => [
        { title: "Print flyers", dueDate: "2026-03-20", statusId: statuses.Pending },
        { title: "Write texts", startDate: "2026-03-02", statusId: statuses.Waiting },
        { title: "Order paper", dueDate: "2026-03-05", statusId: statuses.Pending },
        { title: "Book a room", statusId: statuses.Waiting },
      ]);
      const path = `/${workspace.slug}/lists/${listId}?view=gantt&gantt=day&date=2026-03-10&group=status`;
      await openGantt(page, owner, text, path);
      const headings = chartOf(page).getByRole("heading", { level: 4 });
      await expect(headings).toHaveText([/^Pending\s*2/, /^Waiting\s*1/]);
      const bars = chartOf(page).locator("[data-bar]").getByRole("link");
      const rows = chartOf(page).getByRole("listitem");
      await expect(rows).toHaveCount(5);
      await expect(bars).toHaveCount(3);
      await expect(rows).toHaveText([
        /^Pending/,
        /^ATL-3\s*Order paper/,
        /^ATL-1\s*Print flyers/,
        /^Waiting/,
        /^ATL-2\s*Write texts/,
      ]);
      await expect(barOf(page, "Write texts", text.starts("2 Mar 2026"))).toBeVisible();

      await page.getByRole("button", { name: text.change("ATL-4") }).click();
      await page.getByRole("dialog").getByLabel(text.dueDate).fill("2026-03-11");
      await page.getByRole("dialog").getByRole("button", { name: text.save }).click();
      await expect(rows.nth(5)).toHaveText(/^ATL-4\s*Book a room/);
      await expect(barOf(page, "Book a room", text.due("11 Mar 2026"))).toBeFocused();
      await expect(undatedOf(page, text).getByRole("link")).toHaveCount(0);

      const heading = page.getByRole("main").getByRole("heading", { level: 3, name: /2026$/ });
      await expect(heading).toHaveText(text.march);
      await page.getByRole("button", { name: text.nextMonth }).click();
      await expect(heading).toHaveText(text.april);
      await expect(page.getByText(text.empty)).toBeVisible();
      await page.goBack();
      await page.goto(path);
      await page.getByRole("radiogroup").getByText(text.weeks, { exact: true }).click();
      await expect(heading).toHaveText(text.quarter);
      await expect(columnOf(page, "2026-03-09")).toHaveText("9");
      await page.getByRole("button", { name: text.nextQuarter }).click();
      await expect(page).toHaveURL(/date=2026-04-01/);
      await page.getByRole("button", { name: text.today, exact: true }).click();
      await expect(page).not.toHaveURL(/date=/);
      await expect(chartOf(page).locator("[data-today]")).toBeInViewport();
    });

    test("keeps the stored dates after a stale change by keys, and goes through the bars with J and K", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-03-10", dueDate: "2026-03-11" },
        { title: "Write texts", dueDate: "2026-03-20" },
      ]);
      // Without the live connection, the page does not learn of the change of somebody else.
      await page.routeWebSocket(/\/api\/v1\/live/, (route) => route.close());
      const path = `/${workspace.slug}/lists/${listId}?view=gantt&gantt=day&date=2026-03-14`;
      await openGantt(page, owner, text, path);
      const { keyboard } = page;
      const flyers = barOf(page, "Print flyers");
      await chartOf(page).press("j");
      await expect(flyers).toBeFocused();
      await keyboard.press("j");
      await expect(barOf(page, "Write texts")).toBeFocused();
      await keyboard.press("k");
      await keyboard.press("Enter");
      await expect(page).toHaveURL(/item=ATL-1/);
      await keyboard.press("Escape");
      await expect(page).not.toHaveURL(/item=/);
      await expect(flyers).toBeFocused();

      await changeWorkItem(request, workspace, owner, "ATL-1", { dueDate: "2026-03-13" });
      await keyboard.press("Shift+ArrowRight");
      const refusal = page.getByRole("alert").filter({ hasText: text.refused });
      await expect(refusal).toContainText(text.changed);
      await expect(flyers).toHaveAccessibleName(
        `ATL-1: Print flyers, Pending, ${text.span("10 Mar 2026", "13 Mar 2026")}`,
      );
      await expect(flyers).toBeFocused();
      const kept = await readWorkItem(request, workspace, owner, "ATL-1");
      expect([kept.startDate, kept.dueDate]).toEqual(["2026-03-10", "2026-03-13"]);

      // Escape takes back what is not saved yet.
      await refusal.getByRole("button", { name: text.keep }).click();
      await expect(flyers).toBeFocused();
      await keyboard.press("Shift+ArrowLeft");
      await keyboard.press("Escape");
      await keyboard.press("Alt+Shift+ArrowLeft");
      await expect
        .poll(async () => {
          const { startDate, dueDate } = await readWorkItem(request, workspace, owner, "ATL-1");
          return [startDate, dueDate];
        })
        .toEqual(["2026-03-10", "2026-03-12"]);

      // A date beyond the chart takes it along.
      await keyboard.press("F2");
      await page.getByRole("dialog").getByLabel(text.dueDate).fill("2026-04-02");
      await keyboard.press("Tab");
      await page.getByRole("dialog").getByRole("button", { name: text.save }).click();
      await expect(barOf(page, "Print flyers")).toBeFocused();
    });

    test("saves the last key press of somebody who leaves at once", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", dueDate: "2026-03-10" },
      ]);
      const readDueDate = async () =>
        (await readWorkItem(request, workspace, owner, "ATL-1")).dueDate;
      const path = `/${workspace.slug}/lists/${listId}?view=gantt&gantt=day&date=2026-03-10`;
      await openGantt(page, owner, text, path);
      const flyers = barOf(page, "Print flyers");

      await flyers.press("Shift+ArrowRight");
      await page.reload();
      await expect(barOf(page, "Print flyers", text.due("11 Mar 2026"))).toBeVisible();

      // No click and no other focus comes before the change of the layout.
      await flyers.press("Shift+ArrowRight");
      await page.getByRole("button", { name: text.list, exact: true }).dispatchEvent("click");
      await expect(chartOf(page)).toHaveCount(0);
      await expect(page.getByText("12 Mar 2026")).toBeVisible();
      await expect.poll(readDueDate).toBe("2026-03-12");

      await page.goto(path);
      await flyers.press("Shift+ArrowRight");
      await page.close({ runBeforeUnload: true });
      await expect.poll(readDueDate).toBe("2026-03-13");
    });

    test("asks before the tab closes while a change waits for the one before", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", dueDate: "2026-03-10" },
      ]);
      await openGantt(
        page,
        owner,
        text,
        `/${workspace.slug}/lists/${listId}?view=gantt&gantt=day&date=2026-03-10`,
      );
      const { promise: released, resolve: release } = Promise.withResolvers<void>();
      const held = page.waitForRequest((sent) => sent.method() === "PATCH");
      await page.route(/\/work-items\/[^/]+$/, async (route) => {
        if (route.request().method() === "PATCH") await released;
        await route.continue();
      });
      const flyers = barOf(page, "Print flyers");
      await flyers.press("Shift+ArrowRight");
      await held;
      await flyers.press("Shift+ArrowRight");
      const question = page.waitForEvent("dialog");
      await page.close({ runBeforeUnload: true });
      expect((await question).type()).toBe("beforeunload");
      await (await question).dismiss();
      release();
      await expect(barOf(page, "Print flyers", text.due("12 Mar 2026"))).toBeVisible();
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).dueDate)
        .toBe("2026-03-12");
    });

    test("leaves no trace of restricted work items and their links", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, member, [
        { permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" },
        { permission: "work_item.view_field", condition: "ASSIGNED_TO_ME", target: "" },
      ]);
      await createWorkplace(request, workspace, owner, [], ({ members }) => {
        const assignees = [members[member.email] ?? ""];
        return [
          { title: "Print flyers", startDate: "2026-03-09", dueDate: "2026-03-12", assignees },
          { title: "Secret merger", startDate: "2026-03-02", dueDate: "2026-03-10" },
          { title: "Book a room", dueDate: "2026-03-20", assignees },
        ];
      });
      await linkWorkItems(request, workspace, owner, ["ATL-2", "Blocks", "ATL-1"]);
      await linkWorkItems(request, workspace, owner, ["ATL-1", "Blocks", "ATL-3"]);
      const secret = await readWorkItem(request, workspace, owner, "ATL-2");
      const room = await readWorkItem(request, workspace, owner, "ATL-3");

      const answers: Promise<string>[] = [];
      page.on("response", (response) => {
        if (response.url().startsWith(`${apiUrl}/api/v1/workspaces`)) {
          answers.push(response.text().catch(() => ""));
        }
      });
      // The list is out of reach for somebody who views only their own work.
      const path = `/${workspace.slug}/work-items?view=gantt&gantt=day&date=2026-03-10`;
      await openGantt(page, member, text, path);
      await expect(chartOf(page).locator("[data-link=plain]")).toHaveCount(1);
      await expect(chartOf(page).locator("[data-link]")).toHaveCount(1);
      await expect(page.getByText(text.total(2), { exact: true })).toBeVisible();
      await expect(chartOf(page).getByRole("listitem")).toHaveText([
        `ATL-1Print flyers1Blocks ATL-3: Book a room (${text.due("20 Mar 2026")}).Print flyers`,
        `ATL-3Book a room1Blocked by ATL-1: Print flyers (${text.span("9 Mar 2026", "12 Mar 2026")}).`,
      ]);
      const undatedTexts = await undatedOf(page, text).innerText();
      expect(undatedTexts).not.toMatch(/ATL/);
      const link = await readLinkId(request, workspace, owner, secret.id);
      const received = (await Promise.all(answers)).join("\n");
      expect(received).toContain(room.id);
      for (const trace of ["Secret merger", "ATL-2", secret.id, link]) {
        expect(received).not.toContain(trace);
      }

      // The other end goes with the access to it, also from the list and the description.
      await changeWorkItem(request, workspace, owner, "ATL-3", { assignees: [] });
      await expect(chartOf(page).getByRole("listitem")).toHaveText([
        "ATL-1Print flyersPrint flyers",
      ]);
      await expect(chartOf(page).locator("[data-link]")).toHaveCount(0);
      await expect(page.getByText(text.total(1), { exact: true })).toBeVisible();
      await expect(barOf(page, "Print flyers")).toHaveAccessibleDescription("");
      await expect(page.getByRole("main")).not.toContainText("Book a room");
    });

    test("says where the keys lead before it is saved, once for a held key", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-03-10", dueDate: "2026-03-11" },
      ]);
      const path = `/${workspace.slug}/lists/${listId}?view=gantt&gantt=day&date=2026-03-14`;
      await openGantt(page, owner, text, path);
      const announced = await collectAnnouncements(page);
      const { keyboard } = page;
      await barOf(page, "Print flyers").focus();
      await keyboard.press("Shift+ArrowRight");
      await expect.poll(announced).toEqual([text.span("11 Mar 2026", "12 Mar 2026")]);
      await keyboard.press("Escape");
      await expect
        .poll(announced)
        .toEqual([
          text.span("11 Mar 2026", "12 Mar 2026"),
          text.span("10 Mar 2026", "11 Mar 2026"),
        ]);

      // The browser repeats a held key.
      await keyboard.down("Shift");
      for (let repeat = 0; repeat < 8; repeat++) await keyboard.down("ArrowRight");
      await keyboard.up("ArrowRight");
      await keyboard.up("Shift");
      const end = text.span("18 Mar 2026", "19 Mar 2026");
      await expect.poll(async () => (await announced()).slice(2)).toEqual([end, `ATL-1: ${end}`]);
      const stored = await readWorkItem(request, workspace, owner, "ATL-1");
      expect([stored.startDate, stored.dueDate]).toEqual(["2026-03-18", "2026-03-19"]);
    });

    test("shows the state of each bar with a sign, however short it is", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Print flyers", startDate: "2026-03-10", dueDate: "2026-03-10" },
        { title: "Write texts", dueDate: "2026-03-20" },
      ]);
      const path = `/${workspace.slug}/lists/${listId}?view=gantt&gantt=month&date=2026-03-14`;
      await openGantt(page, owner, text, path);
      for (const title of ["Print flyers", "Write texts"]) {
        const sign = barOf(page, title).locator("[data-effect=not_started]");
        await expect(sign).toBeVisible();
        expect((await boxOf(sign)).width).toBeGreaterThanOrEqual(12);
      }
    });

    test.describe("by touch on a tablet", () => {
      test.use({ hasTouch: true, isMobile: true, viewport: { width: 1024, height: 768 } });

      test("has targets for a finger that keep apart", async ({ page, request }) => {
        const owner = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        const { listId } = await createWorkplace(request, workspace, owner, [], () => [
          { title: "Print flyers", startDate: "2026-03-10", dueDate: "2026-03-11" },
          { title: "Write texts", startDate: "2026-03-10", dueDate: "2026-03-10" },
          { title: "Pay the deposit", dueDate: "2026-03-20" },
        ]);
        const path = `/${workspace.slug}/lists/${listId}?view=gantt&gantt=month&date=2026-03-10`;
        await openGantt(page, owner, text, path);
        await expect(chartOf(page).locator("[data-bar]")).toHaveCount(3);
        await expectTouchTargets(chartOf(page).locator("[data-bar] a, [data-bar] [data-end]"));
      });
    });

    test.describe("by touch on a phone", () => {
      test.use({ hasTouch: true, isMobile: true, viewport: { width: 390, height: 844 } });

      test("reads dates and links, moves and resizes a bar, and explains a forbidden change", async ({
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
          { title: "Print flyers", startDate: "2026-03-11", dueDate: "2026-03-13" },
          { title: "Write texts", dueDate: "2026-03-12" },
          { title: "Book a room" },
        ]);
        await linkWorkItems(request, workspace, owner, ["ATL-2", "Blocks", "ATL-1"]);
        // Without the live connection, the page does not learn that the member lost a permission.
        await page.routeWebSocket(/\/api\/v1\/live/, (route) => route.close());
        const path = `/${workspace.slug}/lists/${listId}?view=gantt&gantt=day&date=2026-03-12`;
        await openGantt(page, member, text, path);
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
        const rows = chartOf(page).getByRole("listitem");
        await expect(rows.nth(0)).toContainText(text.span("11 Mar 2026", "13 Mar 2026"));
        await expect(rows.nth(1)).toContainText(text.due("12 Mar 2026"));
        await page.getByRole("button", { name: `${text.oneDependency("ATL-1")}.` }).tap();
        const list = page.getByRole("dialog");
        await expect(list).toContainText("Blocked by ATL-2: Write texts");
        await expect(list).toContainText(text.contradicted);
        await page.keyboard.press("Escape");
        await expect(list).toHaveCount(0);

        const client = await context.newCDPSession(page);
        const flyers = barOf(page, "Print flyers");
        await dragByTouch(client, page, flyers, 2);
        await expect(flyers).toHaveAccessibleName(
          `ATL-1: Print flyers, Pending, ${text.span("13 Mar 2026", "15 Mar 2026")}`,
        );
        await dragByTouch(client, page, await endOf(page, "Print flyers", "dueDate"), 1);
        await expect
          .poll(async () => {
            const { startDate, dueDate } = await readWorkItem(request, workspace, owner, "ATL-1");
            return [startDate, dueDate];
          })
          .toEqual(["2026-03-13", "2026-03-16"]);

        await undatedOf(page, text)
          .getByRole("button", { name: text.change("ATL-3") })
          .tap();
        await page.getByRole("dialog").getByLabel(text.dueDate).fill("2026-03-14");
        await page.getByRole("dialog").getByRole("button", { name: text.save }).tap();
        await expect(barOf(page, "Book a room", text.due("14 Mar 2026"))).toBeFocused();

        await changeRole(request, workspace, owner, role.name, {
          permissions: ["work_item.view", "work_item.view_field"],
        });
        await dragByTouch(client, page, flyers, -1);
        const refusal = page.getByRole("alert").filter({ hasText: text.refused });
        await expect(refusal).toContainText(text.forbidden);
        await expect(refusal).toBeInViewport();
        await expect(flyers).toHaveAccessibleName(
          `ATL-1: Print flyers, Pending, ${text.span("13 Mar 2026", "16 Mar 2026")}`,
        );
        await expect(flyers).toBeFocused();
        const kept = await readWorkItem(request, workspace, owner, "ATL-1");
        expect([kept.startDate, kept.dueDate]).toEqual(["2026-03-13", "2026-03-16"]);
        await refusal.getByRole("button", { name: text.keep }).tap();
        await expect(refusal).toHaveCount(0);
      });
    });
  });
}

test("has only the rows near the screen on the page and reaches all of them", async ({
  page,
  request,
}) => {
  // It creates more work items than the others.
  test.slow();
  const [text] = LANGUAGES;
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { listId } = await createWorkplace(request, workspace, owner, [], () => []);
  const titles = Array.from(
    { length: 60 },
    (_, index) => `Task ${String(index + 1).padStart(3, "0")}`,
  );
  await createManyWorkItems(
    request,
    workspace,
    owner,
    titles.map((title) => ({ listId, title, dueDate: "2026-03-12" })),
  );
  const path = `/${workspace.slug}/lists/${listId}?view=gantt&date=2026-03-12&sort=title`;
  await openGantt(page, owner, text, path);
  await expect(page.getByText(text.total(60), { exact: true })).toBeVisible();
  const rows = chartOf(page).getByRole("listitem");
  await expect(rows.first()).toContainText("Task 001");
  await expect(rows.first()).toHaveAttribute("aria-setsize", "60");
  expect(await rows.count()).toBeLessThan(35);
  await barOf(page, "Task 001").focus();

  await chartOf(page).evaluate((chart) => {
    chart.scrollIntoView({ block: "center" });
    chart.scrollTo({ top: chart.scrollHeight });
  });
  await expect(barOf(page, "Task 060")).toBeInViewport();
  // The one with the focus stays, and J goes on from there.
  await expect(barOf(page, "Task 001")).toBeFocused();
  expect(await rows.count()).toBeLessThan(35);
  await page.keyboard.press("j");
  await expect(barOf(page, "Task 002")).toBeFocused();
  await expect(barOf(page, "Task 002")).toBeInViewport();
});

test("says which drawn kind of relationship is gone and lets the user take it out", async ({
  page,
  request,
}) => {
  const [text] = LANGUAGES;
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { listId } = await createWorkplace(request, workspace, owner, [], () => [
    { title: "Print flyers", dueDate: "2026-03-12" },
  ]);
  const kindId = await createKind(request, workspace, owner, "Feeds", "Fed by");
  const view = await createView(request, workspace, owner, {
    listId,
    name: "Plan",
    visibility: "personal",
    layout: "gantt",
    definition: { options: { gantt: { links: [{ kindId, first: "outward" }] } } },
  });
  await deleteKind(request, workspace, owner, kindId);
  const path = `/${workspace.slug}/lists/${listId}?tab=${view.id}&date=2026-03-12`;
  await openGantt(page, owner, text, path);
  await expect(page.getByRole("alert").filter({ hasText: "dependencies" })).toBeVisible();
  await expect(barOf(page, "Print flyers")).toBeVisible();
  await expect(page.getByText("A kind of relationship that was removed")).toBeVisible();
  await page.getByRole("button", { name: "Remove", exact: true }).click();
  await page.getByRole("button", { name: text.saveView }).click();
  await expect(page).not.toHaveURL(/links=/);
  const saved = await readView(request, workspace, owner, view.id);
  expect(saved.problems).toEqual([]);
  expect(saved.definition.options).toEqual({ gantt: { scale: "week", links: [] } });
});
