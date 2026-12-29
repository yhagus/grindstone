import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { asAdministrator, createUser, findUserId } from "./support/accounts";
import { attachFile, saveFile, textFile } from "./support/attachments";
import { openLive } from "./support/boards";
import {
  changeComment,
  COMMENT_LANGUAGES,
  createComments,
  discussionOf,
  ENGLISH,
  writeComment,
} from "./support/comments";
import { archiveWorkItem, createItemIn, createPlace } from "./support/itemLifecycle";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { addMemberWith, assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

/** Somebody who is in no workspace of the test. */
const STRANGER = "0b7e1c52-6a3f-4d18-9c40-2f5a8e6d7b91";

const PARTICIPANT = [
  "folder.view",
  "work_item.view",
  "work_item.view_field",
  "comment.create",
] as const;

/** Pastes several lines, which the editor reads as Markdown. */
async function pasteLines(page: Page, lines: string[]): Promise<void> {
  await page.evaluate((text) => {
    const clipboardData = new DataTransfer();
    clipboardData.setData("text/plain", text);
    const paste = new ClipboardEvent("paste", { clipboardData, bubbles: true, cancelable: true });
    document.activeElement?.dispatchEvent(paste);
  }, lines.join("\n\n"));
}

/**
 * Ada owns "WEB-1: Shared work", in the only folder that Gina can see, and
 * "WEB-2: Private work" outside of it. Otto is a member without any access.
 */
async function createSharedFolder(request: APIRequestContext) {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const guest = await createUser(request, ["user"], "Gina Guest");
  const outsider = await createUser(request, ["user"], "Otto Outsider");
  const workspace = await createWorkspace(request, ada, "Atlas");
  await addMember(request, workspace, ada, guest);
  await addMember(request, workspace, ada, outsider);
  const { folder, website, shared } = await planWork(request, workspace, ada, async (work) => {
    const project = await work.createProject("Website", "WEB");
    const open = await work.createFolder(project, "Open", { isRestricted: true });
    const item = await work.createItem(open.project, "Shared work");
    await work.createItem(project, "Private work");
    return { website: project, folder: open, shared: item };
  });
  const role = await createRole(request, workspace, ada, "Folder guest", [...PARTICIPANT]);
  await assignRoles(request, workspace, ada, guest, [], workspace.id);
  await assignRoles(request, workspace, ada, guest, [role], folder.id);
  await assignRoles(request, workspace, ada, outsider, [], workspace.id);
  const place = { owner: ada, workspace, listId: website.listId, item: shared };
  return { ada, guest, outsider, workspace, folder, website, place };
}

for (const text of COMMENT_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test("a guest of one folder discusses only what is in it", async ({ browser, request }) => {
      const { ada, guest, workspace } = await createSharedFolder(request);
      const root = `/${workspace.slug}/work-items`;
      const { page } = await openLive(browser, guest, `${root}/WEB-1`, text);
      const { page: adaPage } = await openLive(browser, ada, `${root}/WEB-1`, text);
      await writeComment(page, "Hello from outside", text);
      await expect(discussionOf(adaPage, text).comment("Hello from outside")).toBeVisible();
      const { entries } = discussionOf(page, text);
      await expect(entries(text.entries.commented)).toHaveCount(1);

      await page.goto(`${root}/WEB-2`);
      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
      await expect(discussionOf(page, text).section).toHaveCount(0);
    });

    test("nobody can refer to whom or what the work item does not have", async ({
      browser,
      request,
    }) => {
      const { guest, outsider, workspace } = await createSharedFolder(request);
      const path = `/${workspace.slug}/work-items/WEB-1`;
      const { page } = await openLive(browser, guest, path, text);
      const view = discussionOf(page, text);
      // Nobody is on offer who cannot view the work item, and the API refuses them without a name.
      const outsiderId = await asAdministrator(request, (headers) =>
        findUserId(request, headers, outsider),
      );
      await view.start.click();
      await view.newComment.pressSequentially("@Otto");
      await expect(
        page.getByRole("listbox", { name: text.people }).getByRole("option"),
      ).toHaveCount(0);
      await view.newComment.press("ControlOrMeta+a");
      await pasteLines(page, [`Ask [@Otto Outsider](mention:${outsiderId})`, "Thanks"]);
      await expect(view.newComment).toContainText(text.someone);
      await expect(view.newComment).not.toContainText("Otto");
      await view.send.click();
      await expect(view.newComment).toHaveAccessibleDescription(text.refusedReference);
      await view.newComment.press("ControlOrMeta+a");
      await pasteLines(page, [`See [secret.txt](attachment:${STRANGER})`, "Thanks"]);
      await view.send.click();
      await expect(view.newComment).toHaveAccessibleDescription(text.refusedReference);
      await view.section.getByRole("button", { name: text.discard }).click();
    });

    test("a discussion and its files follow the work item out of reach and back", async ({
      browser,
      request,
    }) => {
      const { ada, guest, workspace, folder, website, place } = await createSharedFolder(request);
      await attachFile(request, place, place.item, textFile("plan.txt"));
      await createComments(request, place, guest, ["Hello from outside"]);
      const path = `/${workspace.slug}/work-items/WEB-1`;
      const { page } = await openLive(browser, guest, path, text);
      const { page: adaPage } = await openLive(browser, ada, path, text);
      const view = discussionOf(page, text);
      await expect(view.comment("Hello from outside")).toBeVisible();

      await planWork(request, workspace, ada, (work) => work.moveItem("WEB-1", website));
      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
      await expect(page.getByText("Hello from outside")).toHaveCount(0);
      await expect(discussionOf(adaPage, text).comment("Hello from outside")).toBeVisible();
      await planWork(request, workspace, ada, (work) => work.moveItem("WEB-1", folder.project));
      await page.goto(path);
      await expect(view.comment("Hello from outside")).toBeVisible();
      const file = page.getByRole("button", { name: /plan\.txt/ });
      expect((await saveFile(page, file)).bytes.toString()).toBe("Known bytes");
    });

    test("offers what one's own rights allow, and says why nobody can write", async ({
      browser,
      request,
    }) => {
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const ben = await createUser(request, ["user"], "Ben Carter");
      const rita = await createUser(request, ["user"], "Rita Reader");
      const workplace = await createPlace(request, ada);
      const { workspace } = workplace;
      await addMemberWith(request, workspace, ada, ben, [...PARTICIPANT]);
      await addMemberWith(request, workspace, ada, rita, PARTICIPANT.slice(0, 3));
      const item = await createItemIn(request, workplace, "Ship it");
      const place = { ...workplace, item };
      await createComments(request, place, ada, ["Words of Ada"]);
      const [own] = await createComments(request, place, ben, ["Words of Ben"]);
      await changeComment(request, place, ben, "PUT", `${own?.id}/reactions/thumbs_up`);
      const path = `/${workspace.slug}/work-items/ATL-1`;

      const { page: benPage } = await openLive(browser, ben, path, text);
      const benView = discussionOf(benPage, text);
      const ofAda = benView.comment("Words of Ada");
      await expect(ofAda.getByRole("button", { name: text.reply, exact: true })).toBeVisible();
      await ofAda.getByRole("button", { name: text.more(ada.name) }).click();
      await expect(benPage.getByRole("menuitem")).toHaveText([text.assign, text.remind]);
      await benPage.keyboard.press("Escape");
      await expect(ofAda.getByRole("button", { name: text.resolve })).toHaveCount(0);
      const ofBen = benView.comment("Words of Ben");
      await expect(ofBen.getByRole("button", { name: text.resolve })).toBeVisible();
      await ofBen.getByRole("button", { name: text.more(ben.name) }).click();
      await expect(benPage.getByRole("menuitem")).toHaveText([
        text.actions.edit,
        text.assign,
        text.remind,
        text.actions.remove,
      ]);
      await benPage.keyboard.press("Escape");

      const { page: adaPage } = await openLive(browser, ada, path, text);
      const adaView = discussionOf(adaPage, text);
      await adaView
        .comment("Words of Ben")
        .getByRole("button", { name: text.more(ben.name) })
        .click();
      await expect(adaPage.getByRole("menuitem")).toHaveText([
        text.actions.edit,
        text.actions.pin,
        text.assign,
        text.convert,
        text.remind,
        text.actions.remove,
      ]);

      const { page: ritaPage } = await openLive(browser, rita, path, text);
      const ritaView = discussionOf(ritaPage, text);
      await expect(ritaView.section.getByText(text.forbidden)).toBeVisible();
      await expect(ritaView.comments).toHaveCount(2);
      await expect(
        ritaView.section.getByRole("img", { name: `${text.thumbsUp}: 1` }),
      ).toBeVisible();
      // A reminder is her own, so she needs no right for it.
      await expect(ritaView.comments.getByRole("button")).toHaveCount(2);
      await ritaView.comments.first().getByRole("button").click();
      await expect(ritaPage.getByRole("menuitem")).toHaveText([text.remind]);

      await archiveWorkItem(request, workplace, item);
      await expect(benView.section.getByText(text.archived)).toBeVisible();
      await expect(benView.comments.getByRole("button")).toHaveCount(2);
      await ofBen.getByRole("button", { name: text.more(ben.name) }).click();
      await expect(benPage.getByRole("menuitem")).toHaveText([text.remind]);
    });
  });
}

test("a mentioned person who loses access has no name in the discussion", async ({
  page,
  request,
}) => {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const ben = await createUser(request, ["user"], "Ben Carter");
  const workplace = await createPlace(request, ada);
  await addMemberWith(request, workplace.workspace, ada, ben, [...PARTICIPANT]);
  const item = await createItemIn(request, workplace, "Ship it");
  const benId = await asAdministrator(request, (headers) => findUserId(request, headers, ben));
  const body = `Ask [@Ben Carter](mention:${benId})`;
  await createComments(request, { ...workplace, item }, ada, [body]);
  await assignRoles(request, workplace.workspace, ada, ben, []);

  await page.goto(`/${workplace.workspace.slug}/work-items/ATL-1`);
  await submitSignInForm(page, ada, ENGLISH);
  const { comment } = discussionOf(page);
  await expect(comment("Ask someone")).toBeVisible();
  await expect(page.getByText("Ben Carter")).toHaveCount(0);
});
