import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { openLive } from "./support/boards";
import {
  changeComment,
  COMMENT_LANGUAGES,
  convertComment,
  createComments,
  discussionOf,
  ENGLISH,
  reactionAt,
  writeComment,
} from "./support/comments";
import { createItemIn, createPlace } from "./support/itemLifecycle";
import { planWork } from "./support/projects";
import { holdAnswer } from "./support/session";
import { changeWorkItem } from "./support/workItems";
import { addMemberWith } from "./support/workspaceRoles";

// What the open discussion does with changes of others, and with answers that are older than what it shows.

/** Creates "ATL-1: Ship it" with Ada, who owns the workspace, and Ben, who can only take part. */
async function createShared(request: APIRequestContext) {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const ben = await createUser(request, ["user"], "Ben Carter");
  const workplace = await createPlace(request, ada);
  await addMemberWith(request, workplace.workspace, ada, ben, [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
    "comment.create",
  ]);
  const place = {
    ...workplace,
    item: await createItemIn(request, workplace, "Ship it"),
  };
  return { ada, ben, place, path: `/${place.workspace.slug}/work-items/ATL-1` };
}

function number(word: string, count: number): string[] {
  return Array.from({ length: count }, (_, index) => `${word} ${index};`);
}

/** Notes every text that the status messages of the page have from now on. */
async function recordAnnouncements(page: Page): Promise<() => Promise<string[]>> {
  const texts = await page.evaluateHandle(() => {
    const recorded: string[] = [];
    new MutationObserver((changes) => {
      for (const { target } of changes) {
        const element = target instanceof Element ? target : target.parentElement;
        const status = element?.closest("[role=status]");
        if (status?.textContent) recorded.push(status.textContent);
      }
    }).observe(document.body, {
      subtree: true,
      characterData: true,
      childList: true,
    });
    return recorded;
  });
  return () => texts.jsonValue();
}

