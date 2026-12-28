import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { createUser } from "./support/accounts";
import { chooseFiles, textFile, TRANSFERS } from "./support/attachments";
import { openLive } from "./support/boards";
import {
  changeComment,
  COMMENT_LANGUAGES,
  createComments,
  discussionOf,
  ENGLISH,
} from "./support/comments";
import { findFaintParts } from "./support/contrast";
import { createItemIn, createPlace } from "./support/itemLifecycle";
import { PHONE } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { holdAnswer } from "./support/session";
import { expectTouchTargets } from "./support/targets";

// `?comment=<ID>` in the address of a work item, and the discussion on a phone and in both themes.

/** How a phone shows it. Colors do not depend on the language, so one theme is enough for the second one. */
const PHONES = [
  { theme: "light", text: ENGLISH },
  { theme: "dark", text: ENGLISH },
  { theme: "light", text: COMMENT_LANGUAGES[1] },
] as const;

/** The thread "Topic 0;" has 30 replies and is older than the 24 others. */
async function createLongDiscussion(request: APIRequestContext) {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const workplace = await createPlace(request, ada);
  const place = { ...workplace, item: await createItemIn(request, workplace, "Ship it") };
  const topics = Array.from({ length: 25 }, (_, index) => `Topic ${index};`);
  const [first] = await createComments(request, place, ada, topics);
  const answers = Array.from({ length: 30 }, (_, index) => `Answer ${index};`);
  const replies = await createComments(request, place, ada, answers, first?.id);
  const path = `/${place.workspace.slug}/work-items`;
  return { ada, place, path, linkedId: replies[14]?.id ?? "" };
}

for (const text of COMMENT_LANGUAGES) {
  test(`a link leads to an old reply and says when it is gone, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { ada, place, path, linkedId } = await createLongDiscussion(request);
    const { page } = await openLive(browser, ada, `${path}/ATL-1?comment=${linkedId}`, text);
    const view = discussionOf(page, text);
    const linked = view.comment("Answer 14;");
    await expect(linked).toBeFocused();
    await expect(linked).toBeInViewport();
    await expect(linked).toContainText(text.linked);
    await expect(view.section.getByText(/^Answer \d+;$/)).toHaveCount(21);
    await view.later.click();
    await view.earlier.click();
    await expect(view.section.getByText(/^Answer \d+;$/)).toHaveCount(30);
    await expect(view.comment("Topic 0;")).toHaveCount(1);

    await changeComment(request, place, ada, "DELETE", linkedId);
    await expect(view.section.getByText(text.broken)).toBeVisible();
    await expect(linked).toHaveCount(0);
    await expect(view.comments.first()).toContainText("Topic 24;");
    await page.goto(`${path}/ATL-1?comment=nonsense`);
    await expect(view.section.getByText(text.broken)).toBeVisible();
    await expect(view.comments).toHaveCount(20);
  });

  test(`asks before a linked thread is left while a file is on its way, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const ada = await createUser(request, ["user"], "Ada Lovelace");
    const workplace = await createPlace(request, ada);
    const place = {
      ...workplace,
      item: await createItemIn(request, workplace, "Ship it"),
    };
    const [comment] = await createComments(request, place, ada, ["Which port?"]);
    const path = `/${place.workspace.slug}/work-items/ATL-1`;
    const { page } = await openLive(browser, ada, path, text);
    const linkedPath = `${path}?comment=${comment?.id}`;
    // Without another load of the application, so that Back stays in it.
    await page.evaluate((to) => void window.useNuxtApp().$router.push(to), linkedPath);
    const view = discussionOf(page, text);
    const closeLink = view.section.getByRole("button", {
      name: text.closeLink,
    });
    await expect(closeLink).toBeVisible();
    await view.section.getByRole("button", { name: text.reply, exact: true }).click();
    const attach = view.section.getByRole("button", { name: text.attach });
    const question = page.getByRole("dialog", { name: text.leaveQuestion });

    const first = await holdAnswer(page, TRANSFERS);
    await chooseFiles(page, attach, [textFile("notes.txt")]);
    await first.answered;
    await closeLink.click();
    await expect(question).toContainText(text.uploadsLost);
    await question.getByRole("button", { name: text.stay }).click();
    await expect(closeLink).toBeFocused();
    // Back leads away from the thread too.
    await page.goBack();
    await question.getByRole("button", { name: text.stay }).click();
    await expect(page).toHaveURL(linkedPath);
    first.release();
    await expect(
      view.newReply.getByRole("button", { name: text.download("notes.txt") }),
    ).toBeVisible();

    const second = await holdAnswer(page, TRANSFERS);
    await chooseFiles(page, attach, [textFile("later.txt")]);
    await second.answered;
    await closeLink.click();
    await question.getByRole("button", { name: text.leaveThread }).click();
    await expect(page).toHaveURL(path);
    await expect(closeLink).toHaveCount(0);
    await expect(view.newReply).toContainText("notes.txt");
    await expect(view.newReply).not.toContainText("later.txt");
  });
}

