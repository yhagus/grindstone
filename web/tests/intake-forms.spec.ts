import { expect, test } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { chooseFiles, saveFile, textFile, TRANSFERS } from "./support/attachments";
import { COMMAND_LANGUAGES, runCommand } from "./support/commands";
import { findFaintParts } from "./support/contrast";
import { changeIntakeForm, countWorkItems, createIntakeForm, readQueue } from "./support/intake";
import type { IntakePlace } from "./support/intake";
import { smallTargets } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { submitSignInForm } from "./support/signIn";
import { createList, createWorkplace } from "./support/workItems";
import { addMemberWith, assignRoles, readRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    intake: "Intake",
    forms: "Forms",
    createForm: "Create a form",
    create: "Create form",
    name: "Name",
    list: "List",
    description: "Description (optional)",
    addQuestion: "Add question",
    question: "Question",
    type: "Type of answer",
    longText: "Long text",
    required: "An answer is required",
    askForField: "Ask for this field",
    default: "Default answer (optional)",
    atLeastOneFile: "At least one file",
    edit: (question: string) => `Edit: ${question}`,
    moveUp: (question: string) => `Move ${question} up`,
    listInvalid: "Choose a list of this project that you can open.",
    labelInvalid: "Enter a question of up to 200 characters.",
    save: "Save changes",
    saved: "The changes are saved.",
    changedMeanwhile: /^Somebody changed this form in the meantime, so nothing is saved yet\./,
    archive: "Archive",
    restore: "Restore",
    archived: "Bug report is archived.",
    restored: "Bug report is active again.",
    leave: "Leave without saving?",
    leavePage: "Leave page",
    stay: "Keep editing",
    submitTab: "Submit a request",
    title: "Title",
    steps: "Steps (required)",
    severity: "Severity",
    titleInvalid: "Enter a title of up to 500 characters.",
    answerMissing: "This question needs an answer.",
    submit: "Submit request",
    done: "Request submitted",
    openRequest: "Open your request",
    another: "Submit another request",
    addFiles: "Add files",
    continueToFiles: "Continue to files",
    uncertain: /^No answer arrived/,
    sendAgain: "Send again",
    choose: "Choose files",
    uploads: "Uploads",
    retry: "Try again",
    attachments: "Attachments",
    download: "Download",
    fileMissing: "This form needs at least one file. Add it, then submit the request.",
    unfinished: /^The request is not submitted yet, because a file is not attached\./,
    justSubmitted: "The request is submitted. The team can now review it.",
    notSubmitted: "Not submitted yet",
    yours: "Your requests",
    review: "Review",
    form: "Form",
    by: "By Ada Lovelace",
    submittedBy: "Submitted by",
    destination: "Intended for",
    closed: "This form does not take requests at the moment.",
    notPermitted: /^You do not have permission to submit or review requests in this project\./,
    requestUnavailable: "This request is not available",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    intake: "Permintaan masuk",
    forms: "Formulir",
    createForm: "Buat formulir",
    create: "Buat formulir",
    name: "Nama",
    list: "Daftar",
    description: "Deskripsi (opsional)",
    addQuestion: "Tambah pertanyaan",
    question: "Pertanyaan",
    type: "Jenis jawaban",
    longText: "Teks panjang",
    required: "Jawaban wajib diisi",
    askForField: "Tanyakan bidang ini",
    default: "Jawaban bawaan (opsional)",
    atLeastOneFile: "Minimal satu berkas",
    edit: (question: string) => `Ubah: ${question}`,
    moveUp: (question: string) => `Naikkan ${question}`,
    listInvalid: "Pilih daftar di proyek ini yang dapat Anda buka.",
    labelInvalid: "Masukkan pertanyaan sepanjang paling banyak 200 karakter.",
    save: "Simpan perubahan",
    saved: "Perubahan sudah disimpan.",
    changedMeanwhile:
      /^Seseorang mengubah formulir ini sementara itu, jadi belum ada yang disimpan\./,
    archive: "Arsipkan",
    restore: "Pulihkan",
    archived: "Bug report sudah diarsipkan.",
    restored: "Bug report aktif kembali.",
    leave: "Tinggalkan halaman tanpa menyimpan?",
    leavePage: "Tinggalkan halaman",
    stay: "Lanjutkan mengedit",
    submitTab: "Kirim permintaan",
    title: "Judul",
    steps: "Steps (wajib)",
    severity: "Severity",
    titleInvalid: "Masukkan judul sepanjang paling banyak 500 karakter.",
    answerMissing: "Pertanyaan ini memerlukan jawaban.",
    submit: "Kirim permintaan",
    done: "Permintaan terkirim",
    openRequest: "Buka permintaan Anda",
    another: "Kirim permintaan lain",
    addFiles: "Tambah berkas",
    continueToFiles: "Lanjut ke berkas",
    uncertain: /^Tidak ada jawaban/,
    sendAgain: "Kirim lagi",
    choose: "Pilih berkas",
    uploads: "Unggahan",
    retry: "Coba lagi",
    attachments: "Lampiran",
    download: "Unduh",
    fileMissing: "Formulir ini memerlukan minimal satu berkas. Tambahkan, lalu kirim permintaan.",
    unfinished: /^Permintaan belum dikirim, karena ada berkas yang belum terlampir\./,
    justSubmitted: "Permintaan sudah dikirim. Tim sekarang dapat meninjaunya.",
    notSubmitted: "Belum dikirim",
    yours: "Permintaan Anda",
    review: "Tinjauan",
    form: "Formulir",
    by: "Oleh Ada Lovelace",
    submittedBy: "Dikirim oleh",
    destination: "Ditujukan untuk",
    closed: "Saat ini formulir ini tidak menerima permintaan.",
    notPermitted:
      /^Anda tidak memiliki izin untuk mengirim atau meninjau permintaan di proyek ini\./,
    requestUnavailable: "Permintaan ini tidak tersedia",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

const SEVERITY = {
  key: "severity",
  name: "Severity",
  type: "select",
  config: {
    options: [
      { name: "Blocking", color: "#c62a2f" },
      { name: "Minor", color: "#646464" },
    ],
  },
} as const;

interface PreparedPlace extends IntakePlace {
  listId: string;
  otherListId: string;
  options: Record<string, string>;
  intakePath: string;
}

/** A project with the lists Design and Support, whose work items can record a severity. */
async function preparePlace(request: APIRequestContext): Promise<PreparedPlace> {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { projectId, listId, options } = await createWorkplace(
    request,
    workspace,
    owner,
    [SEVERITY],
    () => [],
  );
  const otherListId = await createList(request, workspace, owner, projectId, "Support");
  const intakePath = `/${workspace.slug}/projects/ATL/intake`;
  return { workspace, owner, projectId, listId, otherListId, options, intakePath };
}

/** Somebody with the role Member, which includes to submit requests. */
async function addSubmitter(request: APIRequestContext, place: IntakePlace): Promise<Account> {
  const submitter = await createUser(request, ["user"], "Ada Lovelace");
  const { workspace, owner } = place;
  await addMember(request, workspace, owner, submitter);
  const role = await readRole(request, workspace, owner, "Member");
  await assignRoles(request, workspace, owner, submitter, [role]);
  return submitter;
}

async function signInAndOpen(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  // The session is there once the dashboard is.
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(path);
}

/** Answers the question before the tab closes or loads the page again. */
function leaveWithoutQuestion(page: Page): void {
  page.on("dialog", (dialog) => void dialog.accept());
}

function questionField(page: Page, name: string, label: string): Locator {
  return page.getByRole("group", { name, exact: true }).getByLabel(label, { exact: true });
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("takes a bug report with a file through a form into the review, without a work item", async ({
      browser,
      page,
      request,
    }) => {
      const place = await preparePlace(request);
      await createIntakeForm(request, place, { name: "Question", listId: place.otherListId });
      const submitter = await addSubmitter(request, place);

      await signInAndOpen(page, place.owner, text, `/${place.workspace.slug}`);
      const commandText = COMMAND_LANGUAGES.find(({ locale }) => locale === text.locale);
      await runCommand(page, text.intake, commandText);
      await expect(page).toHaveURL(place.intakePath);
      await page.getByRole("link", { name: text.forms, exact: true }).click();
      await page.getByRole("link", { name: text.createForm }).click();
      await page.getByLabel(text.name, { exact: true }).fill("Bug report");
      await page.getByRole("button", { name: text.create, exact: true }).click();
      await expect(page.getByLabel(text.list, { exact: true })).toBeFocused();
      await expect(page.getByText(text.listInvalid)).toBeVisible();

      await page.getByLabel(text.list, { exact: true }).selectOption("Design");
      await page.getByRole("button", { name: text.askForField }).click();
      await page
        .getByRole("group", { name: "Severity", exact: true })
        .getByLabel(text.default)
        .selectOption("Minor");
      await page.getByRole("button", { name: text.addQuestion }).click();
      await expect(
        page.getByRole("textbox", { name: text.question, exact: true }).last(),
      ).toBeFocused();
      await page.getByRole("button", { name: text.create, exact: true }).click();
      await expect(page.getByText(text.labelInvalid)).toBeVisible();
      await expect(
        page.getByRole("textbox", { name: text.question, exact: true }).last(),
      ).toBeFocused();
      await page.keyboard.type("Steps");
      await questionField(page, "Steps", text.type).selectOption(text.longText);
      await questionField(page, "Steps", text.required).click();
      await page.getByRole("button", { name: text.moveUp("Steps") }).click();
      await page.getByLabel(text.atLeastOneFile).click();
      await page.getByRole("button", { name: text.create, exact: true }).click();
      await expect(page.getByRole("heading", { name: "Bug report", level: 1 })).toBeVisible();

      const context = await browser.newContext({ locale: text.locale });
      const own = await context.newPage();
      await signInAndOpen(own, submitter, text, place.intakePath);
      await own.getByRole("link", { name: "Bug report" }).click();
      await expect(own.getByLabel(text.severity)).toHaveValue(place.options.Minor ?? "");
      await own.getByRole("button", { name: text.continueToFiles }).click();
      await expect(own.getByLabel(text.title, { exact: true })).toBeFocused();
      await expect(own.getByText(text.titleInvalid)).toBeVisible();
      await own.getByLabel(text.title, { exact: true }).fill("Sign-in fails");
      await own.getByRole("button", { name: text.continueToFiles }).click();
      await expect(own.getByLabel(text.steps)).toBeFocused();
      await expect(own.getByText(text.answerMissing)).toHaveCount(1);
      expect(await readQueue(request, place)).toEqual([]);

      await own.getByLabel(text.steps).fill("Open the page\nEnter a password");
      await own.getByRole("button", { name: text.continueToFiles }).click();
      await own.getByRole("button", { name: text.submit }).click();
      await expect(own.getByText(text.fileMissing)).toBeVisible();
      await chooseFiles(own, own.getByRole("button", { name: text.choose }), [
        textFile("trace.txt"),
      ]);
      await expect(
        own.getByRole("list", { name: text.attachments }).getByText("trace.txt"),
      ).toBeVisible();
      await own.getByRole("button", { name: text.submit }).click();
      await expect(own.getByText(text.justSubmitted)).toBeVisible();
      await expect(own.getByRole("heading", { name: "Sign-in fails" })).toBeFocused();
      await expect(own.getByRole("button", { name: text.choose })).toHaveCount(0);
      await context.close();

      await page.getByRole("link", { name: text.review, exact: true }).click();
      await expect(page.getByText(text.by)).toBeVisible();
      await page.getByLabel(text.form, { exact: true }).selectOption("Question");
      await expect(page.getByRole("link", { name: "Sign-in fails" })).toHaveCount(0);
      await page.getByLabel(text.form, { exact: true }).selectOption("Bug report");
      await page.getByRole("link", { name: "Sign-in fails" }).click();
      const main = page.getByRole("main");
      await expect(main.getByRole("definition")).toContainText([
        "Ada Lovelace",
        "",
        "Bug report",
        "Design",
        "Open the page\nEnter a password",
        "Minor",
      ]);
      const saved = await saveFile(
        page,
        main.getByRole("button", { name: `${text.download}: trace.txt` }),
      );
      expect(saved.bytes.toString()).toBe("Known bytes");
      expect(await countWorkItems(request, place)).toBe(0);
    });

    test("keeps what somebody entered through a reload and never makes a second request", async ({
      page,
      request,
    }) => {
      const place = await preparePlace(request);
      const form = await createIntakeForm(request, place, {
        name: "Bug report",
        listId: place.listId,
        questions: [{ type: "long_text", label: "Steps", isRequired: true }],
      });
      const submitter = await addSubmitter(request, place);
      leaveWithoutQuestion(page);
      await signInAndOpen(page, submitter, text, `${place.intakePath}/submit/${form.id}`);
      await page.getByLabel(text.title, { exact: true }).fill("Sign-in fails");
      await page.getByLabel(text.steps).fill("Open the page");
      await page.reload();
      await expect(page.getByLabel(text.steps)).toHaveValue("Open the page");

      // The API makes the request, but its answer never arrives.
      await page.route(/\/intake-forms\/[^/]+\/requests$/, async (route) => {
        await route.fetch();
        await route.abort();
      });
      await page.getByRole("button", { name: text.submit }).click();
      await expect(page.getByText(text.uncertain)).toBeVisible();
      await expect(page.getByLabel(text.title, { exact: true })).toBeDisabled();
      await page.reload();
      await expect(page.getByLabel(text.title, { exact: true })).toHaveValue("Sign-in fails");
      await page.unroute(/\/intake-forms\/[^/]+\/requests$/);
      await page.getByRole("button", { name: text.sendAgain }).click();

      await expect(page.getByRole("heading", { name: text.done })).toBeFocused();
      expect(await readQueue(request, place)).toEqual(["Sign-in fails"]);
      await page.getByRole("button", { name: text.another }).click();
      await expect(page.getByLabel(text.title, { exact: true })).toHaveValue("");
    });

    test("finds a request whose upload failed again after a reload", async ({ page, request }) => {
      const place = await preparePlace(request);
      const form = await createIntakeForm(request, place, {
        name: "Bug report",
        listId: place.listId,
        attachments: "required",
      });
      const submitter = await addSubmitter(request, place);
      leaveWithoutQuestion(page);
      await signInAndOpen(page, submitter, text, `${place.intakePath}/submit/${form.id}`);
      await page.getByLabel(text.title, { exact: true }).fill("Sign-in fails");
      await page.getByRole("button", { name: text.continueToFiles }).click();

      await page.route(TRANSFERS, (route) => route.abort());
      await chooseFiles(page, page.getByRole("button", { name: text.choose }), [
        textFile("trace.txt"),
      ]);
      const uploads = page.getByRole("list", { name: text.uploads });
      await expect(uploads.getByRole("alert")).toBeVisible();
      await page.getByRole("button", { name: text.submit }).click();
      await expect(page.getByText(text.unfinished)).toBeVisible();
      await page.unroute(TRANSFERS);
      await page.reload();
      await expect(page.getByRole("heading", { name: "Sign-in fails" })).toBeVisible();
      expect(await readQueue(request, place)).toEqual([]);

      await page.goto(place.intakePath);
      await page
        .getByRole("list", { name: text.notSubmitted })
        .getByRole("link", { name: "Sign-in fails" })
        .click();
      await chooseFiles(page, page.getByRole("button", { name: text.choose }), [
        textFile("trace.txt"),
      ]);
      await expect(
        page.getByRole("list", { name: text.attachments }).getByText("trace.txt"),
      ).toBeVisible();
      await page.getByRole("button", { name: text.submit }).click();
      await expect(page.getByText(text.justSubmitted)).toBeVisible();
      expect(await readQueue(request, place)).toEqual(["Sign-in fails"]);
    });

    test("keeps an edit of a form when somebody else changes it, and closes the form", async ({
      page,
      request,
    }) => {
      const place = await preparePlace(request);
      const form = await createIntakeForm(request, place, {
        name: "Bug report",
        listId: place.listId,
        questions: [{ type: "text", label: "Steps" }],
      });
      await signInAndOpen(page, place.owner, text, `${place.intakePath}/forms/${form.id}`);
      await page.getByRole("button", { name: text.edit("Steps") }).click();
      await page.getByRole("textbox", { name: text.question, exact: true }).fill("What happened?");

      await page.getByRole("link", { name: text.review, exact: true }).click();
      const leaving = page.getByRole("dialog", { name: text.leave });
      await leaving.getByRole("button", { name: text.stay }).click();
      await expect(page.getByRole("textbox", { name: text.question, exact: true })).toHaveValue(
        "What happened?",
      );

      // The other change arrives while the edit is on its way.
      let isChanged = false;
      await page.route(/\/intake-forms\/[^/]+$/, async (route) => {
        if (route.request().method() === "PATCH" && !isChanged) {
          isChanged = true;
          await changeIntakeForm(request, place, form, { description: "Be brief" });
        }
        await route.fallback();
      });
      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByText(text.changedMeanwhile)).toBeVisible();
      await expect(page.getByRole("textbox", { name: text.question, exact: true })).toHaveValue(
        "What happened?",
      );
      await expect(page.getByLabel(text.description)).toHaveValue("Be brief");
      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByText(text.saved)).toBeVisible();

      await page.getByRole("button", { name: `${text.archive}: Bug report` }).click();
      await expect(page.getByText(text.archived)).toBeVisible();
      await expect(page.getByRole("heading", { name: "Bug report" })).toBeFocused();
      await page.goto(`${place.intakePath}/submit/${form.id}`);
      await expect(page.getByText(text.closed)).toBeVisible();
      await page.goto(`${place.intakePath}/forms/${form.id}`);
      await page.getByRole("button", { name: `${text.restore}: Bug report` }).click();
      await expect(page.getByText(text.restored)).toBeVisible();
      await expect(page.getByLabel(text.name, { exact: true })).toHaveValue("Bug report");
    });

    test("shows everybody only what they may do", async ({ browser, page, request }) => {
      const place = await preparePlace(request);
      const { workspace, owner, projectId } = place;
      const form = await createIntakeForm(request, place, {
        name: "Bug report",
        listId: place.listId,
      });
      const submitter = await createUser(request, ["user"], "Ada Lovelace");
      await addMemberWith(request, workspace, owner, submitter, ["intake.submit"]);
      const viewer = await createUser(request, ["user"], "Alan Turing");
      await addMemberWith(request, workspace, owner, viewer, ["work_item.view"]);

      const visitor = await browser.newContext({ locale: text.locale });
      const outside = await visitor.newPage();
      await outside.goto(`${place.intakePath}/submit/${form.id}`);
      await expect(outside).toHaveURL(/\/login\?redirect=/);
      await expect(outside.getByRole("button", { name: text.signIn })).toBeVisible();
      await visitor.close();

      // The submitter sees nothing else of the project, whose address therefore holds its ID.
      const ownPath = `/${workspace.slug}/projects/${projectId}/intake`;
      await signInAndOpen(page, submitter, text, ownPath);
      const main = page.getByRole("main");
      await main.getByRole("link", { name: "Bug report" }).click();
      await expect(page.getByLabel(text.title, { exact: true })).toBeVisible();
      await expect(main.getByText("Design")).toHaveCount(0);
      await page.getByLabel(text.title, { exact: true }).fill("Sign-in fails");
      await page.getByRole("button", { name: text.submit }).click();
      await page.getByRole("link", { name: text.openRequest }).click();
      await expect(main.getByText(text.submittedBy)).toBeVisible();
      await expect(main.getByText(text.destination)).toHaveCount(0);
      await expect(main.getByRole("link", { name: text.review, exact: true })).toHaveCount(0);
      const requestPath = new URL(page.url()).pathname;

      const context = await browser.newContext({ locale: text.locale });
      const other = await context.newPage();
      await signInAndOpen(other, viewer, text, place.intakePath);
      await expect(other.getByText(text.notPermitted)).toBeVisible();
      await expect(other.getByRole("link", { name: "Bug report" })).toHaveCount(0);
      await other.goto(requestPath.replace(projectId, "ATL"));
      await expect(other.getByRole("heading", { name: text.requestUnavailable })).toBeVisible();
      await context.close();
    });
  });
}

