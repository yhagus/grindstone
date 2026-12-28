import { rm, truncate, writeFile } from "node:fs/promises";

import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import {
  ATTACHMENT_LANGUAGES,
  ENGLISH,
  TRANSFERS,
  attachFile,
  attachmentsOf,
  cancelElsewhere,
  chooseFiles,
  dropFiles,
  holdTransfers,
  readAttachments,
  replaceLimits,
  saveFile,
  textFile,
  watchUploads,
} from "./support/attachments";
import { findFaintParts } from "./support/contrast";
import {
  archiveWorkItem,
  createItemIn,
  createPlace,
  trashAndRestoreWorkItem,
} from "./support/itemLifecycle";
import { blockLiveLine } from "./support/liveUpdates";
import { savePreferences } from "./support/preferences";
import { holdAnswer, readCache } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import { addMemberWith, assignRoles, grantOf } from "./support/workspaceRoles";

const CONFIRMATIONS = "**/attachments/*/confirmation";
/** What the API answers while the object storage is down. */
const OUTAGE = { errorCode: "SERVICE_UNAVAILABLE", message: "Service unavailable" };

/** Creates "ATL-1: Ship it" in a workspace of a new user. */
async function createItem(request: APIRequestContext) {
  const owner = await createUser(request, ["user"]);
  const place = await createPlace(request, owner);
  return { owner, place, item: await createItemIn(request, place, "Ship it") };
}

async function openItem(
  page: Page,
  account: Account,
  slug: string,
  text: (typeof ATTACHMENT_LANGUAGES)[number] = ENGLISH,
): Promise<void> {
  await page.goto(`/${slug}/work-items/ATL-1`);
  await submitSignInForm(page, account, text);
  await expect(page.getByRole("heading", { name: "Ship it" })).toBeVisible();
}

