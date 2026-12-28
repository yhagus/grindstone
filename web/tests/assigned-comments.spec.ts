import { expect, test } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { attachFile, readAttachments, textFile } from "./support/attachments";
import { openLive } from "./support/boards";
import {
  changeComment,
  chooseAction,
  COMMENT_LANGUAGES,
  createComments,
  discussionOf,
} from "./support/comments";
import { findFaintParts } from "./support/contrast";
import { INBOX_LANGUAGES, inboxOf, readInbox } from "./support/inbox";
import { blockLiveLine } from "./support/liveUpdates";
import { PHONE } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { planWork } from "./support/projects";
import { descriptionOf, RICH_TEXT_LANGUAGES } from "./support/richText";
import { submitSignInForm } from "./support/signIn";
import { expectTouchTargets } from "./support/targets";
import { createWorkplace } from "./support/workItems";
import { assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

// Somebody asks a colleague to follow a comment up, who makes a work item of it from the inbox.

const [ENGLISH_COMMENTS, INDONESIAN_COMMENTS] = COMMENT_LANGUAGES;
const [ENGLISH_INBOX, INDONESIAN_INBOX] = INBOX_LANGUAGES;
const [ENGLISH_EDITOR, INDONESIAN_EDITOR] = RICH_TEXT_LANGUAGES;

const LANGUAGES = [
  {
    ...ENGLISH_COMMENTS,
    inboxText: ENGLISH_INBOX,
    editorText: ENGLISH_EDITOR,
    reassign: "Assign to somebody else",
    unassign: "End assignment",
    person: "Who follows this up",
    submitAssignment: "Assign comment",
    personMissing: "Choose a person first.",
    personRefused:
      "Nothing changed. This person can no longer see the work item. Choose somebody else.",
    assignedTo: (person: string) => `Assigned to ${person}`,
    done: "Mark as done",
    notDone: "Mark as not done",
    doneBy: /^Assigned to Ben Carter, done /,
    assignedComment: "Ada Lovelace assigned a comment to you",
    title: "Title",
    list: "List",
    status: "Status",
    missing: "This list needs a value here.",
    unreachable: "The server could not be reached. Check your connection and try again.",
    created: "ATL-1 is created.",
    open: "Open ATL-1",
    former: "This comment already led to ATL-1.",
    conversionGone:
      "Nothing was created. The comment was deleted, or you can no longer see it, so its text is no longer in this form. What you entered yourself stays here, so you can still copy it.",
    forbiddenComment:
      "Nothing was created, because you may no longer create work items from this comment. What you entered stays here, so you can still copy it.",
    forbiddenList:
      "You can no longer create work items in the list that was chosen. Choose another one. What you entered stays.",
  },
  {
    ...INDONESIAN_COMMENTS,
    inboxText: INDONESIAN_INBOX,
    editorText: INDONESIAN_EDITOR,
    reassign: "Tugaskan kepada orang lain",
    unassign: "Akhiri penugasan",
    person: "Yang menindaklanjuti",
    submitAssignment: "Tugaskan komentar",
    personMissing: "Pilih orang dahulu.",
    personRefused:
      "Tidak ada yang berubah. Orang ini tidak lagi dapat melihat item kerja ini. Pilih orang lain.",
    assignedTo: (person: string) => `Ditugaskan kepada ${person}`,
    done: "Tandai tugas selesai",
    notDone: "Tandai tugas belum selesai",
    doneBy: /^Ditugaskan kepada Ben Carter, selesai /,
    assignedComment: "Ada Lovelace menugaskan komentar kepada Anda",
    title: "Judul",
    list: "Daftar",
    status: "Status",
    missing: "Daftar ini memerlukan nilai di sini.",
    unreachable: "Server tidak dapat dihubungi. Periksa koneksi Anda, lalu coba lagi.",
    created: "ATL-1 sudah dibuat.",
    open: "Buka ATL-1",
    former: "Komentar ini sudah menghasilkan ATL-1.",
    conversionGone:
      "Belum ada yang dibuat. Komentar ini sudah dihapus, atau Anda tidak lagi dapat melihatnya, jadi teksnya tidak ada lagi di formulir ini. Isian Anda sendiri tetap di sini, jadi masih dapat disalin.",
    forbiddenComment:
      "Belum ada yang dibuat, karena Anda tidak lagi dapat membuat item kerja dari komentar ini. Isian Anda tetap di sini, jadi masih dapat disalin.",
    forbiddenList:
      "Anda tidak lagi dapat membuat item kerja di daftar yang dipilih. Pilih daftar lain. Isian Anda tetap ada.",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

/** How a phone shows it. Colors do not depend on the language, so one theme is enough for the second one. */
const PHONES = [
  { theme: "light", text: LANGUAGES[0] },
  { theme: "dark", text: LANGUAGES[0] },
  { theme: "light", text: LANGUAGES[1] },
] as const;

const CONVERSIONS = "**/comments/*/work-items";
const REASON = { key: "reason", name: "Reason", type: "text", isRequired: true } as const;

/**
 * Ada wrote about "WEB-1: Plan the stand". Ben may read there, and create work items in the list Design of the
 * project ATL, which needs a reason. Nobody but Ada may write comments.
 */
async function createFollowUp(request: APIRequestContext, body: string) {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const ben = await createUser(request, ["user"], "Ben Carter");
  const workspace = await createWorkspace(request, ada, "Atlas");
  await addMember(request, workspace, ada, ben);
  const { projectId, listId, members } = await createWorkplace(
    request,
    workspace,
    ada,
    [REASON],
    () => [],
  );
  const { website, item } = await planWork(request, workspace, ada, async (work) => {
    const project = await work.createProject("Website", "WEB");
    return { website: project, item: await work.createItem(project, "Plan the stand") };
  });
  const reading = ["folder.view", "work_item.view", "work_item.view_field"] as const;
  const reader = await createRole(request, workspace, ada, "Reader", [...reading]);
  const planner = await createRole(request, workspace, ada, "Planner", [
    ...reading,
    "work_item.create",
    "work_item.edit_field",
  ]);
  await assignRoles(request, workspace, ada, ben, [], workspace.id);
  await assignRoles(request, workspace, ada, ben, [reader], website.id);
  await assignRoles(request, workspace, ada, ben, [planner], projectId);
  const place = { workspace, item };
  const [comment] = await createComments(request, place, ada, [body]);
  const commentId = comment?.id ?? "no comment";
  const benId = members[ben.email] ?? "";
  return {
    ada,
    ben,
    workspace,
    place,
    listId,
    commentId,
    itemPath: `/${workspace.slug}/work-items/WEB-1`,
    inboxPath: `/${workspace.slug}/inbox`,
    assign: (userId = benId) =>
      changeComment(request, place, ada, "PUT", `${commentId}/assignment`, { userId }),
    deleteComment: () => changeComment(request, place, ada, "DELETE", commentId),
    /** Takes the view of WEB-1 from Ben. */
    hideSource: () => assignRoles(request, workspace, ada, ben, [], website.id),
    /** Lets Ben create work items in the project WEB in place of ATL. */
    changeDestination: async () => {
      await assignRoles(request, workspace, ada, ben, [planner], website.id);
      await assignRoles(request, workspace, ada, ben, [reader], projectId);
    },
    websiteListId: website.listId,
  };
}

/** The form for the work item that comes from the comment. */
function conversionOf(page: Page, text: Text) {
  const dialog = page.getByRole("dialog");
  return {
    dialog,
    title: dialog.getByLabel(text.title, { exact: true }),
    description: descriptionOf(dialog, text.editorText).editor,
    list: dialog.getByRole("combobox", { name: text.list, exact: true }),
    status: dialog.getByRole("combobox", { name: text.status, exact: true }),
    reason: dialog.getByLabel("Reason"),
    submit: dialog.getByRole("button", { name: text.convert, exact: true }),
  };
}

function convertButton(place: Locator, text: Text): Locator {
  return place.getByRole("button", { name: `${text.convert}: WEB-1: Plan the stand` });
}

/** Opens the form from the entry of Ben's inbox, and fills in what the list Design needs. */
async function fillConversion(page: Page, text: Text, listId: string) {
  const form = conversionOf(page, text);
  await convertButton(inboxOf(page, text.inboxText).list, text).click();
  await form.list.selectOption(listId);
  await form.title.fill("Order longer cables");
  await form.reason.fill("They are too short");
  return form;
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test("an assigned comment becomes one work item, and both lead to each other", async ({
      browser,
      request,
    }) => {
      const body = "Please **check** the cables\n\n- too short";
      const { ada, ben, listId, itemPath, inboxPath } = await createFollowUp(request, body);
      const { page: adaPage } = await openLive(browser, ada, itemPath, text);
      const { page } = await openLive(browser, ben, inboxPath, text);
      const adaView = discussionOf(adaPage, text);
      const asked = adaView.comment("Please check the cables");
      await chooseAction(adaPage, asked, "Ada Lovelace", text.assign, text);
      const person = asked.getByRole("combobox", { name: text.person });
      await expect(person).toBeFocused();
      const submitAssignment = asked.getByRole("button", { name: text.submitAssignment });
      await submitAssignment.click();
      await expect(asked.getByText(text.personMissing)).toBeVisible();
      await person.selectOption({ label: `Ben Carter (${ben.email})` });
      await submitAssignment.click();
      await expect(asked.getByText(text.assignedTo("Ben Carter"))).toBeVisible();

      const inbox = inboxOf(page, text.inboxText);
      await expect(inbox.row(text.assignedComment)).toBeVisible({ timeout: 15_000 });
      const form = conversionOf(page, text);
      await convertButton(inbox.list, text).click();
      await form.list.selectOption(listId);
      await expect(form.title).toHaveValue("Please check the cables");
      await expect(form.description.locator("strong")).toHaveText("check");
      await expect(form.description.getByRole("listitem")).toHaveText("too short");
      await expect(form.status.getByRole("option")).toHaveText(["Pending", "Waiting"]);
      await form.submit.click();
      await expect(form.dialog.getByText(text.missing)).toBeVisible();
      await expect(form.title).toHaveValue("Please check the cables");

      // The API creates the work item, but the connection ends before its answer.
      await page.route(
        CONVERSIONS,
        async (route) => {
          await route.fetch();
          await route.abort();
        },
        { times: 1 },
      );
      await form.reason.fill("They are too short");
      await form.submit.click();
      await expect(form.dialog.getByText(text.unreachable)).toBeVisible();
      await expect(form.reason).toHaveValue("They are too short");
      await form.submit.click();
      await expect(page.getByText(text.created)).toBeVisible();
      await expect(form.dialog).toHaveCount(0);
      const converted = asked.getByRole("link");
      await expect(converted).toHaveText(["ATL-1: Please check the cables"]);
      await expect(asked.getByText(text.assignedTo("Ben Carter"))).toBeVisible();

      await page.getByRole("link", { name: text.open }).click();
      await page.getByRole("link", { name: "WEB-1: Plan the stand" }).click();
      const linked = discussionOf(page, text).comment("Please check the cables");
      await expect(linked).toBeFocused();
      await expect(linked).toContainText(text.linked);
      await linked.getByRole("link", { name: "ATL-1: Please check the cables" }).click();
      await expect(page).toHaveURL(/\/work-items\/ATL-1$/);
      await page.goto(inboxPath);
      await convertButton(inbox.list, text).click();
      await expect(form.dialog.getByText(text.former)).toBeVisible();
    });

    test("archiving the entry leaves the assignment open until somebody completes it", async ({
      browser,
      request,
    }) => {
      const { ada, ben, itemPath, inboxPath, assign } = await createFollowUp(request, "Check it");
      await assign();
      const { page: adaPage } = await openLive(browser, ada, itemPath, text);
      const { page } = await openLive(browser, ben, inboxPath, text);
      const inbox = inboxOf(page, text.inboxText);
      const archive = `${text.inboxText.archive}: WEB-1: Plan the stand`;
      await inbox.rows.getByRole("button", { name: archive }).click({ timeout: 15_000 });
      await expect(inbox.rows).toHaveCount(0);
      const asked = discussionOf(adaPage, text).comment("Check it");
      await expect(asked.getByText(text.assignedTo("Ben Carter"))).toBeVisible();
      await inbox.openView(text.inboxText.archived);
      await inbox.row("Check it").getByRole("link", { name: "WEB-1: Plan the stand" }).click();

      const mine = discussionOf(page, text).comment("Check it");
      await expect(mine.getByText(text.assignedTo("Ben Carter"))).toBeVisible();
      await mine.getByRole("button", { name: text.done, exact: true }).click();
      await expect(mine.getByText(text.doneBy)).toBeVisible();
      await expect(asked.getByText(text.doneBy)).toBeVisible();
      await mine.getByRole("button", { name: text.notDone, exact: true }).click();
      await expect(asked.getByText(text.assignedTo("Ben Carter"))).toBeVisible();

      await chooseAction(adaPage, asked, "Ada Lovelace", text.unassign, text);
      await expect(asked.getByText(text.assignedTo("Ben Carter"))).toHaveCount(0);
      await expect(mine.getByText(text.assignedTo("Ben Carter"))).toHaveCount(0);
      await expect(mine.getByRole("button", { name: text.done, exact: true })).toHaveCount(0);
    });

    test("nobody without access can be assigned", async ({ browser, request }) => {
      const { ada, ben, itemPath, hideSource, assign } = await createFollowUp(request, "Check it");
      const { page } = await openLive(browser, ada, itemPath, text);
      const asked = discussionOf(page, text).comment("Check it");
      await chooseAction(page, asked, "Ada Lovelace", text.assign, text);
      const person = asked.getByRole("combobox", { name: text.person });
      await person.selectOption({ label: `Ben Carter (${ben.email})` });
      await hideSource();
      await asked.getByRole("button", { name: text.submitAssignment }).click();
      await expect(asked.getByText(text.personRefused)).toBeVisible();
      await expect(person.getByRole("option").filter({ hasText: ben.email })).toHaveCount(0);
      await expect(asked.getByText(text.assignedTo("Ben Carter"))).toHaveCount(0);
      await expect(assign()).rejects.toThrow("userId");
    });

    test("lost access blocks the open conversion, keeps the input and hides the source", async ({
      browser,
      request,
    }) => {
      const { ada, ben, listId, itemPath, inboxPath, assign, hideSource } = await createFollowUp(
        request,
        "Secret words",
      );
      await assign();
      const { page: adaPage } = await openLive(browser, ada, itemPath, text);
      const { page } = await openLive(browser, ben, inboxPath, text);
      const inbox = inboxOf(page, text.inboxText);
      const form = await fillConversion(page, text, listId);
      await hideSource();
      await expect(inbox.main.getByText("Secret words")).toHaveCount(0);

      // Nobody has to try first.
      await expect(form.dialog.getByRole("alert")).toHaveText(text.conversionGone);
      await expect(form.description).toHaveText("");
      await expect(form.dialog).not.toContainText("Secret");
      await expect(form.submit).toHaveAttribute("aria-disabled", "true");
      await expect(form.title).toHaveValue("Order longer cables");
      await expect(form.reason).toHaveValue("They are too short");
      const asked = discussionOf(adaPage, text).comment("Secret words");
      await expect(asked.getByText(text.assignedTo("Ben Carter"))).toBeVisible();
      await expect(asked.getByRole("link")).toHaveCount(0);
      await page.goto(itemPath);
      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
    });

    test("a forbidden destination leaves the thread and the entry, and another list works", async ({
      browser,
      request,
    }) => {
      const { ada, ben, listId, websiteListId, itemPath, inboxPath, assign, changeDestination } =
        await createFollowUp(request, "Check it");
      await assign();
      const { page: adaPage } = await openLive(browser, ada, itemPath, text);
      const { page } = await openLive(browser, ben, inboxPath, text);
      const form = await fillConversion(page, text, listId);
      await page.route(
        CONVERSIONS,
        async (route) => {
          await changeDestination();
          await route.continue();
        },
        { times: 1 },
      );
      await form.submit.click();
      await expect(form.dialog.getByText(text.forbiddenList)).toBeVisible();
      const asked = discussionOf(adaPage, text).comment("Check it");
      await expect(asked.getByText(text.assignedTo("Ben Carter"))).toBeVisible();
      await expect(asked.getByRole("link")).toHaveCount(0);

      await form.list.selectOption(websiteListId);
      await expect(form.title).toHaveValue("Order longer cables");
      await form.submit.click();
      await expect(asked.getByRole("link")).toHaveText(["WEB-2: Order longer cables"]);
      await expect(form.dialog).toHaveCount(0);
      const entry = inboxOf(page, text.inboxText).row("Check it");
      await expect(entry).toContainText(text.assignedComment);
    });

    test("a comment that is deleted or assigned to somebody else meanwhile gives no work item", async ({
      browser,
      request,
    }) => {
      const { ada, ben, listId, inboxPath, place, commentId, assign, deleteComment } =
        await createFollowUp(request, "Check it");
      await assign();
      const { page } = await openLive(browser, ben, inboxPath, text);
      const form = await fillConversion(page, text, listId);
      await changeComment(request, place, ada, "DELETE", `${commentId}/assignment`);
      await form.submit.click();
      await expect(form.dialog.getByText(text.forbiddenComment)).toBeVisible();
      await expect(form.title).toHaveValue("Order longer cables");

      await deleteComment();
      await expect(form.dialog.getByRole("alert")).toHaveText(text.conversionGone);
      await expect(form.description).toHaveText("");
      await expect(form.submit).toHaveAttribute("aria-disabled", "true");
      await expect(form.title).toHaveValue("Order longer cables");
      await expect(form.reason).toHaveValue("They are too short");
    });
  });
}

test("a refused submission takes the text of a lost comment away, but nothing of the user's own", async ({
  browser,
  request,
}) => {
  const [text] = LANGUAGES;
  const { ben, workspace, listId, inboxPath, assign, hideSource } = await createFollowUp(
    request,
    "Secret words",
  );
  await assign();
  await expect
    .poll(async () => (await readInbox(request, workspace, ben, "assigned_comments")).length, {
      timeout: 20_000,
    })
    .toBe(1);
  const context = await browser.newContext({ locale: text.locale });
  const page = await context.newPage();
  // Without live updates, only the refusal says it.
  await blockLiveLine(page);
  await page.goto("/login");
  await submitSignInForm(page, ben, text);
  await expect(page).toHaveURL("/");
  await page.goto(inboxPath);
  const form = conversionOf(page, text);
  await convertButton(inboxOf(page, text.inboxText).list, text).click();
  await form.list.selectOption(listId);
  await expect(form.title).toHaveValue("Secret words");
  await form.reason.fill("They are too short");
  await form.description.press("ControlOrMeta+a");
  await form.description.pressSequentially("My own plan");
  await hideSource();

  await form.submit.click();
  await expect(form.dialog.getByRole("alert")).toHaveText(text.conversionGone);
  await expect(form.title).toHaveValue("");
  await expect(form.description).toHaveText("My own plan");
  await expect(form.reason).toHaveValue("They are too short");
  await expect(form.dialog).not.toContainText("Secret");
  await expect(form.submit).toHaveAttribute("aria-disabled", "true");
});

test("the text of the comment names its files, which the new work item does not have", async ({
  browser,
  request,
}) => {
  const [text] = LANGUAGES;
  const { ada, workspace, place, listId, itemPath } = await createFollowUp(request, "Another one");
  const [first] = await createComments(request, place, ada, ["Nothing"]);
  const authorId = first?.author?.id ?? "no author";
  const file = textFile("site *plan*.txt");
  const files = { owner: ada, workspace, listId };
  await attachFile(request, files, place.item, file);
  const [attachment] = (await readAttachments(request, files, place.item)).items;
  await createComments(request, place, ada, [
    `[@Old name](mention:${authorId}) has [old](attachment:${attachment?.id})`,
  ]);
  const { page } = await openLive(browser, ada, itemPath, text);
  const asked = discussionOf(page, text).comment("has");
  await chooseAction(page, asked, "Ada Lovelace", text.convert, text);
  const form = conversionOf(page, text);
  await form.list.selectOption(listId);
  await expect(form.title).toHaveValue("Ada Lovelace has site *plan*.txt");
  await expect(form.description).toHaveText("@Ada Lovelace has site *plan*.txt");
  await form.reason.fill("It is needed");
  await form.submit.click();
  await expect(asked.getByRole("link")).toHaveText(["ATL-1: Ada Lovelace has site *plan*.txt"]);
});

for (const { theme, text } of PHONES) {
  test(`a follow-up fits a phone and is readable in the ${theme} theme, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { ben, listId, itemPath, assign } = await createFollowUp(request, "Check it");
    await savePreferences(request, ben, { theme });
    await assign();
    const { page } = await openLive(browser, ben, itemPath, text, {
      viewport: PHONE,
      hasTouch: true,
    });
    const view = discussionOf(page, text);
    const asked = view.comment("Check it");
    await chooseAction(page, asked, "Ada Lovelace", text.convert, text);
    const form = conversionOf(page, text);
    await form.list.selectOption(listId);
    await form.reason.fill("They are too short");
    await page.screenshot({ path: test.info().outputPath("form.png") });
    await form.submit.click();
    await expect(asked.getByRole("link", { name: "ATL-1: Check it" })).toBeVisible();

    // The browser draws an outline only for the focus of a keyboard.
    await expect(asked.getByRole("button", { name: text.more("Ada Lovelace") })).toBeFocused();
    await page.keyboard.press("Tab");
    await view.section.evaluate((section) => section.setAttribute("data-measured", ""));
    expect(await findFaintParts(page, "[data-measured]")).toEqual([]);
    await expectTouchTargets(asked.locator("button, a"));
    const width = await page.evaluate(() => document.documentElement.scrollWidth);
    expect(width).toBe(PHONE.width);
    await page.screenshot({ path: test.info().outputPath("comment.png") });
    await asked.getByRole("link", { name: "ATL-1: Check it" }).tap();
    await expect(page.getByRole("link", { name: "WEB-1: Plan the stand" })).toBeVisible();
    await page.screenshot({ path: test.info().outputPath("item.png") });
  });
}
