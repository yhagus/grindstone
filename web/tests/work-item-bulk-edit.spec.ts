import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { submitSignInForm } from "./support/signIn";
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
    choose: (item: string) => `Choose ${item}`,
    edit: "Edit",
    property: "Property to change",
    status: "Status",
    priority: "Priority",
    assignees: "Assignees",
    dueDate: "Due date",
    missing: "Choose or enter a value.",
    submit: (count: number) => `Change ${count} work items`,
    done: "3 work items changed.",
    doneWithoutOne: "2 work items changed. Not changed and no longer chosen: ATL-3.",
    warning: "You may not change this in: ATL-3",
    refusedTwo: "Nothing was changed, because of 2 work items. All of them are still chosen.",
    refusedOne: "Nothing was changed, because of 1 work item. All of them are still chosen.",
    stale: "ATL-2: Somebody changed it in the meantime.",
    forbidden: "ATL-3: You may not make this change here.",
    loadPresent: "Load the present state",
    present: "ATL-2, Priority: High",
    goOn: (count: number) => `Go on without them and change ${count} work items`,
    unreachable: "Cannot take this status now: ATL-2",
    goOnWithOne: "Go on without them and change 1 work item",
    doneOne: "1 work item changed. Not changed and no longer chosen: ATL-2.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    choose: (item: string) => `Pilih ${item}`,
    edit: "Ubah",
    property: "Properti yang diubah",
    status: "Status",
    priority: "Prioritas",
    assignees: "Penerima tugas",
    dueDate: "Tenggat",
    missing: "Pilih atau masukkan nilai.",
    submit: (count: number) => `Ubah ${count} item kerja`,
    done: "3 item kerja sudah diubah.",
    doneWithoutOne: "2 item kerja sudah diubah. Tidak diubah dan tidak lagi dipilih: ATL-3.",
    warning: "Anda tidak dapat mengubah ini pada: ATL-3",
    refusedTwo: "Tidak ada yang diubah karena 2 item kerja. Semuanya masih dipilih.",
    refusedOne: "Tidak ada yang diubah karena 1 item kerja. Semuanya masih dipilih.",
    stale: "ATL-2: Seseorang sudah mengubahnya sementara itu.",
    forbidden: "ATL-3: Anda tidak dapat melakukan perubahan ini di sini.",
    loadPresent: "Muat keadaan terbaru",
    present: "ATL-2, Prioritas: High",
    goOn: (count: number) => `Lanjutkan tanpa item itu dan ubah ${count} item kerja`,
    unreachable: "Saat ini tidak dapat masuk ke status ini: ATL-2",
    goOnWithOne: "Lanjutkan tanpa item itu dan ubah 1 item kerja",
    doneOne: "1 item kerja sudah diubah. Tidak diubah dan tidak lagi dipilih: ATL-2.",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

async function signInAndOpen(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  // The session is there once the dashboard is.
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(path);
}

function boxOf(page: Page, item: string, text: Text): Locator {
  return page.getByRole("checkbox", { name: text.choose(item) });
}

const ENVIRONMENT = {
  key: "environment",
  name: "Environment",
  type: "select",
  config: { options: [{ name: "Staging", color: "#0091ff" }] },
} as const;

