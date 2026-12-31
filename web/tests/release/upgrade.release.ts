import { readFile, writeFile } from "node:fs/promises";

import { expect, test } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asAdministrator, asUser } from "../support/accounts";
import { apiUrl } from "../support/environment";
import { createPublishingPlace, pathOf, writeText } from "../support/publications";
import type { PublishingPlace } from "../support/publications";
import { openAs } from "../support/signIn";

type Schemas = components["schemas"];

type Records = { place: PublishingPlace; history: Pick<Schemas["v1JobView"], "id" | "attempts"> };

test("the member, role, completed job, older revision and private file survive", async ({
  browser,
  request,
}) => {
  const records = process.env.UPGRADE_RECORDS;
  if (!records) throw new Error("Missing upgrade records path");
  const creating = process.env.UPGRADE_CREATE === "1";
  const source: Records | undefined = creating
    ? undefined
    : JSON.parse(await readFile(records, "utf8"));
  const place = source ? source.place : await createPublishingPlace(request);
  const { workspace, owner, member } = place;
  const root = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
  const url = `${root}/pages/${place.page.id}`;
  const mode = process.env.UPGRADE_MODE;
  if (mode === "assign") {
    await asUser(request, owner, async (headers) => {
      const tree: Schemas["v1Tree"] = await (await request.get(`${root}/tree`, { headers })).json();
      const members: Schemas["v1ListMembersResponse"] = await (
        await request.get(`${root}/members`, { headers })
      ).json();
      const data = {
        title: "Pending handoff",
        listId: tree.nodes.find((node) => node.name === "Design")?.id,
        assignees: [members.items.find(({ user }) => user.email === member.email)?.user.id],
      };
      expect((await request.post(`${root}/work-items`, { headers, data })).status()).toBe(201);
    });
  }
  if (!creating) {
    await asUser(request, member, async (headers) => {
      const list = await request.get(`${root}/inbox?view=assigned_work_items`, { headers });
      expect(list.status()).toBe(200);
      const inbox: Schemas["v1ListInboxEntriesResponse"] = await list.json();
      if (mode === "delivered") {
        expect(inbox.items).toHaveLength(1);
        expect(inbox.items[0]).toMatchObject({
          count: 1,
          notifications: [
            {
              kind: "assigned_item",
              item: { key: "ATL-1", title: "Pending handoff" },
              change: { kind: "created" },
            },
          ],
        });
      } else expect(inbox.items).toEqual([]);
    });
  }
  if (mode === "assign") return;
  const page = await openAs(
    browser,
    pathOf(place, place.page),
    undefined,
    creating ? owner : member,
  );
  if (creating) {
    await writeText(page, place);
    await asUser(request, owner, async (headers) => {
      const saved = await request.post(`${url}/versions`, {
        headers,
        data: { name: "Prior release" },
      });
      expect(saved.status()).toBe(201);
      const comment = await request.post(`${url}/comments`, {
        headers,
        data: { body: "Ready for handoff" },
      });
      expect(comment.status()).toBe(201);
    });
    const text = page.getByRole("textbox", { name: "Text of the page" });
    await text.press("Home");
    await page.keyboard.insertText("Approved. ");
    await expect(text).toContainText("Approved.");
    await expect(page.getByText(/^\s*Saved\s*$/)).toBeVisible();
  }
  await asAdministrator(request, async (headers) => {
    async function completedComments() {
      const response = await request.get(`${apiUrl}/api/v1/jobs?state=completed`, { headers });
      expect(response.status()).toBe(200);
      const jobs: Schemas["v1ListJobsResponse"] = await response.json();
      return jobs.items.filter((job) => job.kind === "comment.created");
    }
    if (source) {
      const jobs = await completedComments();
      expect(jobs).toMatchObject([{ id: source.history.id, state: "completed" }]);
      expect(jobs[0]?.attempts).toEqual(source.history.attempts);
      return;
    }
    await expect
      .poll(completedComments, { timeout: 30_000 })
      .toMatchObject([{ state: "completed", attempts: [{ result: "completed", manual: false }] }]);
    const [job] = await completedComments();
    if (!job) throw new Error("Completed comment job disappeared before saving upgrade records");
    const { id, attempts } = job;
    expect(id).toBeTruthy();
    const saved: Records = { place, history: { id, attempts } };
    await writeFile(records, JSON.stringify(saved), { flag: "wx", mode: 0o600 });
  });
  await expect(page.getByText(/Approved\./).first()).toBeVisible({ timeout: 30_000 });
  await asUser(request, owner, async (headers) => {
    const roles = await request.get(`${root}/scopes/${workspace.id}/assignments`, { headers });
    const assignments: Schemas["v1ListScopeAssignmentsResponse"] = await roles.json();
    expect(
      assignments.items
        .find(({ user }) => user.email === member.email)
        ?.roles.map((role) => role.name),
    ).toEqual(["Member"]);
    const versions: Schemas["v1ListPageVersionsResponse"] = await (
      await request.get(`${url}/versions`, { headers })
    ).json();
    const prior = versions.items.find((version) => version.name === "Prior release");
    expect(prior?.kind).toBe("named");
    const saved: Schemas["v1PageVersionContentView"] = await (
      await request.get(`${url}/versions/${prior?.id}`, { headers })
    ).json();
    expect(saved.text).toContain("Version two is ready.");
    expect(saved.text).not.toContain("Approved.");
    const files: Schemas["v1Attachments"] = await (
      await request.get(`${url}/attachments`, { headers })
    ).json();
    const file = files.items.find((item) => item.name === "notes.txt");
    const link = await request.post(`${url}/attachments/${file?.id}/download-link`, { headers });
    expect(link.status()).toBe(200);
    const transfer: Schemas["v1AttachmentDownload"] = await link.json();
    const response = await request.get(transfer.url);
    expect(response.status()).toBe(200);
    expect(await response.body()).toEqual(Buffer.from("Shown to everybody"));
  });
  await page.context().close();
});