for (const text of ATTACHMENT_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("attaches a file and says who did it and when", async ({ page, request }) => {
      const { owner, place } = await createItem(request);
      await openItem(page, owner, place.workspace.slug, text);
      const { section, files, uploads, choose, entries } = attachmentsOf(page, text);
      await expect(section).toContainText(text.none);
      await expect(section).toContainText(text.largest);

      await chooseFiles(page, choose, [textFile("notes.txt")]);

      await expect(files).toHaveCount(1);
      await expect(files).toContainText("notes.txt");
      await expect(files).toContainText(text.locale === "en-US" ? "11 bytes" : "11 byte");
      await expect(files).toContainText(text.by);
      const time = await files.getByRole("time").getAttribute("datetime");
      expect(Math.abs(Date.now() - Date.parse(time ?? ""))).toBeLessThan(60_000);
      await expect(section.getByRole("status")).toHaveText([text.attached("notes.txt")]);
      await expect(uploads).toHaveCount(0);
      await expect(entries).toHaveCount(1);
      await expect(entries).toContainText("Grace Hopper");
      await expect(entries).toContainText("notes.txt");
      await expect(entries).not.toContainText("attachments");
    });

    test("refuses files that do not fit before any request", async ({
      page,
      request,
    }, testInfo) => {
      const { owner, place } = await createItem(request);
      await replaceLimits(page, { availableBytes: 8 });
      await openItem(page, owner, place.workspace.slug, text);
      const { files, uploads, choose } = attachmentsOf(page, text);
      const requests = watchUploads(page);
      const huge = testInfo.outputPath("huge.txt");
      await writeFile(huge, "");
      await truncate(huge, 100 * 1024 * 1024 + 1);

      const program = { ...textFile("tool.exe"), mimeType: "application/x-msdownload" };
      await chooseFiles(page, choose, [program, textFile("notes.txt")]);
      await chooseFiles(page, choose, [huge]);

      await expect(uploads.getByRole("alert")).toHaveText([
        text.typeRefused,
        text.noRoom,
        text.tooLarge,
      ]);
      await rm(huge);
      await uploads.first().getByRole("button", { name: text.dismiss }).click();
      await expect(uploads).toHaveCount(2);
      await expect(uploads.first()).toContainText("notes.txt");
      await expect(files).toHaveCount(0);
      expect(requests).toEqual([]);
    });

    test("continues an interrupted transfer without a second attachment", async ({
      page,
      request,
    }) => {
      const { owner, place, item } = await createItem(request);
      await openItem(page, owner, place.workspace.slug, text);
      const { files, uploads, choose, entries } = attachmentsOf(page, text);
      const requests = watchUploads(page);
      await page.route(TRANSFERS, (route) => route.abort());
      await chooseFiles(page, choose, [textFile("notes.txt")]);
      await expect(uploads.getByRole("alert")).toHaveText(text.interrupted);

      await page.unroute(TRANSFERS);
      await uploads.getByRole("button", { name: `${text.retry}: notes.txt` }).click();

      await expect(files).toHaveCount(1);
      await expect(uploads).toHaveCount(0);
      await expect(entries).toHaveCount(1);
      expect(requests).toEqual(["reservation", "transfer", "link", "transfer", "confirmation"]);
      expect((await readAttachments(request, place, item)).items).toHaveLength(1);
    });

    test("gives the room back when the user cancels", async ({ page, request }) => {
      const { owner, place, item } = await createItem(request);
      const before = await readAttachments(request, place, item);
      await openItem(page, owner, place.workspace.slug, text);
      const { section, files, uploads, choose } = attachmentsOf(page, text);
      const transfers = await holdTransfers(page);
      await chooseFiles(page, choose, [textFile("notes.txt")]);
      const bar = uploads.getByRole("progressbar");
      await expect(bar).toHaveAttribute("aria-valuenow", /^\d+$/);
      await expect.poll(transfers.count).toBe(1);
      const during = await readAttachments(request, place, item);
      expect((before.limits?.availableBytes ?? 0) - (during.limits?.availableBytes ?? 0)).toBe(11);

      await uploads.getByRole("button", { name: `${text.cancel}: notes.txt` }).press("Enter");

      await expect(section.getByRole("status")).toHaveText([text.cancelled("notes.txt")]);
      await expect(section.getByRole("group", { name: text.title })).toBeFocused();
      await expect(uploads).toHaveCount(0);
      await expect(files).toHaveCount(0);
      const after = await readAttachments(request, place, item);
      expect(after).toMatchObject({ items: [], limits: before.limits });
    });

    test("only asks again when the answer to the confirmation got lost", async ({
      page,
      request,
    }) => {
      const { owner, place, item } = await createItem(request);
      // A live message would show the file before anybody can try again.
      await blockLiveLine(page);
      await openItem(page, owner, place.workspace.slug, text);
      const { files, uploads, choose, entries } = attachmentsOf(page, text);
      const requests = watchUploads(page);
      await page.route(CONFIRMATIONS, async (route) => {
        expect((await route.fetch()).status()).toBe(200);
        await route.abort();
      });
      await chooseFiles(page, choose, [textFile("notes.txt")]);
      await expect(uploads.getByRole("alert")).toHaveText(text.unknown);

      await page.unroute(CONFIRMATIONS);
      await uploads.getByRole("button", { name: text.retry }).click();

      await expect(files).toHaveCount(1);
      await expect(uploads).toHaveCount(0);
      await expect(entries).toHaveCount(1);
      expect(requests).toEqual(["reservation", "transfer", "confirmation", "confirmation"]);
      expect((await readAttachments(request, place, item)).items).toHaveLength(1);
    });

    test("explains a refusal of the API", async ({ page, request }) => {
      const { owner, place } = await createItem(request);
      await openItem(page, owner, place.workspace.slug, text);
      const { uploads, choose } = attachmentsOf(page, text);
      await page.route(/\/attachments$/, (route) =>
        route.request().method() === "POST"
          ? route.fulfill({
              status: 409,
              json: { errorCode: "ATTACHMENT_QUOTA_EXCEEDED", message: "No room" },
            })
          : route.fallback(),
      );

      await chooseFiles(page, choose, [textFile("notes.txt")]);

      await expect(uploads.getByRole("alert")).toHaveText(text.quotaExceeded);
    });

    test("starts anew after the reservation ended", async ({ page, request }) => {
      const { owner, place, item } = await createItem(request);
      await openItem(page, owner, place.workspace.slug, text);
      const { files, uploads, choose } = attachmentsOf(page, text);
      const requests = watchUploads(page);
      await page.route(CONFIRMATIONS, async (route) => {
        await cancelElsewhere(request, place, item, route.request().url().split("/").at(-2) ?? "");
        await route.continue();
      });
      await chooseFiles(page, choose, [textFile("notes.txt")]);
      await expect(uploads.getByRole("alert")).toHaveText(text.expired);

      await page.unroute(CONFIRMATIONS);
      await uploads.getByRole("button", { name: text.retry }).click();

      await expect(files).toHaveCount(1);
      expect(requests).toEqual([
        "reservation",
        "transfer",
        "confirmation",
        "reservation",
        "transfer",
        "confirmation",
      ]);
    });

    test("asks before an upload is left, and does not take it to another work item", async ({
      page,
      request,
    }) => {
      const { owner, place, item } = await createItem(request);
      await createItemIn(request, place, "Write it down");
      await page.goto(`/${place.workspace.slug}/work-items?item=ATL-1`);
      await submitSignInForm(page, owner, text);
      const { files, uploads, choose } = attachmentsOf(page, text);
      const transfers = await holdTransfers(page);
      await chooseFiles(page, choose, [textFile("notes.txt")]);
      await expect.poll(transfers.count).toBe(1);

      const closing = page.waitForEvent("dialog");
      await page.close({ runBeforeUnload: true });
      const warning = await closing;
      expect(warning.type()).toBe("beforeunload");
      await warning.dismiss();

      const other = page.getByRole("main").getByRole("link", { name: "Write it down" });
      await other.click();
      const question = page.getByRole("dialog", { name: text.leaveQuestion });
      await question.getByRole("button", { name: text.stay }).click();
      await expect(uploads).toHaveCount(1);
      await other.click();
      await question.getByRole("button", { name: text.leave }).click();

      await expect(page.getByRole("heading", { name: "Write it down" })).toBeVisible();
      await expect(choose).toBeVisible();
      await expect(uploads).toHaveCount(0);
      await expect(files).toHaveCount(0);
      await expect
        .poll(async () => (await readAttachments(request, place, item)).limits?.availableBytes)
        .toBe(10_737_418_240);
    });

    test("lets a reader save files but not add any, and nothing after a revocation", async ({
      page,
      request,
    }) => {
      const { place, item } = await createItem(request);
      await attachFile(request, place, item, textFile("notes.txt"));
      const reader = await createUser(request, ["user"]);
      await addMemberWith(request, place.workspace, place.owner, reader, [
        grantOf("folder.view"),
        grantOf("work_item.view"),
      ]);
      await openItem(page, reader, place.workspace.slug, text);
      const { section, files, choose, downloadOf } = attachmentsOf(page, text);
      await expect(files).toHaveCount(1);
      await expect(choose).toHaveCount(0);
      await expect(section).not.toContainText(text.allowedTypes);
      const saved = await saveFile(page, downloadOf("notes.txt"));
      expect(saved).toEqual({ name: "notes.txt", bytes: Buffer.from("Known bytes") });

      await assignRoles(request, place.workspace, place.owner, reader, []);
      const refusal = page.waitForResponse((response) => response.url().endsWith("/download-link"));
      await downloadOf("notes.txt").click();

      expect((await refusal).status()).toBe(404);
      await expect(page.getByRole("heading", { name: text.itemGone })).toBeVisible();
      await expect(files).toHaveCount(0);
    });

    test("offers only downloads for an archived work item", async ({ page, request }) => {
      const { owner, place, item } = await createItem(request);
      await attachFile(request, place, item, textFile("notes.txt"));
      await archiveWorkItem(request, place, item);
      await openItem(page, owner, place.workspace.slug, text);
      const { choose, downloadOf } = attachmentsOf(page, text);

      const saved = await saveFile(page, downloadOf("notes.txt"));

      expect(saved.bytes.toString()).toBe("Known bytes");
      await expect(choose).toHaveCount(0);
    });

    test("brings the file back with a work item from the Trash", async ({ page, request }) => {
      const { owner, place, item } = await createItem(request);
      await attachFile(request, place, item, textFile("notes.txt"));
      await trashAndRestoreWorkItem(request, place, item);
      await openItem(page, owner, place.workspace.slug, text);

      const saved = await saveFile(page, attachmentsOf(page, text).downloadOf("notes.txt"));

      expect(saved).toEqual({ name: "notes.txt", bytes: Buffer.from("Known bytes") });
    });

    test("says when the storage does not answer a download, which can be tried again", async ({
      page,
      request,
    }) => {
      const { owner, place, item } = await createItem(request);
      await attachFile(request, place, item, textFile("notes.txt"));
      await openItem(page, owner, place.workspace.slug, text);
      const { section, files, downloadOf } = attachmentsOf(page, text);
      await page.route(
        "**/download-link",
        (route) => route.fulfill({ status: 503, json: OUTAGE }),
        { times: 1 },
      );
      await downloadOf("notes.txt").click();
      await expect(files.getByRole("alert")).toHaveText(text.outage);
      await expect(section.getByRole("status")).toHaveText([""]);

      const saved = await saveFile(page, downloadOf("notes.txt"));

      expect(saved).toEqual({ name: "notes.txt", bytes: Buffer.from("Known bytes") });
      await expect(section.getByRole("alert")).toHaveCount(0);
      await expect(section.getByRole("status")).toHaveText([text.saving("notes.txt")]);
    });
  });
}

