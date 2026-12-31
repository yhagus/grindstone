import { readFile } from "node:fs/promises";
import { setTimeout as sleep } from "node:timers/promises";

import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page, WebSocketRoute } from "@playwright/test";

import { asUser, createUser } from "../support/accounts";
import { openCommands } from "../support/commands";
import { apiUrl } from "../support/environment";
import { openAs } from "../support/signIn";
import { createWorkplace } from "../support/workItems";
import { addMemberWith, assignRoles } from "../support/workspaceRoles";
import { createWorkspace } from "../support/workspaces";

type Headers = { Authorization: string };

async function workspace(request: APIRequestContext, name: string) {
  const owner = await createUser(request, ["user"]);
  const space = await createWorkspace(request, owner, name);
  const { projectId, listId } = await createWorkplace(request, space, owner, [], () => []);
  const root = `${apiUrl}/api/v1/workspaces/${space.id}`;
  return { owner, space, root, projectId, listId };
}

async function create(request: APIRequestContext, headers: Headers, url: string, data: object) {
  const response = await request.post(url, { headers, data });
  expect(response.status()).toBe(201);
  return response.json();
}

const field = (tab: Page) => tab.getByRole("textbox", { name: "Text of the page" });
const saved = (tab: Page) =>
  expect(tab.getByRole("paragraph").filter({ hasText: /^\s*Saved\s*$/ })).toBeVisible({
    timeout: 15000,
  });

test("one edit wins, a mixed edit changes nothing and revocation closes the editor", async ({
  browser,
  request,
}) => {
  test.setTimeout(240_000);
  const { owner, space, root, listId, projectId } = await workspace(request, "Delivery");
  const member = await createUser(request, ["user"], "Rani");
  await addMemberWith(request, space, owner, member, [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
    { permission: "work_item.edit_field", target: "title", condition: "ALL" },
    "page.view",
    "page.edit",
  ]);
  await asUser(request, owner, async (manager) =>
    asUser(request, member, async (editor) => {
      const item = await create(request, manager, root + "/work-items", { listId, title: "Draft" });
      const url = root + "/work-items/" + item.id;
      const edit = (headers: Headers, title: string) =>
        request.patch(url, { headers, data: { updatedAt: item.updatedAt, title } });
      const [a, b] = await Promise.all([edit(manager, "First"), edit(editor, "Second")]);
      expect([a.status(), b.status()].toSorted()).toEqual([200, 409]);
      const winner = a.ok() ? "First" : "Second";
      expect(await (a.ok() ? b : a).json()).toMatchObject({ errorCode: "WORK_ITEM_CHANGED" });
      const read = async () => (await request.get(url, { headers: manager })).json();
      const current = await read();
      expect(current.title).toBe(winner);
      const mixed = await request.patch(url, {
        headers: editor,
        data: { updatedAt: current.updatedAt, title: "Third", dueDate: "2032-03-01" },
      });
      expect(mixed.status()).toBe(403);
      expect(await read()).toEqual(current);
      const page = await create(request, manager, root + "/pages", {
        title: "Notes",
        parentKind: "project",
        parentId: projectId,
      });
      const path = `/${space.slug}/pages/${page.id}`;
      const left = await openAs(browser, path, undefined, owner);
      const right = await openAs(browser, "/", undefined, member);
      let connection: WebSocketRoute | undefined;
      let interrupted = false;
      await right.routeWebSocket("**/pages/*/live", (route) => {
        if (interrupted) return route.close();
        connection = route;
        route.connectToServer();
      });
      await right.goto(path);
      await field(right).click();
      await field(left).click();
      await left.keyboard.insertText("base");
      await expect(field(right)).toContainText("base");
      await saved(left);
      interrupted = true;
      if (!connection) throw new Error("No editor connection");
      await connection.close();
      await expect(
        right.getByRole("paragraph").filter({ hasText: /^\s*Reconnecting\s*$/ }),
      ).toBeVisible();
      await field(right).press("Home");
      await field(left).press("End");
      await Promise.all([right.keyboard.insertText("before "), left.keyboard.insertText(" after")]);
      await saved(left);
      await expect(field(right)).toContainText("before base");
      interrupted = false;
      // A live cursor label can be part of the DOM, but never the exported document.
      await expect(field(left)).toHaveText(/^before (?:Rani)?base after$/, { timeout: 20000 });
      await saved(right);
      await left.reload();
      await expect(field(left)).toHaveText(/^before (?:Rani)?base after$/);
      const markdown = root + "/pages/" + page.id + "/export?format=markdown";
      expect(await (await request.get(markdown, { headers: editor })).text()).toBe(
        "# Notes\n\nbefore base after\n",
      );
      const files = url + "/attachments";
      const upload = await create(request, manager, files, {
        name: "test.txt",
        contentType: "text/plain",
        sizeBytes: 5,
      });
      expect(
        (await request.put(upload.url, { headers: upload.headers, data: "hello" })).status(),
      ).toBe(200);
      const file = files + "/" + upload.id;
      expect((await request.post(file + "/confirmation", { headers: manager })).status()).toBe(200);
      const link = () => request.post(file + "/download-link", { headers: editor });
      const issued = await link();
      const deadline = Date.now() + 60000;
      expect(issued.status()).toBe(200);
      const { url: signed } = await issued.json();
      expect(new URL(signed).searchParams.get("X-Amz-Expires")).toBe("60");
      expect(await (await request.get(signed)).text()).toBe("hello");
      await expect(field(right)).toBeEditable();
      await saved(right);
      await assignRoles(request, space, owner, member, []);
      expect((await link()).status()).toBe(404);
      expect((await request.get(url, { headers: editor })).status()).toBe(404);
      expect((await request.get(markdown, { headers: editor })).status()).toBe(404);
      await expect(field(right)).toBeHidden();
      await left.context().close();
      await right.context().close();
      await sleep(deadline - Date.now());
      expect((await request.get(signed)).status()).toBe(403);
    }),
  );
});

