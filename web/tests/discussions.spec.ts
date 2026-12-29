import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { createUser } from "./support/accounts";
import { openLive } from "./support/boards";
import {
  changeComment,
  chooseAction,
  COMMENT_LANGUAGES,
  createComments,
  deleteComment,
  discussionOf,
  reactionAt,
  writeComment,
  writeReply,
} from "./support/comments";
import { createItemIn, createPlace } from "./support/itemLifecycle";
import { addMemberWith } from "./support/workspaceRoles";

// Threads, replies, reactions and their pages. What becomes of a text that somebody is typing is in
// discussion-drafts.spec.ts, and who may see and do what in discussion-access.spec.ts.

/** Creates "ATL-1: Ship it" with Ada, the owner of the workspace, and Ben, who may write comments. */
async function createDiscussion(request: APIRequestContext) {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const ben = await createUser(request, ["user"], "Ben Carter");
  const place = await createPlace(request, ada);
  await addMemberWith(request, place.workspace, ada, ben, [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
    "comment.create",
  ]);
  const item = await createItemIn(request, place, "Ship it");
  const path = `/${place.workspace.slug}/work-items/ATL-1`;
  return { ada, ben, place: { ...place, item }, path };
}

for (const text of COMMENT_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test("two people write, react and edit in two browsers", async ({ browser, request }) => {
      const { ada, ben, place, path } = await createDiscussion(request);
      const { page: adaPage } = await openLive(browser, ada, path, text);
      const { page: benPage } = await openLive(browser, ben, path, text);
      const adaView = discussionOf(adaPage, text);
      const benView = discussionOf(benPage, text);
      await expect(benView.section.getByText(text.none)).toBeVisible();

      // Formatting and a mention.
      await adaView.start.click();
      await expect(adaView.newComment).toBeFocused();
      await adaView.newComment.pressSequentially("Is **this** ready, @Ben");
      await adaPage.getByRole("listbox", { name: text.people }).getByRole("option").click();
      await adaView.newComment.press("ControlOrMeta+Enter");
      await expect(adaView.start).toBeFocused();
      const question = benView.comment("ready");
      await expect(question.locator("strong")).toHaveText("this");
      await expect(question).toContainText("ready, @Ben Carter");
      await expect(benView.entries(text.entries.commented)).toHaveCount(1);

      await writeReply(benPage, question, "Almost done", text);
      const answer = adaView.comment("Almost done");
      await expect(answer).toBeVisible();
      await writeReply(adaPage, adaView.comment("ready"), "Take your time", text);
      await expect(benView.comments).toHaveCount(3);

      // The same person reacts again in another tab, which counts once.
      await answer.getByRole("button", { name: text.react }).click();
      await adaPage.getByRole("button", { name: text.thumbsUp, exact: true }).click();
      await expect(reactionAt(benView.comment("Almost done"), text.thumbsUp, 1)).toBeVisible();
      const replyId = await answer.getAttribute("data-comment-id");
      await changeComment(request, place, ada, "PUT", `${replyId}/reactions/thumbs_up`);
      await expect(reactionAt(answer, text.thumbsUp, 1)).toHaveAttribute("aria-pressed", "true");
      await reactionAt(benView.comment("Almost done"), text.thumbsUp, 1).click();
      await expect(reactionAt(answer, text.thumbsUp, 2)).toBeVisible();
      await reactionAt(answer, text.thumbsUp, 2).click();
      await expect(reactionAt(benView.comment("Almost done"), text.thumbsUp, 1)).toBeVisible();

      await chooseAction(
        benPage,
        benView.comment("Almost done"),
        ben.name,
        text.actions.edit,
        text,
      );
      await expect(benView.edit).toBeFocused();
      await benView.edit.press("ControlOrMeta+a");
      await benView.edit.pressSequentially("Finished now");
      await benView.save.click();
      await expect(adaView.comment("Finished now")).toContainText(text.edited);
    });

    test("a resolved thread opens again, and replies outlive its first comment", async ({
      browser,
      request,
    }) => {
      const { ada, ben, place, path } = await createDiscussion(request);
      const [first] = await createComments(request, place, ada, ["Is it ready"]);
      await createComments(request, place, ben, ["Finished now"], first?.id);
      await createComments(request, place, ada, ["Take your time"], first?.id);
      const { page: adaPage } = await openLive(browser, ada, path, text);
      const { page: benPage } = await openLive(browser, ben, path, text);
      const adaView = discussionOf(adaPage, text);
      const benView = discussionOf(benPage, text);
      const question = benView.comment("ready");

      const thread = adaView.comment("ready");
      await thread.getByRole("button", { name: text.resolve }).click();
      await expect(question).toContainText(text.resolvedBy(ada.name));
      await expect(benView.entries(text.entries.resolved)).toHaveCount(1);
      await thread.getByRole("button", { name: text.reopen }).click();
      await expect(question).not.toContainText(text.resolvedBy(ada.name));
      await expect(benView.entries(text.entries.reopened)).toHaveCount(1);

      await deleteComment(adaPage, thread, ada.name, text);
      await expect(benView.comments).toHaveText([
        new RegExp(text.deleted.replace(".", "\\.")),
        /Finished now/,
        /Take your time/,
      ]);
      await expect(benView.section).not.toContainText("ready");
      await expect(benView.entries(text.entries.deleted)).toHaveCount(1);
      await deleteComment(benPage, benView.comment("Finished now"), ben.name, text);
      await expect(adaView.comments).toHaveCount(2);
      await deleteComment(adaPage, adaView.comment("Take your time"), ada.name, text);
      await expect(benView.section.getByText(text.none)).toBeVisible();
      await expect(adaView.comments).toHaveCount(0);
    });

    test("goes through threads and replies page by page, the pinned thread first", async ({
      browser,
      request,
    }) => {
      const { ada, ben, place, path } = await createDiscussion(request);
      const topics = Array.from({ length: 23 }, (_, index) => `Topic ${index + 1};`);
      const threads = await createComments(request, place, ada, topics);
      const answers = Array.from({ length: 8 }, (_, index) => `Answer ${index + 1};`);
      const oldest = threads[0]?.id;
      const replies = await createComments(request, place, ben, answers, oldest);
      const { page } = await openLive(browser, ada, path, text);
      const view = discussionOf(page, text);
      await expect(view.comments).toHaveCount(20);
      await expect(view.comments.first()).toContainText("Topic 23;");

      await view.older.click();
      await expect(view.comments).toHaveCount(28);
      await expect(view.older).toHaveCount(0);
      const first = view.comment("Topic 1;");
      await expect(first).toContainText(text.count(8));
      await expect(view.comment("Answer 3;")).toHaveCount(0);
      await view.earlier.click();
      await expect(view.section.getByText(/^Answer \d;$/)).toHaveText(answers);
      await expect(view.earlier).toHaveCount(0);

      await chooseAction(page, first, ada.name, text.actions.pin, text);
      await expect(view.comments.first()).toContainText("Topic 1;");
      await expect(view.comments.first()).toContainText(text.pinned);
      await expect(
        view.comments.first().getByRole("button", { name: text.more(ada.name) }),
      ).toBeFocused();

      // A change on an earlier page leaves everything else that is loaded.
      await changeComment(request, place, ben, "DELETE", replies[1]?.id ?? "");
      await expect(first).toContainText(text.count(7));
      await expect(view.section.getByText(/^Answer \d;$/)).toHaveText(
        answers.filter((answer) => answer !== "Answer 2;"),
      );
      await expect(view.comments).toHaveCount(30);
      await createComments(request, place, ben, ["Topic 24;"]);
      await expect(view.comments).toHaveCount(31);
      await expect(view.comment("Topic 2;")).toBeVisible();

      await chooseAction(page, first, ada.name, text.actions.unpin, text);
      await expect(view.comments.first()).toContainText("Topic 24;");
      await page.reload();
      await expect(view.comments.first()).toContainText("Topic 24;");
    });
  });
}