test("shows the truth when the user cancels during the confirmation", async ({ page, request }) => {
  const { owner, place } = await createItem(request);
  // A live message would show the file before anybody can cancel.
  await blockLiveLine(page);
  await openItem(page, owner, place.workspace.slug);
  const { section, files, uploads, choose, entries } = attachmentsOf(page);
  const confirmation = await holdAnswer(page, CONFIRMATIONS);
  await chooseFiles(page, choose, [textFile("notes.txt")]);
  await confirmation.answered;
  await expect(uploads).toContainText("Checking the file");

  await uploads.getByRole("button", { name: "Cancel: notes.txt" }).click();

  await expect(section.getByRole("status")).toHaveText(["Attached: notes.txt"]);
  await expect(files).toHaveCount(1);
  await expect(uploads).toHaveCount(0);
  await expect(entries).toHaveCount(1);
  confirmation.release();
  await expect(files).toHaveCount(1);
});

test("keeps what the user types while a confirmation takes its time", async ({ page, request }) => {
  const { owner, place } = await createItem(request);
  await openItem(page, owner, place.workspace.slug);
  const { files, choose, downloadOf, entries } = attachmentsOf(page);
  const confirmation = await holdAnswer(page, CONFIRMATIONS);
  await chooseFiles(page, choose, [textFile("notes.txt", "Delayed bytes")]);
  await confirmation.answered;
  const title = page.getByRole("textbox", { name: "Title" });
  await title.fill("Ship it soon");

  confirmation.release();

  await expect(files).toHaveCount(1);
  await expect(entries).toHaveCount(1);
  await expect(title).toHaveValue("Ship it soon");
  await expect(title).toBeFocused();
  const saved = await saveFile(page, downloadOf("notes.txt"));
  expect(saved).toEqual({ name: "notes.txt", bytes: Buffer.from("Delayed bytes") });
  await expect(page.getByRole("heading", { name: "Ship it soon" })).toBeAttached();
});