test("stays readable in the dark theme and usable by touch on a phone", async ({
  browser,
  request,
}) => {
  const [text] = LANGUAGES;
  const place = await preparePlace(request);
  const form = await createIntakeForm(request, place, {
    name: "Bug report",
    description: "Tell us what went wrong.",
    listId: place.listId,
    attachments: "optional",
    questions: [
      { type: "long_text", label: "Steps", isRequired: true, help: "One step on each line." },
      { type: "date", label: "Since when?" },
    ],
  });
  const context = await browser.newContext({
    locale: text.locale,
    hasTouch: true,
    isMobile: true,
    viewport: { width: 390, height: 844 },
  });
  const page = await context.newPage();
  await savePreferences(request, place.owner, { theme: "dark" });
  await signInAndOpen(page, place.owner, text, `${place.intakePath}/submit/${form.id}`);
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");

  async function expectUsable(): Promise<void> {
    // After a navigation, the main part has the focus, which shows no ring there.
    await page.keyboard.press("Tab");
    expect(await smallTargets(page, "main")).toEqual([]);
    expect(await findFaintParts(page, "main")).toEqual([]);
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow).toBe(0);
  }

  await page.getByLabel(text.title, { exact: true }).fill("Sign-in fails");
  await page.getByRole("button", { name: text.submit }).tap();
  await expect(page.getByText(text.answerMissing)).toBeVisible();
  await expectUsable();
  await page.getByLabel(text.steps).fill("Open the page");
  await page.getByLabel(text.addFiles).tap();
  await page.getByRole("button", { name: text.continueToFiles }).tap();
  await expect(page.getByRole("button", { name: text.choose })).toBeVisible();
  await expectUsable();
  await page.goto(`${place.intakePath}/forms/${form.id}`);
  await page.getByRole("button", { name: text.edit("Steps") }).tap();
  await expect(page.getByRole("textbox", { name: text.question, exact: true })).toBeVisible();
  await expectUsable();

  for (const path of ["submit", "forms"]) {
    await page.goto(`${place.intakePath}/${path}`);
    await expect(page.getByRole("main").getByRole("heading", { level: 1 })).toBeVisible();
    await expect(page.getByRole("main").getByText("Bug report").first()).toBeVisible();
    await expectUsable();
  }
  await context.close();
});
