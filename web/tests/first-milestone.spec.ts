import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { asUser, createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { TEST_STATUSES, cardOf, cardsIn, columnOf, dragCard, openLive } from "./support/boards";
import { apiUrl } from "./support/environment";
import { createFolder, moveNode } from "./support/savedViews";
import { readCache } from "./support/session";
import {
  allowTransition,
  changeWorkItem,
  createList,
  createWorkItem,
  createWorkplace,
  readWorkItem,
} from "./support/workItems";
import { assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    createIn: "Add work item in Pending",
    denied: "ATL-1 stays in Pending. You may not move it to In Progress.",
    move: /^Move ATL/,
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    createIn: "Tambah item kerja di Pending",
    denied: "ATL-1 tetap di Pending. Anda tidak boleh memindahkannya ke In Progress.",
    move: /^Pindahkan ATL/,
  },
] as const;

type Workspace = Awaited<ReturnType<typeof createWorkspace>>;

/** What the API answers when the user asks for the work item by its key. */
async function askForWorkItem(
  request: APIRequestContext,
  { id }: Workspace,
  user: Account,
  key: string,
): Promise<number> {
  const url = `${apiUrl}/api/v1/workspaces/${id}/work-item-addresses/${key}`;
  return asUser(request, user, async (headers) => (await request.get(url, { headers })).status());
}