for (const text of COMMENT_LANGUAGES) {
  test(`the titles of other work items follow their changes and go with them, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { ada, ben, place, path } = await createShared(request);
    const [comment] = await createComments(request, place, ada, ["Check the cables"]);
    const { listId, workspace } = place;
    await convertComment(request, place, ada, comment, listId, "Order cables");
    const { page } = await openLive(browser, ben, path, text);
    const { page: other } = await openLive(
      browser,
      ben,
      `/${workspace.slug}/work-items/ATL-2`,
      text,
    );
    const asked = discussionOf(page, text).comment("Check the cables");
    await expect(asked.getByRole("link")).toHaveText(["ATL-2: Order cables"]);
    await expect(other.getByRole("link", { name: "ATL-1: Ship it" })).toBeVisible();

    await changeWorkItem(request, workspace, ada, "ATL-2", {
      title: "Order longer cables",
    });
    await expect(asked.getByRole("link")).toHaveText(["ATL-2: Order longer cables"]);
    await changeWorkItem(request, workspace, ada, "ATL-1", {
      title: "Ship it soon",
    });
    await expect(other.getByRole("link", { name: "ATL-1: Ship it soon" })).toBeVisible();

    await planWork(request, workspace, ada, (work) => work.trashItem(place.item));
    await expect(other.getByText("Ship it soon")).toHaveCount(0);
    await expect(other.getByRole("heading", { name: "Order longer cables" })).toBeVisible();
    await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
  });
}

test("a converted work item that goes takes its title out of the discussion", async ({
  browser,
  request,
}) => {
  const { ada, ben, place, path } = await createShared(request);
  const [comment] = await createComments(request, place, ada, ["Check the cables"]);
  const converted = await convertComment(
    request,
    place,
    ada,
    comment,
    place.listId,
    "Secret cables",
  );
  const { page } = await openLive(browser, ben, path, ENGLISH);
  const view = discussionOf(page);
  await expect(view.section.getByText("ATL-2: Secret cables")).toBeVisible();
  await planWork(request, place.workspace, ada, (work) => work.trashItem(converted));
  await expect(view.section.getByText(/Secret/)).toHaveCount(0);
  await expect(view.comment("Check the cables")).toBeVisible();
});

test("a page of threads from before a deletion does not bring the comment back", async ({
  browser,
  request,
}) => {
  const { ada, ben, place, path } = await createShared(request);
  const created = await createComments(request, place, ada, [
    "Secret words",
    ...number("Topic", 21),
  ]);
  const { page } = await openLive(browser, ben, path, ENGLISH);
  const view = discussionOf(page);
  await expect(view.comments).toHaveCount(20);
  const late = await holdAnswer(page, "**/comment-threads?*cursor=*");
  await view.older.click();
  await late.answered;

  await changeComment(request, place, ada, "DELETE", created[0]?.id ?? "");
  // The page has dealt with the deletion once it shows what came after it.
  await changeComment(request, place, ada, "PUT", `${created[21]?.id}/reactions/heart`);
  await expect(reactionAt(view.comment("Topic 20;"), "Heart", 1)).toBeVisible();
  late.release();
  await expect(view.comment("Topic 0;")).toBeVisible();
  await expect(view.older).toHaveCount(0);
  await expect(view.section.getByText("Secret words")).toHaveCount(0);
});

test("a page of replies from before a deletion does not bring the reply back", async ({
  browser,
  request,
}) => {
  const { ada, ben, place, path } = await createShared(request);
  const [thread] = await createComments(request, place, ada, ["Which port?"]);
  const replies = await createComments(
    request,
    place,
    ada,
    ["Secret words", ...number("Answer", 7)],
    thread?.id,
  );
  const { page } = await openLive(browser, ben, path, ENGLISH);
  const view = discussionOf(page);
  await expect(view.section.getByText(/^Answer \d;$/)).toHaveCount(5);
  const late = await holdAnswer(page, "**/replies?*");
  await view.earlier.click();
  await late.answered;

  await changeComment(request, place, ada, "DELETE", replies[0]?.id ?? "");
  await createComments(request, place, ada, ["News"]);
  await expect(view.comment("News")).toBeVisible();
  late.release();
  await expect(view.section.getByText(/^Answer \d;$/)).toHaveCount(7);
  await expect(view.earlier).toHaveCount(0);
  await expect(view.section.getByText("Secret words")).toHaveCount(0);
});

test("an answer from before the user followed the work item does not undo that", async ({
  browser,
  request,
}) => {
  const { ada, ben, place, path } = await createShared(request);
  const { page } = await openLive(browser, ben, path, ENGLISH);
  const follow = page.getByRole("button", { name: "Follow", exact: true });
  await expect(follow).toBeVisible();
  // Nothing else says afterwards that Ben follows it.
  await page.route("**/work-item-addresses/*", (route) => route.abort());
  const address = `**/work-items/${place.item.id}`;
  const late = await holdAnswer(page, address);
  await createComments(request, place, ada, ["Something new"]);
  await late.answered;

  await follow.click();
  const unfollow = page.getByRole("button", { name: "Unfollow", exact: true });
  await expect(unfollow).toBeVisible();
  const arrival = page.waitForResponse(address);
  late.release();
  await (await arrival).finished();
  await page.evaluate(() => window.useNuxtApp().$api.GET("/api/v1/auth/me"));
  await expect(unfollow).toBeVisible();
});

test("the same outcome is read out each time", async ({ browser, request }) => {
  const { ben, path } = await createShared(request);
  const { page } = await openLive(browser, ben, path, ENGLISH);
  await writeComment(page, "First words");
  await expect(page.getByText("Your comment is added.")).toHaveCount(1);
  const readAnnouncements = await recordAnnouncements(page);
  await writeComment(page, "Second words");
  await expect.poll(readAnnouncements).toContain("Your comment is added.");
});
