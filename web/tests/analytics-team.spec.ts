import { expect, test } from "@playwright/test";

import type { components } from "../app/generated/api";
import { asUser, createUser } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { PHONE } from "./support/navigation";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { addMemberWith } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    signIn: "Sign in",
    password: "Password",
    measure: "Measure",
    chart: "Report chart",
    details: "Supporting work items",
    workload: "Workload by assignee",
    total: "4 assignments",
    unassigned: "Unassigned",
    completed: "Completed",
    effort: "Actual vs estimated time",
    actual: "Recorded time",
    estimated: "Estimated time",
    approval: "Approval duration",
    step: "Step 1 · Approved",
  },
  {
    locale: "id-ID",
    signIn: "Masuk",
    password: "Kata sandi",
    measure: "Ukuran",
    chart: "Grafik laporan",
    details: "Item kerja pendukung",
    workload: "Beban kerja per penerima tugas",
    total: "4 penugasan",
    unassigned: "Belum ditugaskan",
    completed: "Selesai",
    effort: "Waktu aktual dan estimasi",
    actual: "Waktu tercatat",
    estimated: "Estimasi waktu",
    approval: "Durasi persetujuan",
    step: "Langkah 1 · Disetujui",
  },
] as const;

for (const text of LANGUAGES) {
  test.describe(`team analytics in ${text.locale}`, () => {
    test.use({ locale: text.locale });
    test("drills into shared work, time and a decided review step", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const reviewer = await createUser(request, ["user"], "Hana");
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, reviewer, ["folder.view", "work_item.view"]);
      const item = await planWork(request, workspace, owner, async (planner) => {
        const project = await planner.createProject("Website", "WEB", "Hours");
        const shared = await planner.createItem(project, "Guide", {
          assignees: [owner.name, reviewer.name],
          estimate: "2",
        });
        await planner.createItem(project, "Photos");
        await planner.createItem(project, "Copy", { assignees: [owner.name], status: "Done" });
        return planner.readItem(shared.key);
      });
      const root = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
      const work = `${root}/work-items/${item.id}`;
      const review = await asUser(request, owner, async (headers) => {
        const path = `${root}/projects/${item.projectId}`;
        const { updatedAt }: components["schemas"]["v1ProjectView"] = await (
          await request.get(path, { headers })
        ).json();
        expect(
          (
            await request.patch(path, { headers, data: { updatedAt, timeTracking: true } })
          ).status(),
        ).toBe(200);
        const endedAt = Date.now() - 86400000;
        const entry = await request.post(`${work}/time-entries`, {
          headers,
          data: {
            description: "Draft",
            intervals: [
              {
                startedAt: new Date(endedAt - 3600000).toISOString(),
                endedAt: new Date(endedAt).toISOString(),
              },
            ],
          },
        });
        expect(entry.status()).toBe(201);
        const reviewerId = item.assignees?.find(({ name }) => name === reviewer.name)?.id;
        const opened = await request.post(`${work}/approval-requests`, {
          headers,
          data: {
            fromStatusId: item.statusId,
            toStatusId: item.transitions[0]?.toStatusId,
            steps: [{ threshold: 1, userIds: [reviewerId] }],
          },
        });
        expect(opened.status()).toBe(201);
        const { id }: components["schemas"]["v1ApprovalRequestView"] = await opened.json();
        return id;
      });
      await asUser(request, reviewer, async (headers) => {
        const vote = await request.post(`${work}/approval-requests/${review}/decisions`, {
          headers,
          data: { submission: 1, step: 0, decision: "approved" },
        });
        expect(vote.status()).toBe(201);
      });
      await page.goto(`/${workspace.slug}/analytics`);
      await submitSignInForm(page, owner, text);
      const measure = page.getByRole("combobox", { name: text.measure, exact: true });
      const chart = page.getByRole("region", { name: text.chart });
      const details = page.getByRole("region", { name: text.details });
      const links = details.getByRole("link");
      await measure.selectOption({ label: text.workload });
      await expect(chart.getByRole("heading", { name: text.total })).toBeVisible();
      await chart.getByRole("button", { name: new RegExp(text.unassigned) }).click();
      await expect(links).toHaveText(["WEB-2: Photos"]);
      await chart.getByRole("button", { name: /Grace Hopper/ }).click();
      await expect(links).toHaveText(["WEB-1: Guide", "WEB-3: Copy"]);
      await expect(details.getByText(text.completed, { exact: true })).toBeVisible();
      await chart.getByRole("button", { name: /Hana/ }).click();
      await expect(links).toHaveText(["WEB-1: Guide"]);
      await page.setViewportSize(PHONE);
      await measure.selectOption({ label: text.effort });
      const actual = chart.getByRole("button", { name: new RegExp(text.actual) });
      await expect(actual).toContainText("1");
      await actual.click();
      await expect(links).toHaveText(["WEB-1: Guide"]);
      const estimate = chart.getByRole("button", { name: new RegExp(text.estimated) });
      await expect(estimate).toContainText("2");
      await estimate.click();
      await expect(details.getByRole("status")).toContainText(text.estimated);
      await expect(links).toHaveText(["WEB-1: Guide"]);
      await measure.selectOption({ label: text.approval });
      await chart.getByRole("button", { name: new RegExp(text.step) }).click();
      await expect(links).toHaveText(["WEB-1: Guide"]);
      await expect(details.getByRole("status")).toContainText(text.step);
    });
  });
}
