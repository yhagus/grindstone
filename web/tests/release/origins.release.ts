import { readFile, writeFile } from "node:fs/promises";

import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { createUser, newAccount, uniqueEmail } from "../support/accounts";
import { attachmentsOf, chooseFiles, saveFile } from "../support/attachments";
import { openUserMenu } from "../support/dashboards";
import { administrator, storageUrl } from "../support/environment";
import { createItemIn, createPlace } from "../support/itemLifecycle";
import type { WorkPlace } from "../support/itemLifecycle";
import { expectSignedOutForGood } from "../support/session";
import { submitSignInForm } from "../support/signIn";
import { changeWorkItem } from "../support/workItems";
import { changeRole, readRole } from "../support/workspaceRoles";

const ui = "https://app.grindstone.test:8000";
const api = process.env.E2E_PUBLIC_API ?? "";
const split = api !== ui;

// Resolve only within this browser. Each deployment has private, ephemeral host ports.
const web = process.env.E2E_WEB_PROXY;
const files = process.env.E2E_FILE_PROXY;
test.use({
  baseURL: ui,
  launchOptions: {
    args: [
      "--no-proxy-server",
      `--ignore-certificate-errors-spki-list=${process.env.E2E_PROXY_KEYS}`,
      `--host-resolver-rules=MAP app.grindstone.test ${web}, MAP api.grindstone.test ${web}, MAP files.grindstone.test ${files}`,
    ],
  },
});

test(`issues a local invitation on the ${split ? "split" : "single"} origin`, async ({
  page,
  browser,
}) => {
  await page.goto("/login?redirect=/admin/invitations");
  await submitSignInForm(page, administrator);
  await expect(page.getByRole("heading", { name: "Invitations", level: 1 })).toBeVisible({
    timeout: 20_000,
  });
  const email = uniqueEmail();
  await page.getByLabel("Email").fill(email);
  await page.getByRole("button", { name: "Create invitation" }).click();
  const link = new URL(await page.getByRole("textbox", { name: "Invitation link" }).inputValue());
  expect(link.origin + link.pathname).toBe(ui + "/accept-invitation");
  expect(link.hash.startsWith("#token=")).toBe(true);
  const colleague = await browser.newPage();
  await colleague.goto(link.href);
  await colleague.getByLabel("Name").fill("Grace Hopper");
  await colleague.getByLabel("Password").fill("first-password");
  await colleague.getByRole("button", { name: "Create account" }).click();
  await expect(colleague.getByRole("heading", { name: "Staff dashboard" })).toBeVisible({
    timeout: 20_000,
  });
  await colleague.close();
});

async function retainedWork(request: APIRequestContext) {
  const path = process.env.E2E_ORIGIN_STATE ?? "";
  if (split) {
    const { workspace, email }: { workspace: WorkPlace["workspace"]; email: string } = JSON.parse(
      await readFile(path, "utf8"),
    );
    const owner = { ...newAccount(), email };
    expect((await readRole(request, workspace, owner, "Reviewers")).preset).toBe("member");
    return { workspace, owner };
  }
  const owner = await createUser(request, ["user"]);
  const place = await createPlace(request, owner);
  const { workspace } = place;
  await createItemIn(request, place, "Review the build");
  await changeRole(request, workspace, owner, "Member", { name: "Reviewers" });
  await writeFile(path, JSON.stringify({ workspace, email: owner.email }));
  return { workspace, owner };
}

async function privateTransfer(page: Page, request: APIRequestContext) {
  const { choose, downloadOf } = attachmentsOf(page);
  const name = split ? "second.txt" : "first.txt";
  const buffer = Buffer.from("Review\r\nBerkas ✓\n");
  if (split)
    expect((await saveFile(page, downloadOf("first.txt"))).bytes.equals(buffer)).toBe(true);
  const transfers: string[] = [];
  page.on("request", (sent) => {
    const url = new URL(sent.url());
    if (
      url.origin === "https://files.grindstone.test:9000" &&
      url.searchParams.has("X-Amz-Signature")
    ) {
      transfers.push(sent.method());
    }
  });
  await chooseFiles(page, choose, [{ name, mimeType: "text/plain", buffer }]);
  await expect(downloadOf(name)).toBeVisible({ timeout: 20_000 });
  const download = page.waitForResponse(
    (r) =>
      r.url().startsWith("https://files.grindstone.test:9000/") && r.request().method() === "GET",
  );
  const saved = await saveFile(page, downloadOf(name));
  expect(saved.name).toBe(name);
  expect(saved.bytes.equals(buffer)).toBe(true);
  expect(transfers).toEqual(["PUT", "GET"]);
  const unsigned = new URL((await download).url());
  expect((await request.get(storageUrl + unsigned.pathname)).status()).toBe(403);
}

test(`reloads, follows live changes, transfers private bytes and signs out on the ${split ? "split" : "single"} origin`, async ({
  page,
  request,
}) => {
  const { workspace, owner } = await retainedWork(request);
  const path = `/${workspace.slug}/work-items/ATL-1`;
  await page.goto(path);
  await submitSignInForm(page, owner);
  const initial = split ? "Build checked" : "Review the build";
  await expect(page.getByRole("heading", { name: initial })).toBeVisible({ timeout: 20_000 });
  const refresh = page.waitForResponse(
    (r) => r.url() === api + "/api/v1/auth/refresh" && r.request().method() === "POST",
  );
  let subscribed = false;
  page.on("websocket", (socket) => {
    if (socket.url() === api.replace(/^http/, "ws") + "/api/v1/live") {
      socket.on("framereceived", (frame) => {
        if (frame.payload.toString().includes('"subscribed"')) subscribed = true;
      });
    }
  });
  await page.reload();
  expect((await refresh).status()).toBe(200);
  await expect(page).toHaveURL(ui + path);
  await expect(page.getByRole("heading", { name: initial })).toBeVisible({ timeout: 20_000 });
  await expect.poll(() => subscribed, { timeout: 20_000 }).toBe(true);
  const title = split ? "Ready to deliver" : "Build checked";
  await changeWorkItem(request, workspace, owner, "ATL-1", { title });
  await expect(page.getByRole("heading", { name: title })).toBeVisible({ timeout: 20_000 });
  await privateTransfer(page, request);
  await openUserMenu(page);
  const logout = page.waitForResponse(
    (r) => r.url() === api + "/api/v1/auth/logout" && r.request().method() === "POST",
  );
  await page.getByRole("button", { name: "Sign out" }).click();
  expect((await logout).status()).toBe(204);
  await expectSignedOutForGood(page);
});
