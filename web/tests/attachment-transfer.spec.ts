import { createServer } from "node:http";

import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import {
  TRANSFERS,
  attachmentsOf,
  chooseFiles,
  readAttachments,
  saveFile,
} from "./support/attachments";
import { storageUrl } from "./support/environment";
import { createItemIn, createPlace } from "./support/itemLifecycle";
import { submitSignInForm } from "./support/signIn";

// Every arrangement of addresses runs these, because each has a storage host of its own.

const NAME = "Résumé 2026.png";
/** Each value that a byte can have, in 1 MB, which reveals any conversion on the way. */
const BYTES = Buffer.alloc(
  1024 * 1024,
  Uint8Array.from({ length: 256 }, (_, value) => value),
);

/** Opens "Ship it" as the owner of its workspace. */
async function openNewItem(page: Page, request: APIRequestContext) {
  const owner = await createUser(request, ["user"]);
  const place = await createPlace(request, owner);
  const item = await createItemIn(request, place, "Ship it");
  await page.goto(`/${place.workspace.slug}/work-items/ATL-1`);
  await submitSignInForm(page, owner);
  return { place, item };
}

/** Starts a server that takes the first bytes of each request and then breaks the connection. */
async function startBreakingStore() {
  let receivedBytes = 0;
  const server = createServer((request) => {
    request.once("data", (chunk: Buffer) => {
      receivedBytes += chunk.length;
      request.socket.destroy();
    });
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  const address = server.address();
  if (!address || typeof address === "string") throw new Error("The server has no port");
  return {
    url: `http://127.0.0.1:${address.port}/`,
    receivedBytes: () => receivedBytes,
    close: () => server.close(),
  };
}

test("sends a file from the browser to the storage and gets the same bytes back", async ({
  page,
  request,
  browser,
}) => {
  await openNewItem(page, request);
  const { files, choose, downloadOf } = attachmentsOf(page);
  const signed: URL[] = [];
  page.on("request", (sent) => {
    if (sent.url().startsWith(storageUrl)) signed.push(new URL(sent.url()));
  });

  await chooseFiles(page, choose, [{ name: NAME, mimeType: "image/png", buffer: BYTES }]);
  await expect(files).toHaveCount(1);
  await expect(files).toContainText("1 MB");
  const saved = await saveFile(page, downloadOf(NAME));

  expect(saved.name).toBe(NAME);
  expect(saved.bytes.equals(BYTES)).toBe(true);
  const objects = [...new Set(signed.map(({ origin, pathname }) => origin + pathname))];
  expect(objects).toHaveLength(2);
  const stranger = await browser.newPage();
  const [upload = "", stored = ""] = objects;
  expect((await stranger.goto(upload))?.status()).toBe(403);
  expect((await stranger.goto(stored))?.status()).toBe(403);
  await stranger.close();
});

test("sends all bytes again after a connection that broke off in the middle", async ({
  page,
  request,
}) => {
  const { place, item } = await openNewItem(page, request);
  const { files, uploads, choose, downloadOf } = attachmentsOf(page);
  const broken = await startBreakingStore();
  await page.route(TRANSFERS, (route) => route.continue({ url: broken.url }), { times: 1 });
  await chooseFiles(page, choose, [{ name: NAME, mimeType: "image/png", buffer: BYTES }]);
  await expect(uploads.getByRole("alert")).toContainText("The transfer was interrupted.");
  const received = broken.receivedBytes();
  expect(received).toBeGreaterThan(0);
  expect(received).toBeLessThan(BYTES.length);

  await uploads.getByRole("button", { name: "Try again" }).click();

  await expect(files).toHaveCount(1);
  await expect(uploads).toHaveCount(0);
  const saved = await saveFile(page, downloadOf(NAME));
  expect(saved.name).toBe(NAME);
  expect(saved.bytes.equals(BYTES)).toBe(true);
  expect((await readAttachments(request, place, item)).items).toHaveLength(1);
  broken.close();
});