test("shows a file that somebody else attaches while the work item is open", async ({
  page,
  request,
}) => {
  const { owner, place, item } = await createItem(request);
  const member = await createUser(request, ["user"]);
  await addMemberWith(request, place.workspace, owner, member, [
    grantOf("work_item.view"),
    grantOf("work_item.view_field"),
  ]);
  await openItem(page, member, place.workspace.slug);
  const { files, entries } = attachmentsOf(page);
  await expect(files).toHaveCount(0);

  await attachFile(request, place, item, textFile("notes.txt"));

  await expect(files).toHaveCount(1);
  await expect(files).toContainText("notes.txt");
  await expect(entries).toHaveCount(1);
});

test("says when the storage does not answer, and does not send the bytes again", async ({
  page,
  request,
}) => {
  const { owner, place } = await createItem(request);
  await openItem(page, owner, place.workspace.slug);
  const { files, uploads, choose } = attachmentsOf(page);
  const requests = watchUploads(page);
  await page.route(CONFIRMATIONS, (route) => route.fulfill({ status: 503, json: OUTAGE }), {
    times: 1,
  });
  await chooseFiles(page, choose, [textFile("notes.txt")]);
  await expect(uploads.getByRole("alert")).toHaveText(ENGLISH.outage);

  await uploads.getByRole("button", { name: "Try again" }).click();

  await expect(files).toHaveCount(1);
  expect(requests).toEqual(["reservation", "transfer", "confirmation", "confirmation"]);
});