for (const text of COMMENT_LANGUAGES) {
  test(`a thread on a later page is opened again and deleted, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { ada, ben, place, path } = await createDiscussion(request);
    const topics = Array.from({ length: 23 }, (_, index) => `Topic ${index + 1};`);
    const threads = await createComments(request, place, ada, topics);
    await changeComment(request, place, ada, "PUT", `${threads[1]?.id}/resolution`);
    const { page } = await openLive(browser, ada, path, text);
    const { page: benPage } = await openLive(browser, ben, path, text);
    const view = discussionOf(page, text);
    const benView = discussionOf(benPage, text);
    await expect(view.comment("Topic 2;")).toHaveCount(0);
    await view.older.click();
    await benView.older.click();
    const old = view.comment("Topic 2;");
    const seenByBen = benView.comment("Topic 2;");
    await expect(seenByBen).toContainText(text.resolvedBy(ada.name));

    await old.getByRole("button", { name: text.reopen }).click();
    await expect(old.getByRole("button", { name: text.resolve })).toBeVisible();
    await expect(seenByBen).not.toContainText(text.resolvedBy(ada.name));
    await deleteComment(page, old, ada.name, text);
    await expect(seenByBen).toHaveCount(0);
    await expect(view.comments).toHaveCount(22);
    await expect(benView.comments).toHaveCount(22);
    await expect(view.comment("Topic 1;")).toBeVisible();
  });
}

test("a new comment appears without taking the place or the focus of a reader", async ({
  browser,
  request,
}) => {
  const { ada, ben, place, path } = await createDiscussion(request);
  await createComments(
    request,
    place,
    ada,
    Array.from({ length: 15 }, (_, i) => `Topic ${i};`),
  );
  const [text] = COMMENT_LANGUAGES;
  const { page } = await openLive(browser, ben, path, text);
  const view = discussionOf(page);
  const reply = view.comment("Topic 5;").getByRole("button", { name: text.reply, exact: true });
  await reply.focus();
  await reply.evaluate((button) => button.scrollIntoView({ block: "center" }));
  const before = await reply.boundingBox();

  await createComments(request, place, ada, ["News", "More news"]);
  await expect(view.comment("More news")).toHaveCount(1);
  await expect(reply).toBeFocused();
  const after = await reply.boundingBox();
  expect(Math.abs((after?.y ?? 0) - (before?.y ?? 0))).toBeLessThan(2);
});

test("writes in the panel of a list, and keeps the thread on another presentation", async ({
  browser,
  request,
}) => {
  const { ada, place } = await createDiscussion(request);
  const [text] = COMMENT_LANGUAGES;
  const list = `/${place.workspace.slug}/work-items?item=ATL-1`;
  const { page } = await openLive(browser, ada, list, text);
  await writeComment(page, "From the panel");
  await page.getByRole("button", { name: "Dialog", exact: true }).click();
  const view = discussionOf(page);
  await writeReply(page, view.comment("From the panel"), "From the dialog");
  await page.getByRole("button", { name: "Full page", exact: true }).click();
  await expect(view.comments).toHaveText([/From the panel/, /From the dialog/]);
});
