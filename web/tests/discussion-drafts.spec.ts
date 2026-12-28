import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { createUser } from "./support/accounts";
import { chooseFiles, saveFile, textFile } from "./support/attachments";
import { openLive } from "./support/boards";
import {
  changeComment,
  chooseAction,
  COMMENT_LANGUAGES,
  createComments,
  discussionOf,
  ENGLISH,
} from "./support/comments";
import { createItemIn, createPlace } from "./support/itemLifecycle";
import { blockLiveLine } from "./support/liveUpdates";
import { submitSignInForm } from "./support/signIn";
import { addMemberWith } from "./support/workspaceRoles";

// What becomes of a comment that somebody is still typing.

/** Creates "ATL-1: Ship it" with Ada, who owns the workspace, and Ben, who wrote "First words". */
async function createDiscussion(request: APIRequestContext) {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const ben = await createUser(request, ["user"], "Ben Carter");
  const workplace = await createPlace(request, ada);
  await addMemberWith(request, workplace.workspace, ada, ben, [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
    "comment.create",
  ]);
  const place = { ...workplace, item: await createItemIn(request, workplace, "Ship it") };
  const [comment] = await createComments(request, place, ben, ["First words"]);
  if (!comment) throw new Error("There is no comment");
  const path = `/${place.workspace.slug}/work-items/ATL-1`;
  return { ada, ben, place, path, comment };
}

for (const text of COMMENT_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test("an edit survives that of a moderator, and the author decides", async ({
      browser,
      request,
    }) => {
      const { ada, ben, place, path, comment } = await createDiscussion(request);
      const { page } = await openLive(browser, ben, path, text);
      const view = discussionOf(page, text);
      const shown = view.section.getByRole("article");
      await chooseAction(page, shown, ben.name, text.actions.edit, text);
      await view.edit.press("ControlOrMeta+End");
      await view.edit.pressSequentially(" of mine");

      const change = { body: "Words of Ada", updatedAt: comment.updatedAt };
      await changeComment(request, place, ada, "PATCH", comment.id, change);
      const notice = view.section.getByRole("alert");
      await expect(notice).toContainText(text.changed);
      await expect(notice).toContainText("Words of Ada");
      await expect(view.edit).toBeFocused();
      await expect(view.edit).toHaveText("First words of mine");
      await expect(view.save).toHaveCount(0);

      await notice.getByRole("button", { name: text.saveAnyway }).click();
      await expect(view.edit).toHaveCount(0);
      await expect(shown).toContainText("First words of mine");
      await page.reload();
      await expect(shown).toContainText("First words of mine");
    });

    test("a deleted comment leaves the text that somebody is typing", async ({
      browser,
      request,
    }) => {
      const { ada, ben, place, path, comment } = await createDiscussion(request);
      const { page } = await openLive(browser, ben, path, text);
      const view = discussionOf(page, text);
      await chooseAction(page, view.comments, ben.name, text.actions.edit, text);
      await view.edit.press("ControlOrMeta+End");
      await view.edit.pressSequentially(" of mine");

      await changeComment(request, place, ada, "DELETE", comment.id);
      await expect(view.section.getByRole("alert")).toHaveText(text.gone);
      await expect(view.edit).toHaveText("First words of mine");
      await expect(view.edit).toBeFocused();
      await view.section.getByRole("button", { name: text.discard }).click();
      await expect(view.comments).toHaveCount(0);
      await expect(view.section.getByText(text.none)).toBeVisible();
    });

    test("attaches a file to a comment, which another member can download", async ({
      browser,
      request,
    }) => {
      const { ada, ben, path } = await createDiscussion(request);
      const { page } = await openLive(browser, ada, path, text);
      const { page: benPage } = await openLive(browser, ben, path, text);
      const view = discussionOf(page, text);
      await view.start.click();
      await view.newComment.pressSequentially("See");
      await chooseFiles(page, view.section.getByRole("button", { name: text.attach }), [
        textFile("notes.txt"),
      ]);
      await expect(
        view.newComment.getByRole("button", { name: text.download("notes.txt") }),
      ).toBeVisible();
      await view.send.click();
      await expect(view.newComment).toHaveCount(0);

      const reference = discussionOf(benPage, text)
        .comment("See")
        .getByRole("button", { name: text.download("notes.txt") });
      const saved = await saveFile(benPage, reference);
      expect(saved.name).toBe("notes.txt");
      expect(saved.bytes.toString()).toBe("Known bytes");
    });
  });
}