test("takes dropped files, also without a type from the browser", async ({ page, request }) => {
  const { owner, place } = await createItem(request);
  await openItem(page, owner, place.workspace.slug);
  const { section, files, uploads, choose } = attachmentsOf(page);
  // Nothing takes files before the section is loaded.
  await expect(choose).toBeVisible();
  const typeless = { mimeType: "", buffer: Buffer.from("# Plan") };

  await dropFiles(page, section.getByRole("group", { name: "Attachments" }), [
    { name: "plan.MD", ...typeless },
    { name: "LICENSE", ...typeless },
  ]);

  await expect(files).toHaveCount(1);
  await expect(files).toContainText("plan.MD");
  await expect(uploads).toHaveCount(1);
  await expect(uploads).toContainText("LICENSE");
  await expect(uploads.getByRole("alert")).toHaveText(ENGLISH.typeRefused);
});

test("sends at most three files at once", async ({ page, request }) => {
  const { owner, place } = await createItem(request);
  await openItem(page, owner, place.workspace.slug);
  const { files, uploads, choose } = attachmentsOf(page);
  const transfers = await holdTransfers(page);
  const names = ["1.txt", "2.txt", "3.txt", "4.txt", "5.txt"];
  await chooseFiles(
    page,
    choose,
    names.map((name) => textFile(name)),
  );
  await expect(uploads.getByRole("progressbar")).toHaveCount(3);
  await expect(uploads.filter({ hasText: "Waiting for other uploads" })).toHaveCount(2);
  await expect.poll(transfers.count).toBe(3);

  transfers.release();

  await expect(files).toHaveCount(5);
  await expect(uploads).toHaveCount(0);
  expect(transfers.count()).toBe(5);
});

test("archives a work item with an upload that failed", async ({ page, request }) => {
  const { owner, place } = await createItem(request);
  await openItem(page, owner, place.workspace.slug);
  const { uploads, choose } = attachmentsOf(page);
  await page.route(TRANSFERS, (route) => route.abort());
  await chooseFiles(page, choose, [textFile("notes.txt")]);
  await expect(uploads.getByRole("alert")).toHaveText(ENGLISH.interrupted);

  await page.getByRole("button", { name: "Archive", exact: true }).click();
  await page
    .getByRole("dialog", { name: "Archive ATL-1" })
    .getByRole("button", { name: "Archive", exact: true })
    .click();

  await expect(page.getByText("This work item was archived on")).toBeVisible();
});