test("a link opens a comment beside a list, and belongs to that work item alone", async ({
  browser,
  request,
}) => {
  const { ada, place, path, linkedId } = await createLongDiscussion(request);
  await createItemIn(request, place, "Another one");
  const address = `${path}?item=ATL-1&comment=${linkedId}`;
  const { page } = await openLive(browser, ada, address, ENGLISH);
  const view = discussionOf(page);
  await expect(view.comment("Answer 14;")).toBeFocused();
  await expect(view.comment("Answer 14;")).toBeInViewport();
  await view.section.getByRole("button", { name: "Show the whole discussion" }).click();
  await expect(page).toHaveURL(new RegExp(`${path}\\?item=ATL-1$`));
  await expect(view.comments.first()).toContainText("Topic 24;");
  await expect(view.comment("Answer 14;")).toHaveCount(0);

  await page.goto(address);
  await expect(view.comment("Answer 14;")).toBeFocused();
  await page
    .getByRole("main")
    .getByRole("link", { name: /Another one/ })
    .click();
  await expect(page).toHaveURL(new RegExp(`${path}\\?item=ATL-2$`));
  await expect(view.section.getByText("Nobody has written anything yet.")).toBeVisible();
  await expect(view.section.getByText(/not available/)).toHaveCount(0);
});

for (const { theme, text } of PHONES) {
  test(`a discussion fits a phone and is readable in the ${theme} theme, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const ada = await createUser(request, ["user"], "Ada Lovelace");
    await savePreferences(request, ada, { theme });
    const workplace = await createPlace(request, ada);
    const place = { ...workplace, item: await createItemIn(request, workplace, "Ship it") };
    const [comment] = await createComments(request, place, ada, [`A long word ${"x".repeat(80)}`]);
    const [reply] = await createComments(request, place, ada, ["A reply"], comment?.id);
    await changeComment(request, place, ada, "PUT", `${comment?.id}/reactions/heart`);
    await changeComment(request, place, ada, "PUT", `${comment?.id}/pin`);
    await changeComment(request, place, ada, "PUT", `${comment?.id}/resolution`);
    const path = `/${place.workspace.slug}/work-items/ATL-1?comment=${reply?.id}`;
    const { page } = await openLive(browser, ada, path, text, {
      viewport: PHONE,
      hasTouch: true,
    });
    const view = discussionOf(page, text);
    await expect(view.comment("A reply")).toBeInViewport();
    await view.section.getByRole("button", { name: text.reply, exact: true }).click();
    await view.newReply.pressSequentially("On the way");

    await view.section.evaluate((section) => section.setAttribute("data-measured", ""));
    expect(await findFaintParts(page, "[data-measured]")).toEqual([]);
    await expectTouchTargets(view.section.getByRole("button"));
    const width = await page.evaluate(() => document.documentElement.scrollWidth);
    expect(width).toBe(PHONE.width);
    await page.screenshot({ path: test.info().outputPath("phone.png") });
    await view.send.click();
    await expect(view.comment("On the way")).toBeVisible();
  });
}
