import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import {
  TEST_STATUSES,
  cardOf,
  cardsIn,
  centerOf,
  columnOf,
  dragCard,
  dragOver,
  openLive,
} from "./support/boards";
import { readCache } from "./support/session";
import {
  allowTransition,
  changeWorkItem,
  createLabel,
  createList,
  createWorkItem,
  createWorkplace,
  readWorkItem,
} from "./support/workItems";
import { addMemberWith } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    noValue: "No value",
    items: (count: number) => (count === 1 ? "1 work item" : `${count} work items`),
    move: /^Move ATL/,
    createIn: (column: string) => `Add work item in ${column}`,
    list: "List",
    title: "Title",
    create: "Create work item",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    noValue: "Tanpa nilai",
    items: (count: number) => `${count} item kerja`,
    move: /^Pindahkan ATL/,
    createIn: (column: string) => `Tambah item kerja di ${column}`,
    list: "Daftar",
    title: "Judul",
    create: "Buat item kerja",
  },
] as const;

const ENVIRONMENT = {
  key: "environment",
  name: "Environment",
  type: "select",
  config: {
    options: [
      { name: "Staging", color: "#0091ff" },
      { name: "Production", color: "#e5484d" },
    ],
  },
} as const;

/** Shows every column of these Boards, so that a drag scrolls nothing. */
const WIDE = { viewport: { width: 1920, height: 1000 } };

for (const text of LANGUAGES) {
  test.describe(`in ${text.locale}`, () => {
    test("moves a card by priority, also to no value", async ({ browser, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId, priorities } = await createWorkplace(
        request,
        workspace,
        owner,
        [],
        (choices) => [{ title: "Sign in fails", priorityId: choices.priorities["Low"] }],
      );
      const path = `/${workspace.slug}/lists/${listId}?view=board&group=priority`;
      const { page } = await openLive(browser, owner, path, text, WIDE);

      await dragCard(page, "Sign in fails", "Urgent");
      await expect(cardsIn(page, "Urgent")).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "Low")).toHaveCount(0);
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).priorityId)
        .toBe(priorities["Urgent"]);

      await dragCard(page, "Sign in fails", text.noValue);
      await expect(cardsIn(page, text.noValue)).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "Urgent")).toHaveCount(0);
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).priorityId)
        .toBe("");
    });

    test("moves a card by due date, also to no value", async ({ browser, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Sign in fails", dueDate: "2027-03-05" },
        { title: "Export is slow", dueDate: "2027-04-09" },
      ]);
      const path = `/${workspace.slug}/lists/${listId}?view=board&group=due_date`;
      const { page } = await openLive(browser, owner, path, text, WIDE);

      await dragCard(page, "Sign in fails", "9 Apr 2027");
      await expect(cardsIn(page, "9 Apr 2027")).toHaveText(["Export is slow", "Sign in fails"]);
      // Nothing is due then any more, so the day has no column.
      await expect(columnOf(page, "5 Mar 2027")).toHaveCount(0);
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).dueDate)
        .toBe("2027-04-09");

      await dragCard(page, "Sign in fails", text.noValue);
      await expect(cardsIn(page, text.noValue)).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "9 Apr 2027")).toHaveText(["Export is slow"]);
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).dueDate)
        .toBe("");
    });

    test("swaps the label of the column alone, and takes all away at no value", async ({
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId, projectId } = await createWorkplace(request, workspace, owner, [], () => []);
      const backend = await createLabel(request, workspace, owner, projectId, "Backend");
      const phone = await createLabel(request, workspace, owner, projectId, "Phone");
      const customer = await createLabel(request, workspace, owner, projectId, "Customer");
      await createWorkItem(request, workspace, owner, {
        listId,
        title: "Sign in fails",
        labelIds: [backend, customer],
      });
      await createWorkItem(request, workspace, owner, {
        listId,
        title: "Export is slow",
        labelIds: [phone],
      });
      const path = `/${workspace.slug}/lists/${listId}?view=board&group=labels`;
      const { page } = await openLive(browser, owner, path, text, WIDE);
      await expect(cardsIn(page, "Customer")).toHaveText(["Sign in fails"]);

      const inBackend = columnOf(page, "Backend").getByRole("listitem");
      await dragCard(page, inBackend, "Phone");
      await expect(cardsIn(page, "Phone")).toHaveText(["Export is slow", "Sign in fails"]);
      await expect(cardsIn(page, "Customer")).toHaveText(["Sign in fails"]);
      await expect(columnOf(page, "Backend")).toHaveCount(0);
      await expect
        .poll(async () =>
          (await readWorkItem(request, workspace, owner, "ATL-1")).labelIds?.toSorted(),
        )
        .toEqual([phone, customer].toSorted());

      await dragCard(page, columnOf(page, "Customer").getByRole("listitem"), text.noValue);
      await expect(cardsIn(page, text.noValue)).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "Phone")).toHaveText(["Export is slow"]);
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).labelIds)
        .toEqual([]);
    });

    test("moves a card by a field of the workspace, also to no value", async ({
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId, options } = await createWorkplace(
        request,
        workspace,
        owner,
        [ENVIRONMENT],
        (choices) => [
          { title: "Sign in fails", customFields: { environment: choices.options["Staging"] } },
        ],
      );
      const path = `/${workspace.slug}/lists/${listId}?view=board&group=environment`;
      const { page } = await openLive(browser, owner, path, text, WIDE);

      await dragCard(page, "Sign in fails", "Production");
      await expect(cardsIn(page, "Production")).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "Staging")).toHaveCount(0);
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).customFields)
        .toEqual({ environment: options["Production"] });

      await dragCard(page, "Sign in fails", text.noValue);
      await expect(cardsIn(page, text.noValue)).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "Production")).toHaveCount(0);
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).customFields)
        .toEqual({ environment: null });
    });

    test("creates in a column through the form when the page has several lists", async ({
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { projectId, priorities } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Sign in fails" },
      ]);
      const portalId = await createList(request, workspace, owner, projectId, "Portal");
      const path = `/${workspace.slug}/work-items?view=board&group=priority`;
      const { page } = await openLive(browser, owner, path, text, WIDE);

      await page.getByRole("button", { name: text.createIn("Urgent"), exact: true }).click();
      const dialog = page.getByRole("dialog");
      await dialog.getByLabel(text.list, { exact: true }).selectOption(portalId);
      await dialog.getByRole("textbox", { name: text.title, exact: true }).fill("Export is slow");
      await dialog.getByRole("button", { name: text.create, exact: true }).click();

      await expect(cardsIn(page, "Urgent")).toHaveText(["Export is slow"]);
      const created = await readWorkItem(request, workspace, owner, "ATL-2");
      expect(created.listId).toBe(portalId);
      expect(created.priorityId).toBe(priorities["Urgent"]);
    });

    test("shows a Developer the work assigned to them alone, on the Board of the workspace", async ({
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"], "Olivia Owner");
      const developer = await createUser(request, ["user"], "Devi Developer");
      const workspace = await createWorkspace(request, owner);
      const role = await addMemberWith(request, workspace, owner, developer, [
        { permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" },
        { permission: "work_item.view_field", condition: "ASSIGNED_TO_ME", target: "" },
      ]);
      const { listId, statuses } = await createWorkplace(
        request,
        workspace,
        owner,
        [],
        ({ members }) => [
          { title: "Sign in fails", assignees: [members[developer.email] ?? ""] },
          { title: "Export is slow", assignees: [members[developer.email] ?? ""] },
          { title: "Secret plan", assignees: [members[owner.email] ?? ""] },
          { title: "Secret date" },
        ],
        TEST_STATUSES,
      );
      const testing = [statuses["Pending"], statuses["Ready to Test"]] as [string, string];
      await allowTransition(request, workspace, owner, listId, testing);
      const grant = { role: role.name, condition: "ASSIGNED_TO_ME" } as const;
      await allowTransition(request, workspace, owner, listId, testing, grant);
      await changeWorkItem(request, workspace, owner, "ATL-2", {
        expectedStatusId: testing[0],
        statusId: testing[1],
      });
      const path = `/${workspace.slug}/work-items?view=board`;
      const { page, line } = await openLive(browser, developer, path, text, WIDE);
      // They do not reach the list with its statuses, so the columns are those of their own work.
      await expect(page.locator("[data-column]").getByRole("heading")).toHaveText([
        `Pending1${text.items(1)}`,
        `Ready to Test1${text.items(1)}`,
      ]);
      await expect(cardsIn(page, "Pending")).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "Ready to Test")).toHaveText(["Export is slow"]);
      await expect(page.getByRole("button", { name: text.move })).toHaveCount(1);

      await dragCard(page, "Sign in fails", "Ready to Test");
      await expect(cardsIn(page, "Ready to Test")).toHaveText(["Export is slow", "Sign in fails"]);
      await expect
        .poll(async () => (await readWorkItem(request, workspace, owner, "ATL-1")).status.name)
        .toBe("Ready to Test");

      const { id: privateId } = await readWorkItem(request, workspace, owner, "ATL-3");
      await changeWorkItem(request, workspace, owner, "ATL-3", { title: "Secret merger" });
      // This change comes later, so that of the other work item would have arrived too.
      await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });
      await expect(page.getByRole("main").locator("[data-item-id]")).toHaveText([
        "Export is slow",
        "Sign in is slow",
      ]);
      await expect(page.getByText(/Secret|ATL-3|ATL-4/)).toHaveCount(0);
      expect(await readCache(page)).not.toContain("Secret");
      expect(line.received.join("\n")).not.toContain(privateId);
    });
  });
}