test("leaves an upload that failed without a question and gives its room back", async ({
  page,
  request,
}) => {
  const { owner, place, item } = await createItem(request);
  await createItemIn(request, place, "Write it down");
  await page.goto(`/${place.workspace.slug}/work-items?item=ATL-1`);
  await submitSignInForm(page, owner);
  const { uploads, choose } = attachmentsOf(page);
  await page.route(TRANSFERS, (route) => route.abort());
  await chooseFiles(page, choose, [textFile("notes.txt")]);
  await expect(uploads.getByRole("alert")).toHaveText(ENGLISH.interrupted);
  expect((await readAttachments(request, place, item)).limits?.availableBytes).toBe(10_737_418_229);

  await page.getByRole("main").getByRole("link", { name: "Write it down" }).click();

  await expect(page.getByRole("heading", { name: "Write it down" })).toBeVisible();
  await expect
    .poll(async () => (await readAttachments(request, place, item)).limits?.availableBytes)
    .toBe(10_737_418_240);
});

test("says that an installation without object storage takes no files", async ({
  page,
  request,
}) => {
  const { owner, place } = await createItem(request);
  await replaceLimits(page);
  await openItem(page, owner, place.workspace.slug);
  const { section, choose } = attachmentsOf(page);

  await expect(section).toContainText("Files cannot be added here");
  await expect(choose).toHaveCount(0);
});

test("keeps signed addresses out of the page, the console and the storage", async ({
  page,
  request,
}) => {
  const { owner, place } = await createItem(request);
  await openItem(page, owner, place.workspace.slug);
  const { files, uploads, choose, downloadOf } = attachmentsOf(page);
  const logged: string[] = [];
  page.on("console", (message) => logged.push(message.text()));
  page.on("pageerror", (error) => logged.push(String(error)));
  const signed: string[] = [];
  const credentials: (string | undefined)[] = [];
  page.on("request", async (sent) => {
    if (!sent.url().includes("X-Amz-Signature")) return;
    signed.push(sent.url());
    const { authorization, cookie } = await sent.allHeaders();
    credentials.push(authorization, cookie);
  });
  await page.route(TRANSFERS, (route) => route.abort(), { times: 1 });
  await chooseFiles(page, choose, [textFile("notes.txt")]);
  await expect(uploads.getByRole("alert")).toBeVisible();
  const failed = await page.content();
  await uploads.getByRole("button", { name: "Try again" }).click();
  await expect(files).toHaveCount(1);
  await saveFile(page, downloadOf("notes.txt"));

  expect(signed).toHaveLength(3);
  expect(credentials.filter(Boolean)).toEqual([]);
  const stored = await page.evaluate(() =>
    JSON.stringify([{ ...localStorage }, { ...sessionStorage }, history.state]),
  );
  const shown = [failed, await page.content(), stored, await readCache(page), page.url()];
  expect([...shown, ...logged].join("\n")).not.toContain("X-Amz-");
});

test.describe("on a dark phone", () => {
  test.use({ viewport: { width: 360, height: 740 }, hasTouch: true });

  test("stays readable, within the screen and large enough to touch", async ({ page, request }) => {
    const { owner, place, item } = await createItem(request);
    await savePreferences(request, owner, { theme: "dark" });
    await attachFile(request, place, item, textFile(`${"a-long-name-".repeat(12)}.txt`));
    await openItem(page, owner, place.workspace.slug);
    const { section, files, uploads, choose } = attachmentsOf(page);
    await expect(files).toHaveCount(1);
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    await page.route(TRANSFERS, (route) => route.abort());
    await chooseFiles(page, choose, [textFile("notes.txt")]);
    await expect(uploads.getByRole("alert")).toBeVisible();

    await choose.press("Tab");
    await section.evaluate((element) => element.setAttribute("data-checked", ""));
    const faint = await findFaintParts(page, "[data-checked]");
    // The input behind the button is never shown, so it has no border.
    expect(faint.filter(({ part }) => part !== "border of ")).toEqual([]);
    const buttons = section.getByRole("button");
    await expect(buttons).toHaveCount(5);
    const heights = await buttons.evaluateAll((all) =>
      all.map((button) => button.getBoundingClientRect().height),
    );
    expect(Math.min(...heights)).toBeGreaterThanOrEqual(44);
    const width = await page.evaluate(() => document.documentElement.scrollWidth);
    expect(width).toBeLessThanOrEqual(360);
  });
});
