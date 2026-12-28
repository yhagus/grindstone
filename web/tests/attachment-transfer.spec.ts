import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { attachmentsOf, chooseFiles, saveFile } from "./support/attachments";
import { storageUrl } from "./support/environment";
import { submitSignInForm } from "./support/signIn";
import { createWorkItem, createWorkPlace } from "./support/workItems";

// Every arrangement of addresses runs these, because each has a storage host of its own.

const NAME = "Résumé 2026.png";
/** Each value that a byte can have, in 1 MB, which reveals any conversion on the way. */
const BYTES = Buffer.alloc(
  1024 * 1024,
  Uint8Array.from({ length: 256 }, (_, value) => value),
);

test("sends a file from the browser to the storage and gets the same bytes back", async ({
  page,
  request,
  browser,
}) => {
  const owner = await createUser(request, ["user"]);
  const place = await createWorkPlace(request, owner);
  await createWorkItem(request, place, "Ship it");
  await page.goto(`/${place.workspace.slug}/work-items/ATL-1`);
  await submitSignInForm(page, owner);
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
