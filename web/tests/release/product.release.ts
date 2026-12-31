import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser, createUser } from "../support/accounts";
import { cardsIn } from "../support/boards";
import { createComments, readThreads } from "../support/comments";
import { apiUrl } from "../support/environment";
import { readInbox } from "../support/inbox";
import { createIntakeForm, submitIntakeRequest } from "../support/intake";
import type { IntakePlace } from "../support/intake";
import { PHONE } from "../support/navigation";
import type { WorkItem } from "../support/projects";
import { planWork } from "../support/projects";
import { submitSignInForm } from "../support/signIn";
import { assignRoles, createRole, grantOf } from "../support/workspaceRoles";
import { addMember, createWorkspace, LANGUAGES } from "../support/workspaces";

const languages = [
  {
    ...LANGUAGES[0],
    add: "Add work item in Planned",
    move: "Move ATL-1 to",
    progress: "Progress",
    results: "Results",
    counts: ["Completed1", "In progress0", "Not started0", "Cancelled0"],
  },
  {
    ...LANGUAGES[1],
    add: "Tambah item kerja di Planned",
    move: "Pindahkan ATL-1 ke",
    progress: "Kemajuan",
    results: "Hasil",
    counts: ["Selesai1", "Sedang berjalan0", "Belum dimulai0", "Dibatalkan0"],
  },
];

for (const text of languages) {
  for (const phone of [false, true]) {
    test.describe(`${text.locale} ${phone ? "touch" : "keyboard"}`, () => {
      test.use({
        locale: text.locale,
        hasTouch: phone,
        viewport: phone ? PHONE : { width: 1280, height: 900 },
      });

      test("delivers a board item and reads the closed cycle", async ({ request, page }) => {
        const owner = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        const folder = await planWork(request, workspace, owner, async (planner) => {
          const project = await planner.createProject("Atlas", "ATL");
          const parent = await planner.createFolder(project, "Publishing");
          return planner.createFolder(project, "Reviews", { parentId: parent.id });
        });
        const { project } = folder;

        await page.goto("/login");
        await submitSignInForm(page, owner, text);
        await expect(page).toHaveURL("/");
        await page.goto(`/${workspace.slug}/lists/${project.listId}?view=board`);
        const add = page.getByRole("button", { name: text.add, exact: true });
        if (phone) await add.tap();
        else await add.press("Enter");
        await page.getByRole("textbox", { name: text.add }).fill("Review copy");
        await page.keyboard.press("Enter");
        await expect(cardsIn(page, "Planned")).toHaveText(["Review copy"]);

        const { cycle, item: planned } = await planWork(
          request,
          workspace,
          owner,
          async (planner) => {
            const item = await planner.readItem("ATL-1");
            const plan = await planner.createCycle(
              project,
              "Launch",
              ["2027-01-04", "2027-01-15"],
              [item],
            );
            return { cycle: await planner.startCycle(project, plan), item };
          },
        );

        const delivery = {
          workspace,
          owner,
          projectId: project.id,
          folderId: folder.id,
          listId: project.listId,
          item: planned,
        };
        await review(request, delivery);

        const move = page.getByRole("button", { name: text.move });
        const done = page.getByRole("menuitem", { name: "Done", exact: true });
        if (phone) {
          await move.tap();
          await done.tap();
        } else {
          await cardsIn(page, "Planned").press("Tab");
          await expect(move).toBeFocused();
          await page.keyboard.press("Enter");
          await page.keyboard.press("ArrowDown");
          await expect(done).toBeFocused();
          await page.keyboard.press("Enter");
        }
        await expect(cardsIn(page, "Done")).toHaveText(["Review copy"]);
        await planWork(request, workspace, owner, (planner) => planner.closeCycle(project, cycle));
        await report(request, delivery);
        await page.goto(`/${workspace.slug}/projects/ATL/cycles/${cycle.id}`);
        const progress = page.getByRole("region", { name: text.progress, exact: true });
        await expect(progress.locator("dl > div")).toHaveText(text.counts);
        const results = page.getByRole("region", { name: text.results, exact: true });
        await expect(results.getByRole("listitem")).toHaveText([/^ATL-1\s*Review copy\s*Done/]);
      });
    });
  }
}

interface Delivery extends IntakePlace {
  listId: string;
  folderId: string;
  item: WorkItem;
}