for (const text of LANGUAGES) {
  test(`delivers on a live Board within the rights of everybody, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    test.setTimeout(120_000);
    const owner = await createUser(request, ["user"], "Olivia Owner");
    const manager = await createUser(request, ["user"], "Mira Manager");
    const developer = await createUser(request, ["user"], "Devi Developer");
    const guest = await createUser(request, ["user"], "Gina Guest");
    const workspace = await createWorkspace(request, owner, "Atlas");
    for (const member of [manager, developer, guest]) {
      await addMember(request, workspace, owner, member);
    }
    const managing = await createRole(request, workspace, owner, "Leads delivery", [
      "work_item.view",
      "work_item.view_field",
      "work_item.create",
      "work_item.edit_field",
    ]);
    const developing = await createRole(request, workspace, owner, "Develops", [
      "work_item.view",
      "work_item.view_field",
    ]);
    const visiting = await createRole(request, workspace, owner, "Visits", [
      "work_item.view",
      "work_item.view_field",
    ]);
    const { projectId, listId, statuses, members } = await createWorkplace(
      request,
      workspace,
      owner,
      [],
      () => [],
      TEST_STATUSES,
    );
    const clients = await createFolder(request, workspace, owner, projectId, { name: "Clients" });
    const news = await createFolder(request, workspace, owner, projectId, { name: "News" });
    const portal = await createList(request, workspace, owner, projectId, "Portal");
    const letters = await createList(request, workspace, owner, projectId, "Letters");
    await moveNode(request, workspace, owner, "list", portal, clients);
    await moveNode(request, workspace, owner, "list", letters, news);

    await assignRoles(request, workspace, owner, manager, [managing], projectId);
    await assignRoles(request, workspace, owner, developer, [developing], projectId);
    await assignRoles(request, workspace, owner, guest, [visiting], clients);
    // Nobody can be assigned who does not reach the list yet.
    for (const item of [
      { listId, title: "Sign in fails", assignees: [members[developer.email] ?? ""] },
      { listId, title: "Budget is late" },
      { listId: portal, title: "Portal is slow" },
      { listId: letters, title: "Letter is short" },
    ]) {
      await createWorkItem(request, workspace, owner, item);
    }
    const testing = [statuses["Pending"], statuses["Ready to Test"]] as [string, string];
    const closing = [statuses["Ready to Test"], statuses["Done"]] as [string, string];
    // The owner can only pass on what their own role contains.
    await allowTransition(request, workspace, owner, listId, testing);
    await allowTransition(request, workspace, owner, listId, closing);
    await allowTransition(request, workspace, owner, listId, testing, {
      role: "Develops",
      condition: "ASSIGNED_TO_ME",
    });
    await allowTransition(request, workspace, owner, listId, closing, {
      role: "Leads delivery",
      condition: "ALL",
    });

    // Another customer has a workspace, a project and keys with the same names.
    const stranger = await createUser(request, ["user"], "Sam Stranger");
    const similar = await createWorkspace(request, stranger, "Atlas");
    const other = await createWorkplace(request, similar, stranger, [], () => [
      { title: "Secret merger" },
    ]);

    const list = `/${workspace.slug}/lists/${listId}?view=board`;
    const everything = `/${workspace.slug}/work-items?view=board`;
    const { page: managing1 } = await openLive(browser, manager, list, text);
    const { page: developing1 } = await openLive(browser, developer, list, text);
    const { page: visiting1, line } = await openLive(browser, guest, everything, text);

    await test.step("each sees exactly their work", async () => {
      await expect(cardsIn(managing1, "Pending")).toHaveText(["Budget is late", "Sign in fails"]);
      await expect(cardsIn(developing1, "Pending")).toHaveText(["Budget is late", "Sign in fails"]);
      await expect(cardsIn(visiting1, "Pending")).toHaveText(["Portal is slow"]);
      await expect(visiting1.locator("[data-item-id]")).toHaveCount(1);
      expect(await askForWorkItem(request, workspace, guest, "ATL-1")).toBe(404);
      for (const member of [manager, developer, guest]) {
        expect(await askForWorkItem(request, similar, member, "ATL-1")).toBe(404);
      }
      const foreign = await browser.newContext({ locale: text.locale });
      const strange = await foreign.newPage();
      await strange.goto("/login");
      await strange.getByLabel("Email").fill(stranger.email);
      await strange.getByLabel(text.password).fill(stranger.password);
      await strange.getByRole("button", { name: text.signIn }).click();
      await expect(strange).toHaveURL("/");
      await strange.goto(`/${similar.slug}/lists/${other.listId}?view=board`);
      await expect(cardsIn(strange, "Pending")).toHaveText(["Secret merger"]);
      await foreign.close();
    });

    await test.step("only the Project Manager creates, and the guest hears nothing of it", async () => {
      await expect(developing1.getByRole("button", { name: text.createIn })).toHaveCount(0);
      await expect(visiting1.getByRole("button", { name: text.createIn })).toHaveCount(0);
      await managing1.getByRole("button", { name: text.createIn }).click();
      await managing1.getByRole("textbox", { name: text.createIn }).fill("Export is slow");
      await managing1.keyboard.press("Enter");
      await expect(cardsIn(managing1, "Pending")).toHaveText([
        "Export is slow",
        "Budget is late",
        "Sign in fails",
      ]);
      expect((await readWorkItem(request, workspace, manager, "ATL-5")).status.name).toBe(
        "Pending",
      );
      await expect(cardsIn(developing1, "Pending")).toHaveText([
        "Export is slow",
        "Budget is late",
        "Sign in fails",
      ]);
      await expect(visiting1.locator("[data-item-id]")).toHaveText(["Portal is slow"]);
    });

    await test.step("the Developer hands over, and the Project Manager finishes", async () => {
      const own = cardOf(developing1, "Sign in fails");
      // Of their colleagues' work, the Developer can move nothing.
      await expect(developing1.getByRole("button", { name: text.move })).toHaveCount(1);
      await expect(own.getByRole("button", { name: text.move })).toHaveCount(1);
      await own.locator("[data-item-id]").focus();
      await developing1.keyboard.press("Shift+ArrowRight");
      await expect(own.getByRole("alert")).toContainText(text.denied);
      await dragCard(developing1, "Sign in fails", "Ready to Test");
      await expect(cardsIn(developing1, "Ready to Test")).toHaveText(["Sign in fails"]);
      await expect(cardsIn(managing1, "Ready to Test")).toHaveText(["Sign in fails"]);

      await dragCard(managing1, "Sign in fails", "Done");
      await expect(cardsIn(managing1, "Done")).toHaveText(["Sign in fails"]);
      await expect(cardsIn(developing1, "Done")).toHaveText(["Sign in fails"]);
      await expect(columnOf(developing1, "Ready to Test").getByRole("listitem")).toHaveCount(0);
      await expect(visiting1.getByRole("button", { name: text.move })).toHaveCount(0);
    });

    await test.step("a revoked guest gets nothing private, on a connection that lives", async () => {
      const { id: privateId } = await readWorkItem(request, workspace, owner, "ATL-3");
      await assignRoles(request, workspace, owner, guest, [], clients);
      await expect(visiting1.locator("[data-item-id]")).toHaveCount(0);
      const received = line.received.length;

      await changeWorkItem(request, workspace, owner, "ATL-3", { title: "Portal is secret" });
      // The next event is one for the guest, so everything before it has arrived too.
      await assignRoles(request, workspace, owner, guest, [visiting], news);
      await expect(cardsIn(visiting1, "Pending")).toHaveText(["Letter is short"]);
      await changeWorkItem(request, workspace, owner, "ATL-4", { title: "Letter is long" });
      await expect(cardsIn(visiting1, "Pending")).toHaveText(["Letter is long"]);

      const later = line.received.slice(received).join("\n");
      expect(later).toContain('"work_items"');
      expect(later).not.toContain(privateId);
      await expect(visiting1.getByText(/Portal/)).toHaveCount(0);
      expect(await readCache(visiting1)).not.toContain("Portal is");
      expect(await askForWorkItem(request, workspace, guest, "ATL-3")).toBe(404);
      expect(line.countOpen()).toBe(1);
      expect(line.addresses).toHaveLength(1);
    });
  });
}