test("similar workspaces keep ATL-1 private across clients and deliveries", async ({
  browser,
  request,
}) => {
  test.setTimeout(240_000);
  const east = await workspace(request, "Atlas East");
  const west = await workspace(request, "Atlas West");
  const teams = [east, west];
  const hooks = [];
  for (const team of teams) {
    const hook = await asUser(request, team.owner, (headers) =>
      create(request, headers, team.root + "/webhooks", {
        url: "https://receiver.test/" + team.space.id,
        groups: ["work_item"],
      }),
    );
    hooks.push(hook.id);
  }
  async function publish(team: typeof east, title: string) {
    return asUser(request, team.owner, (headers) =>
      create(request, headers, team.root + "/work-items", { title, listId: team.listId }),
    );
  }
  const first = await publish(east, "Signal East");
  const second = await publish(west, "Signal West");

  async function inspect(
    team: typeof east,
    other: typeof east,
    hook: string,
    id: string,
    foreign: string,
    title: string,
    hidden: string,
  ) {
    const { space, owner, root } = team;
    const tab = await openAs(browser, "/" + space.slug, undefined, owner);
    const palette = await openCommands(tab);
    await palette.getByRole("combobox").fill("Signal");
    await expect(palette.getByRole("option").filter({ hasText: title })).toBeVisible();
    await expect(palette).not.toContainText(hidden);
    await tab.goto("/" + other.space.slug);
    await expect(
      tab.getByRole("heading", { name: "This workspace is not available" }),
    ).toBeVisible();
    await expect(tab.locator("body")).not.toContainText(hidden);
    await tab.context().close();
    await asUser(request, owner, async (headers) => {
      const search = await request.post(root + "/search", { headers, data: { query: "Signal" } });
      expect(await search.json()).toMatchObject({
        total: 1,
        results: [{ id, title, key: "ATL-1" }],
      });
      const credential = await create(request, headers, root + "/personal-tokens", {
        name: "Reader",
        actions: ["items.read"],
        expiresAt: "2099-01-01T00:00:00Z",
      });
      const token = { Authorization: "Bearer " + credential.secret };
      const item = await request.get(root + "/work-items/" + id, { headers: token });
      expect(await item.json()).toMatchObject({ title, key: "ATL-1" });
      expect(
        (await request.get(other.root + "/work-items/" + foreign, { headers: token })).status(),
      ).toBe(403);
      const files = root + "/work-item-exports";
      const file = await create(request, headers, files, { format: "json" });
      await expect
        .poll(async () => (await request.get(files, { headers })).json(), { timeout: 30000 })
        .toMatchObject([{ id: file.id, state: "ready" }]);
      const link = await request.post(files + "/" + file.id + "/download-link", { headers });
      expect(link.status()).toBe(200);
      const download = await request.get((await link.json()).url);
      expect(await download.json()).toMatchObject([{ title, key: "ATL-1" }]);
      const events = root + "/webhooks/" + hook + "/events";
      await expect
        .poll(async () => (await request.get(events, { headers })).json(), { timeout: 30000 })
        .toMatchObject({ total: 1, items: [{ resourceId: id, state: "delivered" }] });
    });
  }
  await inspect(east, west, hooks[0], first.id, second.id, "Signal East", "Signal West");
  await inspect(west, east, hooks[1], second.id, first.id, "Signal West", "Signal East");
  const received = await readFile(process.env.E2E_RECEIPTS ?? "", "utf8");
  expect(received.trim().split("\n").toSorted()).toEqual(
    [`/${east.space.id} ${first.id}`, `/${west.space.id} ${second.id}`].toSorted(),
  );
});