async function review(request: APIRequestContext, delivery: Delivery) {
  const { workspace, owner, folderId, listId, item } = delivery;
  const reviewer = await createUser(request, ["user"], "Ada Lovelace");
  await addMember(request, workspace, owner, reviewer);
  const role = await createRole(request, workspace, owner, "Reviewer", [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
    "comment.create",
  ]);
  await assignRoles(request, workspace, owner, reviewer, [role], folderId);
  const root = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
  const approvals = `${root}/work-items/${item.id}/approval-requests`;
  const approval = await asUser(request, owner, async (headers) => {
    const list = await request.get(`${root}/lists/${listId}/workflow`, { headers });
    expect(list.status()).toBe(200);
    const { workflow }: { workflow: components["schemas"]["v1WorkflowView"] } = await list.json();
    const toStatusId = workflow.statuses.find(({ name }) => name === "Done")?.id;
    const submitted = await request.post(approvals, {
      headers,
      data: {
        fromStatusId: item.statusId,
        toStatusId,
        steps: [{ roleIds: [role.id], threshold: 1 }],
      },
    });
    expect(submitted.status()).toBe(201);
    const pending: components["schemas"]["v1ApprovalRequestView"] = await submitted.json();
    expect(pending.submission.state).toBe("pending");
    const rule = await request.post(`${root}/automation-rules`, {
      headers,
      data: {
        name: "Launch handoff",
        listId,
        enabled: true,
        definition: {
          trigger: { kind: "status.entered", toStatusId },
          actions: [{ kind: "comment", text: "Send to publishing" }],
        },
        grants: [grantOf("work_item.view"), grantOf("comment.create")],
      },
    });
    expect(rule.status()).toBe(201);
    return pending;
  });

  await expect
    .poll(
      async () => {
        const entries = await readInbox(request, workspace, reviewer);
        return entries.flatMap(({ notifications }) =>
          notifications.map(({ kind, item: subject, actor }) => [kind, subject?.key, actor?.name]),
        );
      },
      { timeout: 20_000 },
    )
    .toEqual([["approval_requested", "ATL-1", "Grace Hopper"]]);
  await createComments(request, delivery, reviewer, ["Copy checked"]);
  await asUser(request, reviewer, async (headers) => {
    const decided = await request.post(`${approvals}/${approval.id}/decisions`, {
      headers,
      data: { submission: 1, step: 0, decision: "approved" },
    });
    expect(decided.status()).toBe(201);
    expect(await decided.json()).toMatchObject({ submission: { state: "approved" } });
  });
}

async function report(request: APIRequestContext, delivery: Delivery) {
  const { workspace, projectId, listId, owner, item } = delivery;
  const root = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
  await expect
    .poll(
      async () => {
        const threads = await readThreads(request, delivery, owner);
        return threads.map(({ comment }) => [
          comment.author?.name ?? comment.automation?.ruleName,
          comment.body,
        ]);
      },
      { timeout: 20_000 },
    )
    .toEqual([
      ["Launch handoff", "Send to publishing"],
      ["Ada Lovelace", "Copy checked"],
    ]);

  const form = await createIntakeForm(request, delivery, { name: "Follow up", listId });
  const followUp = await submitIntakeRequest(request, delivery, owner, form, {
    title: "Translate copy",
  });
  await asUser(request, owner, async (headers) => {
    const acceptance = await request.post(`${root}/intake-requests/${followUp.id}/accept`, {
      headers,
      data: { updatedAt: followUp.updatedAt },
    });
    expect(acceptance.status()).toBe(200);
    expect(await acceptance.json()).toMatchObject({
      isCreated: true,
      request: {
        status: { kind: "accepted" },
        workItem: { key: "ATL-2", title: "Translate copy" },
      },
    });

    const project = `${root}/projects/${projectId}`;
    const current = await request.get(project, { headers });
    expect(current.status()).toBe(200);
    const { updatedAt } = await current.json();
    const tracking = await request.patch(project, {
      headers,
      data: { updatedAt, timeTracking: true },
    });
    expect(tracking.status()).toBe(200);
    const recorded = await request.post(`${root}/work-items/${item.id}/time-entries`, {
      headers,
      data: {
        description: "Editorial review",
        intervals: [
          { startedAt: "2026-03-02T09:00:00Z", endedAt: "2026-03-02T09:30:00Z" },
          { startedAt: "2026-03-02T10:00:00Z", endedAt: "2026-03-02T10:15:00Z" },
        ],
      },
    });
    expect(recorded.status()).toBe(201);
    expect(await recorded.json()).toMatchObject({ elapsedSeconds: 2700 });
    const sheet = await request.get(`${root}/timesheet?from=2026-03-01&to=2026-03-31`, { headers });
    expect(sheet.status()).toBe(200);
    expect(await sheet.json()).toMatchObject({
      total: { seconds: 2700 },
      items: [{ key: "ATL-1", title: "Review copy", seconds: 2700 }],
    });
  });
}