test("a draft keeps its place, focus and text while others write", async ({ browser, request }) => {
  const { ada, ben, place, path, comment } = await createDiscussion(request);
  const { page } = await openLive(browser, ben, path, ENGLISH);
  const view = discussionOf(page);
  await view.comments.getByRole("button", { name: "Reply", exact: true }).click();
  await view.newReply.pressSequentially("Half a");

  await createComments(request, place, ada, ["Another thread"]);
  const [quick] = await createComments(request, place, ada, ["A quick reply"], comment.id);
  await changeComment(request, place, ada, "PUT", `${comment.id}/pin`);
  await expect(view.comments.first()).toContainText("Pinned");
  await expect(view.comment("A quick reply")).toBeVisible();
  await expect(view.newReply).toBeFocused();
  await page.keyboard.type(" thought");
  await expect(view.newReply).toHaveText("Half a thought");

  // Even without its thread, the reply can still be copied.
  await changeComment(request, place, ada, "DELETE", quick?.id ?? "");
  await changeComment(request, place, ada, "DELETE", comment.id);
  await expect(view.section.getByRole("alert")).toHaveText(
    "This thread is no longer available, so your reply is not saved. You can still copy it.",
  );
  await expect(view.newReply).toHaveText("Half a thought");
  await expect(view.newReply).toBeFocused();
  await expect(view.send).toHaveCount(0);
  await view.section.getByRole("button", { name: "Discard my text" }).click();
  await expect(view.comments).toHaveText([/Another thread/]);
});

test("finds out about another edit only when it saves, without live updates", async ({
  page,
  request,
}) => {
  const { ada, ben, place, path, comment } = await createDiscussion(request);
  await blockLiveLine(page);
  await page.goto(path);
  await submitSignInForm(page, ben, ENGLISH);
  const view = discussionOf(page);
  await chooseAction(page, view.comments, ben.name, "Edit");
  await view.edit.press("ControlOrMeta+End");
  await view.edit.pressSequentially("!");
  const change = { body: "Words of Ada", updatedAt: comment.updatedAt };
  await changeComment(request, place, ada, "PATCH", comment.id, change);

  await view.save.click();
  await expect(view.section.getByRole("alert")).toContainText("Words of Ada");
  await expect(view.edit).toHaveText("First words!");
  await expect(view.edit).toBeFocused();
  await view.section.getByRole("button", { name: "Discard my text" }).click();
  await expect(view.comments).toContainText("Words of Ada");
});

test("asks before a typed comment is lost, and refuses an empty one", async ({ page, request }) => {
  const { ben, path } = await createDiscussion(request);
  await page.goto(path);
  await submitSignInForm(page, ben, ENGLISH);
  const view = discussionOf(page);
  await view.start.click();
  await view.send.click();
  await expect(view.newComment).toHaveAccessibleDescription("Write something first.");
  await expect(view.newComment).toBeFocused();
  await view.newComment.pressSequentially("Not sent");

  await page.getByRole("link", { name: "Projects", exact: true }).first().click();
  const question = page.getByRole("dialog", { name: "Leave without saving?" });
  await question.getByRole("button", { name: "Keep editing" }).click();
  await expect(view.newComment).toHaveText("Not sent");
  await view.section.getByRole("button", { name: "Discard my text" }).click();
  await expect(view.start).toBeFocused();
  await page.getByRole("link", { name: "Projects", exact: true }).first().click();
  await expect(page).toHaveURL(/\/projects$/);
});