/** Adds a property to the open dialog. */
async function addChange(dialog: Locator, property: string, text: Text): Promise<void> {
  await dialog.getByRole("combobox", { name: text.property }).selectOption({ label: property });
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("changes work items of two lists together, with the keyboard", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      const role = await createRole(request, workspace, owner, "Viewer", ["work_item.view"]);
      await assignRoles(request, workspace, owner, member, [role]);
      const { projectId, members, priorities, options } = await createWorkplace(
        request,
        workspace,
        owner,
        [ENVIRONMENT],
        (choices) => [
          { title: "Pay by card", assignees: [choices.members[member.email] ?? ""] },
          { title: "Pay by bank" },
        ],
      );
      const listId = await createList(request, workspace, owner, projectId, "Build");
      await createWorkItem(request, workspace, owner, { listId, title: "Pay by phone" });
      const path = `/${workspace.slug}/projects/ATL/work-items`;
      const view = "view=spreadsheet&sort=title&properties=list,priority,environment";
      await signInAndOpen(page, owner, text, `${path}?${view}`);
      const { keyboard } = page;

      await page.getByRole("grid").getByRole("link", { name: "Pay by bank" }).focus();
      await keyboard.press("Home");
      for (const item of ["ATL-2: Pay by bank", "ATL-1: Pay by card", "ATL-3: Pay by phone"]) {
        await expect(boxOf(page, item, text)).toBeFocused();
        await keyboard.press("Space");
        await expect(boxOf(page, item, text)).toBeChecked();
        await keyboard.press("ArrowDown");
      }
      const edit = page.getByRole("button", { name: text.edit, exact: true });
      await edit.press("Enter");
      const dialog = page.getByRole("dialog");
      await addChange(dialog, text.priority, text);
      const priority = dialog.getByRole("combobox", { name: text.priority, exact: true });
      const submit = dialog.getByRole("button", { name: text.submit(3), exact: true });
      await submit.press("Enter");
      await expect(dialog.getByText(text.missing)).toBeVisible();
      await priority.selectOption({ label: "Urgent" });
      await addChange(dialog, text.dueDate, text);
      await dialog.getByLabel(text.dueDate, { exact: true }).last().fill("2026-01-05");
      await addChange(dialog, text.assignees, text);
      await dialog.getByRole("checkbox", { name: new RegExp(owner.email) }).press("Space");
      await addChange(dialog, "Environment", text);
      const environment = dialog.getByRole("combobox", { name: "Environment", exact: true });
      await environment.selectOption({ label: "Staging" });
      await submit.press("Enter");
      await expect(dialog).toHaveCount(0);
      await expect(page.getByText(text.done, { exact: true })).toBeVisible();
      await expect(edit).toBeFocused();
      await expect(boxOf(page, "ATL-3: Pay by phone", text)).toBeChecked();

      const ownerId = members[owner.email];
      const memberId = members[member.email];
      for (const [key, assigned] of [
        ["ATL-1", [memberId, ownerId]],
        ["ATL-2", [ownerId]],
        ["ATL-3", [ownerId]],
      ] as const) {
        const stored = await readWorkItem(request, workspace, owner, key);
        expect(stored.priorityId).toBe(priorities.Urgent);
        expect(stored.dueDate).toBe("2026-01-05");
        expect(stored.customFields).toEqual({ environment: options.Staging });
        expect(new Set(stored.assignees?.map(({ id }) => id))).toEqual(new Set(assigned));
      }
    });

    test("leaves everything as it was after a forbidden and a stale change, and goes on without", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      const role = await createRole(request, workspace, owner, "Editor", [
        "work_item.view",
        "work_item.view_field",
        { permission: "work_item.edit_field", condition: "ASSIGNED_TO_ME", target: "priority" },
        { permission: "work_item.edit_field", condition: "ALL", target: "due_date" },
      ]);
      await assignRoles(request, workspace, owner, member, [role]);
      const { listId, priorities } = await createWorkplace(
        request,
        workspace,
        owner,
        [],
        (choices) => {
          const assignees = [choices.members[member.email] ?? ""];
          const priorityId = choices.priorities.Medium;
          return [
            { title: "Pay by card", priorityId, assignees },
            { title: "Pay by bank", priorityId, assignees },
            { title: "Pay by phone", priorityId },
          ];
        },
      );
      const readPriorities = async () => {
        const keys = ["ATL-1", "ATL-2", "ATL-3"];
        const items = keys.map((key) => readWorkItem(request, workspace, owner, key));
        return (await Promise.all(items)).map(({ priorityId }) => priorityId);
      };
      const path = `/${workspace.slug}/lists/${listId}?view=spreadsheet&properties=priority`;
      await signInAndOpen(page, member, text, path);
      const boxes = ["ATL-1: Pay by card", "ATL-2: Pay by bank", "ATL-3: Pay by phone"].map(
        (item) => boxOf(page, item, text),
      );
      for (const box of boxes) await box.click();
      const edit = page.getByRole("button", { name: text.edit, exact: true });
      await edit.click();
      const dialog = page.getByRole("dialog");
      await addChange(dialog, text.priority, text);
      const priority = dialog.getByRole("combobox", { name: text.priority, exact: true });
      await priority.selectOption({ label: "Low" });
      await expect(dialog.getByText(text.warning)).toBeVisible();

      // Somebody else is faster, right before the request arrives.
      await page.route(
        "**/work-item-edits",
        async (route) => {
          const priorityId = priorities.High;
          await changeWorkItem(request, workspace, owner, "ATL-2", { priorityId });
          await route.continue();
        },
        { times: 1 },
      );
      const submit = dialog.getByRole("button", { name: text.submit(3), exact: true });
      await submit.click();
      const { Low, Medium, High } = priorities;
      await expect(dialog.getByText(text.refusedTwo)).toBeVisible();
      await expect(dialog.getByText(text.stale)).toBeVisible();
      await expect(dialog.getByText(text.forbidden)).toBeVisible();
      await expect(submit).toBeFocused();
      await expect(priority.locator("option:checked")).toHaveText("Low");
      expect(await readPriorities()).toEqual([Medium, High, Medium]);

      // Whoever closes the dialog finds the choice and the values again.
      await page.keyboard.press("Escape");
      await expect(edit).toBeFocused();
      for (const box of boxes) await expect(box).toBeChecked();
      await edit.click();
      await dialog.getByRole("button", { name: text.loadPresent }).click();
      await expect(dialog.getByText(text.present)).toBeVisible();
      await expect(submit).toBeFocused();
      await expect(priority.locator("option:checked")).toHaveText("Low");
      await submit.click();
      await expect(dialog.getByText(text.refusedOne)).toBeVisible();
      await expect(dialog.getByText(text.stale)).toHaveCount(0);
      expect(await readPriorities()).toEqual([Medium, High, Medium]);

      await dialog.getByRole("button", { name: text.goOn(2) }).click();
      await expect(dialog).toHaveCount(0);
      await expect(page.getByText(text.doneWithoutOne)).toBeVisible();
      await expect(edit).toBeFocused();
      await expect(boxes[0] ?? edit).toBeChecked();
      await expect(boxes[2] ?? edit).not.toBeChecked();
      expect(await readPriorities()).toEqual([Low, Low, Medium]);
    });

    test.describe("by touch on a phone", () => {
      test.use({ hasTouch: true, viewport: { width: 390, height: 844 } });

      test("moves several work items of the List to a status that one cannot take", async ({
        page,
        request,
      }) => {
        const owner = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        const { listId, statuses } = await createWorkplace(
          request,
          workspace,
          owner,
          [],
          (choices) => [
            { title: "Pay by card" },
            { title: "Pay by bank", statusId: choices.statuses.Waiting },
          ],
        );
        const { Pending, Waiting, Done } = statuses;
        await allowTransition(request, workspace, owner, listId, [Pending, Done]);
        await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}`);
        for (const item of ["ATL-1: Pay by card", "ATL-2: Pay by bank"]) {
          await boxOf(page, item, text).tap();
        }
        await page.getByRole("button", { name: text.edit, exact: true }).tap();
        const dialog = page.getByRole("dialog");
        await addChange(dialog, text.status, text);
        const status = dialog.getByRole("combobox", { name: text.status, exact: true });
        await expect(status.locator("option")).toHaveCount(2);
        await status.selectOption({ label: "Done" });
        await expect(dialog.getByText(text.unreachable)).toBeVisible();
        const submit = dialog.getByRole("button", { name: text.submit(2), exact: true });
        expect((await submit.boundingBox())?.height).toBeGreaterThanOrEqual(44);
        await submit.tap();
        await expect(dialog.getByText(text.refusedOne)).toBeVisible();
        await expect(dialog.getByRole("listitem").filter({ hasText: "ATL-2" })).toBeVisible();
        const unmoved = await readWorkItem(request, workspace, owner, "ATL-1");
        expect(unmoved.statusId).toBe(Pending);
        await dialog.getByRole("button", { name: text.goOnWithOne }).tap();
        await expect(dialog).toHaveCount(0);
        await expect(page.getByText(text.doneOne)).toBeVisible();
        const moved = await readWorkItem(request, workspace, owner, "ATL-1");
        const left = await readWorkItem(request, workspace, owner, "ATL-2");
        expect(moved.statusId).toBe(Done);
        expect(left.statusId).toBe(Waiting);
      });
    });
  });
}
