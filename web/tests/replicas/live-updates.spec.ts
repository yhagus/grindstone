import { expect, test } from "@playwright/test";
import type { Browser, Locator, Page } from "@playwright/test";

import { createUser } from "../support/accounts";
import type { Account } from "../support/accounts";
import { apiUrl } from "../support/environment";
import { createView } from "../support/savedViews";
import { submitSignInForm } from "../support/signIn";
import { changeWorkItem, createWorkItem, createWorkplace } from "../support/workItems";
import { createWorkspace } from "../support/workspaces";

// These need a second API on the same database and Redis, at E2E_SECOND_API_URL.

const secondApiUrl = process.env.E2E_SECOND_API_URL ?? "";
test.beforeAll(() => {
  expect(secondApiUrl, "Set E2E_SECOND_API_URL").not.toBe("");
});

function titles(page: Page): Locator {
  return page.getByRole("main").locator("[data-item-id]");
}

function toSocketAddress(address: string): string {
  return address.replace(/^http/, "ws");
}

/** Opens the page in a browser of its own, which has only the API at `ownApiUrl`. Counts its connections there. */
async function openAt(
  browser: Browser,
  ownApiUrl: string,
  user: Account,
  path: string,
): Promise<{ page: Page; connections: string[] }> {
  const context = await browser.newContext();
  // The build knows one address. Requests and connections go to the other one here.
  await context.route(`${apiUrl}/**`, (route) =>
    route.continue({ url: route.request().url().replace(apiUrl, ownApiUrl) }),
  );
  await context.addInitScript(
    ([from, to]) => {
      window.WebSocket = class extends window.WebSocket {
        constructor(address: string | URL) {
          super(String(address).replace(from, to));
        }
      };
    },
    [toSocketAddress(apiUrl), toSocketAddress(ownApiUrl)] as const,
  );
  const page = await context.newPage();
  const connections: string[] = [];
  page.on("websocket", (socket) => connections.push(socket.url()));
  await page.goto("/login");
  await submitSignInForm(page, user);
  await expect(page).toHaveURL("/");
  await page.goto(path);
  await expect.poll(() => connections.length).toBe(1);
  return { page, connections };
}

test("keeps two viewers at two replicas together, also after one was away", async ({
  browser,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { listId } = await createWorkplace(request, workspace, owner, [], () => [
    { title: "Sign in fails" },
    { title: "Export is slow" },
  ]);
  const { id } = await createView(request, workspace, owner, {
    listId,
    name: "Delivery",
    visibility: "shared",
    layout: "list",
    definition: { query: "", archived: false, sorts: [{ field: "title" }], groupBy: "" },
  });
  const path = `/${workspace.slug}/lists/${listId}?tab=${id}`;
  const first = await openAt(browser, apiUrl, owner, path);
  const second = await openAt(browser, secondApiUrl, owner, path);
  const livePath = "/api/v1/live";
  expect(first.connections).toEqual([`${toSocketAddress(apiUrl)}${livePath}`]);
  expect(second.connections).toEqual([`${toSocketAddress(secondApiUrl)}${livePath}`]);
  for (const { page } of [first, second]) {
    await expect(titles(page)).toHaveText(["Export is slow", "Sign in fails"]);
  }

  // `request` always asks the first API.
  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Accounts are locked" });
  for (const { page } of [first, second]) {
    await expect(titles(page)).toHaveText(["Accounts are locked", "Export is slow"]);
  }

  await second.page.context().setOffline(true);
  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });
  await createWorkItem(request, workspace, owner, { listId, title: "Help is empty" });
  await expect(titles(first.page)).toHaveText([
    "Export is slow",
    "Help is empty",
    "Sign in is slow",
  ]);
  await expect(titles(second.page)).toHaveText(["Accounts are locked", "Export is slow"]);
  await second.page.context().setOffline(false);
  await expect(titles(second.page)).toHaveText([
    "Export is slow",
    "Help is empty",
    "Sign in is slow",
  ]);
  await expect(second.page.getByText("3 work items", { exact: true })).toBeVisible();
});