test("ends a drag with Escape, without a change and without opening the card", async ({
  browser,
  request,
}) => {
  const [text] = LANGUAGES;
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { listId } = await createWorkplace(request, workspace, owner, [], () => [
    { title: "Sign in fails", dueDate: "2027-03-05" },
  ]);
  const path = `/${workspace.slug}/lists/${listId}?view=board&group=due_date`;
  const { page } = await openLive(browser, owner, path, text, WIDE);
  const changes: string[] = [];
  page.on("request", (sent) => {
    if (sent.method() === "PATCH") changes.push(sent.url());
  });

  await dragOver(page, "Sign in fails", text.noValue);
  await expect(columnOf(page, text.noValue)).toHaveAttribute("data-over", "true");
  await page.keyboard.press("Escape");
  await expect(page.locator("[data-drop]")).toHaveCount(0);
  // Where the press began, its end would be a click on the card.
  const { x, y } = await centerOf(cardOf(page, "Sign in fails"));
  await page.mouse.move(x, y);
  await page.mouse.up();

  await expect(cardsIn(page, "5 Mar 2027")).toHaveText(["Sign in fails"]);
  await expect(page).toHaveURL(path);
  expect(changes).toEqual([]);
  // The next one works again.
  await dragCard(page, "Sign in fails", text.noValue);
  await expect(cardsIn(page, text.noValue)).toHaveText(["Sign in fails"]);
  expect(changes).toHaveLength(1);
});
