import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { COMMAND_LANGUAGES, runCommand } from "./support/commands";
import { findFaintParts } from "./support/contrast";
import {
  addSubmitter,
  countWorkItems,
  createIntakeForm,
  findFieldId,
  readIntakeRequest,
  signInAndOpen,
  submitIntakeRequest,
  trashList,
  triageIntakeRequest,
} from "./support/intake";
import type { IntakeForm, IntakePlace } from "./support/intake";
import { smallTargets } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { openAs } from "./support/signIn";
import {
  allowTransition,
  changeWorkItem,
  createList,
  createProject,
  createWorkItem,
  createWorkplace,
  findProjectId,
  readWorkItem,
} from "./support/workItems";
import { addMemberWith } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

const ENGLISH = {
  locale: "en-US",
  password: "Password",
  signIn: "Sign in",
  decision: "Decision",
  start: "Start review",
  ask: "Ask for information",
  question: "Question",
  questionMissing: "Enter a question.",
  sendQuestion: "Send question",
  saved: (status: string) => `The status is now ${status}.`,
  discussion: "Discussion",
  message: "Message",
  answer: "Your answer",
  sendAnswer: "Send answer",
  asksYou: "The team needs information from you. Your answer sends the request back to them.",
  history: "History",
  asked: "Grace Hopper asked for information",
  snooze: "Snooze",
  moment: "Date and time",
  momentInvalid: "Enter a date and time in the future.",
  snoozeRequest: "Snooze request",
  snoozedUntil: "Snoozed until 5 Jan 2099, 08:30",
  resume: "Resume review",
  resumed: "Grace Hopper resumed the review",
  review: "Review",
  status: "Status",
  toReview: "To review",
  reject: "Reject",
  reason: "Reason",
  reasonMissing: "Enter a reason.",
  rejectRequest: "Reject request",
  reopen: "Reopen",
  reopenRequest: "Reopen request",
  duplicate: "Mark as duplicate",
  originalMissing: "Choose what this request repeats.",
  search: "Search by title",
  repeats: "Repeats",
  accept: "Accept into a list",
  acceptSubmit: "Accept and create work item",
  list: "List",
  title: "Title",
  description: "Description",
  severityRequired: "Severity (required)",
  severityMissing: "This field needs a value.",
  refused: "The request is not accepted yet. Correct the marked fields.",
  accepted: "The request is accepted as ATL-1.",
  openItem: "Open ATL-1",
  repeated: /^Somebody else had already accepted this request as ATL-1\./,
  changed: /^Somebody changed this request in the meantime\. Its status is now Under Review\. Your/,
  intendedGone:
    "The list for which the request was meant is not available to you. Choose another one.",
  fromRequest: "Created from the intake request",
  intake: "Intake",
  navigation: "Staff navigation",
  wrote: "Grace Hopper wrote about this intake request",
  decided: "Grace Hopper decided about your intake request. Its status is now Rejected",
  unavailable: "This project is not available",
  statuses: "Triage statuses",
  general: "General",
  edit: "Edit",
  name: "Name",
  save: "Save changes",
  nameTaken: "Another triage status in this workspace has this name. Choose another one.",
  statusSaved: "The changes to Brand new are saved.",
};
const LANGUAGES = [
  ENGLISH,
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    decision: "Keputusan",
    start: "Mulai peninjauan",
    ask: "Minta informasi",
    question: "Pertanyaan",
    questionMissing: "Masukkan pertanyaan.",
    sendQuestion: "Kirim pertanyaan",
    saved: (status: string) => `Statusnya sekarang ${status}.`,
    discussion: "Diskusi",
    message: "Pesan",
    answer: "Jawaban Anda",
    sendAnswer: "Kirim jawaban",
    asksYou:
      "Tim memerlukan informasi dari Anda. Jawaban Anda mengembalikan permintaan ini kepada mereka.",
    history: "Riwayat",
    asked: "Grace Hopper meminta informasi",
    snooze: "Tunda",
    moment: "Tanggal dan waktu",
    momentInvalid: "Masukkan tanggal dan waktu yang akan datang.",
    snoozeRequest: "Tunda permintaan",
    snoozedUntil: "Ditunda sampai 5 Jan 2099, 08.30",
    resume: "Kembali meninjau",
    resumed: "Grace Hopper melanjutkan peninjauan",
    review: "Tinjauan",
    status: "Status",
    toReview: "Perlu ditinjau",
    reject: "Tolak",
    reason: "Alasan",
    reasonMissing: "Masukkan alasan.",
    rejectRequest: "Tolak permintaan",
    reopen: "Buka lagi",
    reopenRequest: "Buka lagi permintaan",
    duplicate: "Tandai sebagai duplikat",
    originalMissing: "Pilih apa yang diulang oleh permintaan ini.",
    search: "Cari menurut judul",
    repeats: "Mengulang",
    accept: "Terima ke daftar",
    acceptSubmit: "Terima dan buat item kerja",
    list: "Daftar",
    title: "Judul",
    description: "Deskripsi",
    severityRequired: "Severity (wajib)",
    severityMissing: "Bidang ini memerlukan nilai.",
    refused: "Permintaan belum diterima. Perbaiki bidang yang ditandai.",
    accepted: "Permintaan diterima sebagai ATL-1.",
    openItem: "Buka ATL-1",
    repeated: /^Orang lain sudah menerima permintaan ini sebagai ATL-1\./,
    changed:
      /^Seseorang mengubah permintaan ini sementara itu\. Statusnya sekarang Under Review\. Isian/,
    intendedGone: "Daftar tujuan permintaan ini tidak tersedia untuk Anda. Pilih daftar lain.",
    fromRequest: "Dibuat dari permintaan masuk",
    intake: "Permintaan masuk",
    navigation: "Navigasi Staf",
    wrote: "Grace Hopper menulis tentang permintaan masuk ini",
    decided: "Grace Hopper memutuskan permintaan masuk Anda. Statusnya sekarang Rejected",
    unavailable: "Proyek ini tidak tersedia",
    statuses: "Status peninjauan",
    general: "Umum",
    edit: "Ubah",
    name: "Nama",
    save: "Simpan perubahan",
    nameTaken: "Status peninjauan lain di ruang kerja ini memakai nama ini. Pilih nama lain.",
    statusSaved: "Perubahan pada Brand new sudah disimpan.",
  },
];
type Text = (typeof LANGUAGES)[number];

const SEVERITY = {
  key: "severity",
  name: "Severity",
  type: "select",
  config: {
    options: [
      { name: "Minor", color: "#646464" },
      { name: "Critical", color: "#c62a2f" },
    ],
  },
  isRequired: true,
} as const;

interface ReviewPlace extends IntakePlace {
  submitter: Account;
  form: IntakeForm;
  statuses: Record<string, string>;
  options: Record<string, string>;
  listId: string;
  intakePath: string;
}

/** A project whose list Design needs a severity, and a form that asks for it and for the steps. */
async function preparePlace(request: APIRequestContext): Promise<ReviewPlace> {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const workplace = await createWorkplace(request, workspace, owner, [SEVERITY], () => []);
  const place = { workspace, owner, projectId: workplace.projectId };
  const fieldId = await findFieldId(request, place, SEVERITY.key);
  const form = await createIntakeForm(request, place, {
    name: "Bug report",
    listId: workplace.listId,
    questions: [
      { type: "long_text", label: "Steps" },
      { fieldId, label: "Severity" },
    ],
  });
  const submitter = await addSubmitter(request, place);
  const intakePath = `/${workspace.slug}/projects/ATL/intake`;
  return { ...workplace, ...place, form, submitter, intakePath };
}

/** Another reviewer with everything that the owner may do in the intake and the lists. */
async function addReviewer(request: APIRequestContext, place: ReviewPlace): Promise<Account> {
  const reviewer = await createUser(request, ["user"], "Alan Turing");
  await addMemberWith(request, place.workspace, place.owner, reviewer, [
    "folder.view",
    "intake.view",
    "intake.triage",
    "work_item.view",
    "work_item.view_field",
    "work_item.edit_field",
    "work_item.create",
  ]);
  return reviewer;
}

function decisionOf(page: Page, text: Text) {
  return page.getByRole("region", { name: text.decision, exact: true });
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("asks the author, who answers in another window, then snoozes and resumes", async ({
      browser,
      page,
      request,
    }) => {
      // Several people take many steps here.
      test.slow();
      const place = await preparePlace(request);
      const { id } = await submitIntakeRequest(request, place, place.submitter, place.form, {
        title: "Sign-in fails",
        answers: { Steps: "Open the page" },
      });
      const path = `${place.intakePath}/requests/${id}`;
      await savePreferences(request, place.owner, { timeZone: "Asia/Jakarta" });
      await signInAndOpen(page, place.owner, text, path);
      const decision = decisionOf(page, text);
      await decision.getByRole("button", { name: text.start }).click();
      await expect(
        decision.getByRole("status").getByText(text.saved("Under Review")),
      ).toBeVisible();
      await expect(decision.getByRole("heading", { name: text.decision })).toBeFocused();

      const own = await openAs(browser, path, text, place.submitter);
      await expect(own.getByRole("heading", { name: text.discussion })).toBeVisible();
      await expect(decisionOf(own, text)).toHaveCount(0);

      await decision.getByRole("button", { name: text.ask }).click();
      await decision.getByRole("button", { name: text.sendQuestion }).click();
      await expect(decision.getByLabel(text.question, { exact: true })).toBeFocused();
      await expect(decision.getByText(text.questionMissing)).toBeVisible();
      await page.keyboard.type("Which browser?");
      await decision.getByRole("button", { name: text.sendQuestion }).click();
      await expect(decision.getByText(text.saved("Needs Information"))).toBeVisible();

      // The question arrives without a reload.
      const discussion = own.getByRole("region", { name: text.discussion, exact: true });
      await expect(discussion.getByText("Which browser?")).toBeVisible();
      await expect(discussion.getByText(text.asksYou)).toBeVisible();
      await expect(
        own.getByRole("region", { name: text.history, exact: true }).getByText(text.asked),
      ).toBeVisible();
      await discussion.getByLabel(text.answer, { exact: true }).fill("Firefox");
      await discussion.getByRole("button", { name: text.sendAnswer }).click();
      await expect(discussion.getByLabel(text.message, { exact: true })).toBeFocused();
      await expect(discussion.getByLabel(text.message, { exact: true })).toHaveValue("");

      await expect(
        page.getByRole("region", { name: text.discussion, exact: true }).getByText("Firefox"),
      ).toBeVisible();
      expect((await readIntakeRequest(request, place, id)).status.kind).toBe("under_review");

      await decision.getByRole("button", { name: text.snooze }).click();
      await decision.getByLabel(text.moment).fill("2020-01-01T08:00");
      await decision.getByRole("button", { name: text.snoozeRequest }).click();
      await expect(decision.getByText(text.momentInvalid)).toBeVisible();
      await expect(decision.getByLabel(text.moment)).toBeFocused();
      await decision.getByLabel(text.moment).fill("2099-01-05T08:30");
      await decision.getByRole("button", { name: text.snoozeRequest }).click();
      await expect(decision.getByText(text.saved("Snoozed"))).toBeVisible();
      expect((await readIntakeRequest(request, place, id)).snoozedUntil).toBe(
        "2099-01-05T01:30:00Z",
      );

      await page.getByRole("link", { name: text.review, exact: true }).click();
      const main = page.getByRole("main");
      const filter = page.getByLabel(text.status, { exact: true });
      await expect(filter.locator("option:checked")).toHaveText(text.toReview);
      await expect(main.getByRole("link", { name: "Sign-in fails" })).toHaveCount(0);
      await filter.selectOption("Snoozed");
      await expect(page).toHaveURL(/status=snoozed/);
      await expect(main.getByText(text.snoozedUntil)).toBeVisible();
      await main.getByRole("link", { name: "Sign-in fails" }).click();
      await decision.getByRole("button", { name: text.resume }).click();
      await expect(decision.getByText(text.saved("Under Review"))).toBeVisible();
      await expect(
        own.getByRole("region", { name: text.history, exact: true }).getByText(text.resumed),
      ).toBeVisible();
      await own.context().close();
    });

    test("rejects with a reason that the author reads, and links a duplicate", async ({
      browser,
      page,
      request,
    }) => {
      // Several people take many steps here.
      test.slow();
      const place = await preparePlace(request);
      const { submitter, form } = place;
      const first = await submitIntakeRequest(request, place, submitter, form, {
        title: "Sign-in fails",
      });
      const second = await submitIntakeRequest(request, place, submitter, form, {
        title: "Cannot sign in",
      });
      await signInAndOpen(page, place.owner, text, `${place.intakePath}/requests/${first.id}`);
      const decision = decisionOf(page, text);
      await decision.getByRole("button", { name: text.reject }).click();
      await decision.getByRole("button", { name: text.rejectRequest }).click();
      await expect(decision.getByText(text.reasonMissing)).toBeVisible();
      await decision.getByLabel(text.reason, { exact: true }).fill("The page works as intended");
      await decision.getByRole("button", { name: text.rejectRequest }).click();
      await expect(decision.getByText(text.saved("Rejected"))).toBeVisible();

      const path = `${place.intakePath}/requests/${first.id}`;
      const own = await openAs(browser, path, text, submitter);
      await expect(own.getByText("The page works as intended")).toBeVisible();
      await own.context().close();

      await decision.getByRole("button", { name: text.reopen }).click();
      await decision.getByRole("button", { name: text.reopenRequest }).click();
      await expect(decision.getByText(text.saved("Under Review"))).toBeVisible();

      await page.goto(`${place.intakePath}/requests/${second.id}`);
      await decision.getByRole("button", { name: text.duplicate }).click();
      await decision.getByRole("button", { name: text.duplicate }).click();
      await expect(decision.getByText(text.originalMissing)).toBeVisible();
      await expect(decision.getByLabel(text.search)).toBeFocused();
      await page.keyboard.type("fails");
      await expect(decision.getByRole("listitem")).toHaveCount(1);
      await decision.getByRole("button", { name: /Sign-in fails/ }).click();
      await decision.getByRole("button", { name: text.duplicate }).click();
      await expect(decision.getByText(text.saved("Duplicate"))).toBeVisible();
      const details = page.getByRole("main");
      await expect(details.getByText(text.repeats, { exact: true })).toBeVisible();
      await details.getByRole("link", { name: "Sign-in fails" }).click();
      await expect(page).toHaveURL(`${place.intakePath}/requests/${first.id}`);
      await expect(page.getByRole("heading", { name: "Sign-in fails" })).toBeVisible();
      expect(await countWorkItems(request, place)).toBe(0);
    });

    test("accepts with a corrected value, and stays accepted while the work goes on", async ({
      page,
      request,
    }) => {
      // Several people take many steps here.
      test.slow();
      const place = await preparePlace(request);
      const { workspace, owner, options, statuses } = place;
      const { id } = await submitIntakeRequest(request, place, place.submitter, place.form, {
        title: "Sign-in fails",
        answers: { Steps: "# Open the page\nEnter a password", Severity: options.Minor },
      });
      await signInAndOpen(page, owner, text, `${place.intakePath}/requests/${id}`);
      const decision = decisionOf(page, text);
      await decision.getByRole("button", { name: text.accept }).click();
      await expect(decision.getByRole("heading", { name: text.accept })).toBeFocused();
      await expect(decision.getByLabel(text.list, { exact: true })).toHaveValue(place.listId);
      await expect(decision.getByLabel(text.title, { exact: true })).toHaveValue("Sign-in fails");
      const severity = decision.getByLabel(text.severityRequired);
      await expect(severity).toHaveValue(options.Minor ?? "");
      await expect(decision.getByRole("textbox", { name: text.description })).toContainText(
        "# Open the page",
      );

      // Without the value, the list takes nothing, and the request stays as it was.
      await severity.selectOption("");
      await decision.getByLabel(text.title, { exact: true }).fill("Sign-in fails in Firefox");
      await decision.getByRole("button", { name: text.acceptSubmit }).click();
      await expect(decision.getByText(text.refused)).toBeVisible();
      await expect(severity).toBeFocused();
      await expect(severity).toHaveAttribute("aria-invalid", "true");
      await expect(decision.getByLabel(text.title, { exact: true })).toHaveValue(
        "Sign-in fails in Firefox",
      );
      expect(await countWorkItems(request, place)).toBe(0);
      expect((await readIntakeRequest(request, place, id)).status.kind).toBe("submitted");

      await severity.selectOption("Critical");
      await decision.getByRole("button", { name: text.acceptSubmit }).click();
      await expect(decision.getByText(text.accepted)).toBeVisible();
      const item = await readWorkItem(request, workspace, owner, "ATL-1");
      expect(item.title).toBe("Sign-in fails in Firefox");
      expect(item.customFields).toMatchObject({ severity: options.Critical });
      expect(item.description).toBe("**Steps**\n\n\\# Open the page\\\nEnter a password");

      await decision.getByRole("link", { name: text.openItem }).click();
      await expect(page).toHaveURL(`/${workspace.slug}/work-items/ATL-1`);
      await expect(page.getByText(text.fromRequest)).toBeVisible();
      await allowTransition(request, workspace, owner, place.listId, [
        statuses.Pending,
        statuses.Done,
      ]);
      await changeWorkItem(request, workspace, owner, "ATL-1", {
        expectedStatusId: statuses.Pending,
        statusId: statuses.Done,
      });
      await page.getByRole("link", { name: "Sign-in fails", exact: true }).click();
      const main = page.getByRole("main");
      await expect(main.getByText("Accepted", { exact: true })).toBeVisible();
      await expect(main.getByText("Sign-in fails", { exact: true })).toBeVisible();
      await expect(main.getByRole("link", { name: /^ATL-1/ })).toBeVisible();
      const kept = await readIntakeRequest(request, place, id);
      expect(kept.status.kind).toBe("accepted");
      expect(kept.answers.map(({ value }) => value)).toEqual([
        "# Open the page\nEnter a password",
        options.Minor,
      ]);
    });

    test("makes one work item when two reviewers accept at the same time", async ({
      browser,
      page,
      request,
    }) => {
      // Several people take many steps here.
      test.slow();
      const place = await preparePlace(request);
      const { id } = await submitIntakeRequest(request, place, place.submitter, place.form, {
        title: "Sign-in fails",
        answers: { Severity: place.options.Minor },
      });
      const path = `${place.intakePath}/requests/${id}`;
      await signInAndOpen(page, place.owner, text, path);
      const other = await openAs(browser, path, text, await addReviewer(request, place));

      // Both requests are on their way before the API gets the first one.
      const areBothSent = Promise.withResolvers<void>();
      let sentCount = 0;
      const pages = [page, other];
      for (const each of pages) {
        await each.route(/\/accept$/, async (route) => {
          sentCount += 1;
          if (sentCount === pages.length) areBothSent.resolve();
          await areBothSent.promise;
          await route.continue();
        });
        await decisionOf(each, text).getByRole("button", { name: text.accept }).click();
      }
      await Promise.all(
        pages.map((each) =>
          decisionOf(each, text).getByRole("button", { name: text.acceptSubmit }).click(),
        ),
      );
      await expect
        .poll(async () => {
          const counts = await Promise.all(
            pages.flatMap((each) => [
              each.getByText(text.accepted).count(),
              each.getByText(text.repeated).count(),
            ]),
          );
          return counts.toSorted((one, two) => one - two);
        })
        .toEqual([0, 0, 1, 1]);
      expect(await countWorkItems(request, place)).toBe(1);
      await other.context().close();
    });

    test("keeps what somebody typed when another reviewer was faster", async ({
      page,
      request,
    }) => {
      const place = await preparePlace(request);
      const { id } = await submitIntakeRequest(request, place, place.submitter, place.form, {
        title: "Sign-in fails",
      });
      await signInAndOpen(page, place.owner, text, `${place.intakePath}/requests/${id}`);
      const decision = decisionOf(page, text);
      await decision.getByRole("button", { name: text.reject }).click();
      await decision.getByLabel(text.reason, { exact: true }).fill("Not our product");

      // The other decision arrives while this one is on its way.
      let isDecided = false;
      await page.route(/\/triage$/, async (route) => {
        if (!isDecided) {
          isDecided = true;
          await triageIntakeRequest(request, place, id, { status: "under_review" });
        }
        await route.continue();
      });
      await decision.getByRole("button", { name: text.rejectRequest }).click();
      await expect(decision.getByText(text.changed)).toBeVisible();
      await expect(decision.getByLabel(text.reason, { exact: true })).toHaveValue(
        "Not our product",
      );
      await decision.getByRole("button", { name: text.rejectRequest }).click();
      await expect(decision.getByText(text.saved("Rejected"))).toBeVisible();
      expect((await readIntakeRequest(request, place, id)).status.kind).toBe("rejected");
    });

    test("offers another list when the intended one goes while the form is open", async ({
      page,
      request,
    }) => {
      const place = await preparePlace(request);
      const { workspace, owner, projectId, listId, options } = place;
      await createList(request, workspace, owner, projectId, "Support");
      const { id } = await submitIntakeRequest(request, place, place.submitter, place.form, {
        title: "Sign-in fails",
        answers: { Severity: options.Minor },
      });
      await signInAndOpen(page, owner, text, `${place.intakePath}/requests/${id}`);
      const decision = decisionOf(page, text);
      await decision.getByRole("button", { name: text.accept }).click();
      await decision.getByLabel(text.title, { exact: true }).fill("Sign-in fails in Firefox");
      await trashList(request, place, listId);
      await expect(decision.getByText(text.intendedGone)).toBeVisible();
      await decision.getByLabel(text.list, { exact: true }).selectOption("Support");
      await expect(decision.getByLabel(text.title, { exact: true })).toHaveValue(
        "Sign-in fails in Firefox",
      );
      await decision.getByRole("button", { name: text.acceptSubmit }).click();
      await expect(decision.getByText(text.accepted)).toBeVisible();
      expect((await readWorkItem(request, workspace, owner, "ATL-1")).title).toBe(
        "Sign-in fails in Firefox",
      );
    });

    test("leads the author from the navigation and the inbox to their request alone", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { projectId, listId } = await createWorkplace(request, workspace, owner, [], () => []);
      const place = { workspace, owner, projectId };
      const form = await createIntakeForm(request, place, { name: "Bug report", listId });
      const submitter = await createUser(request, ["user"], "Ada Lovelace");
      await addMemberWith(request, workspace, owner, submitter, ["intake.submit"]);
      const { id } = await submitIntakeRequest(request, place, submitter, form, {
        title: "Sign-in fails",
      });
      await triageIntakeRequest(request, place, id, {
        status: "needs_information",
        message: "Which browser?",
      });

      await signInAndOpen(page, submitter, text, `/${workspace.slug}`);
      const navigation = page.getByRole("navigation", { name: text.navigation });
      const project = navigation.getByRole("treeitem", { name: "Atlas" });
      await project.click();
      // Nothing but the intake is below the project, and the project itself does not open.
      await expect(navigation.getByRole("treeitem")).toHaveText(["Atlas", text.intake]);
      await navigation.getByRole("treeitem", { name: text.intake }).click();
      const intakePath = `/${workspace.slug}/projects/ATL/intake`;
      await expect(page).toHaveURL(intakePath);
      await page.goto(`/${workspace.slug}`);
      await runCommand(
        page,
        text.intake,
        COMMAND_LANGUAGES.find(({ locale }) => locale === text.locale),
      );
      await expect(page).toHaveURL(intakePath);
      await page.getByRole("main").getByRole("link", { name: "Sign-in fails" }).click();
      const main = page.getByRole("main");
      await expect(main.getByText("Needs Information", { exact: true })).toBeVisible();
      await expect(main.getByText("Design")).toHaveCount(0);
      await expect(decisionOf(page, text)).toHaveCount(0);

      await page.goto(`/${workspace.slug}/inbox`);
      const entry = main.getByRole("listitem").filter({ hasText: "Sign-in fails" });
      await expect(entry).toContainText(text.wrote, { timeout: 20_000 });
      await entry.getByRole("link", { name: "Sign-in fails" }).click();
      await expect(page).toHaveURL(`${intakePath}/requests/${id}`);
      await expect(main.getByText("Which browser?").first()).toBeVisible();

      await triageIntakeRequest(request, place, id, { status: "rejected", message: "Too old" });
      await page.goto(`/${workspace.slug}/inbox`);
      await expect(entry).toContainText(text.decided, { timeout: 20_000 });

      await page.goto(`/${workspace.slug}/projects/ATL`);
      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
    });

    test("renames a triage status for those who manage the intake", async ({ page, request }) => {
      const place = await preparePlace(request);
      await submitIntakeRequest(request, place, place.submitter, place.form, {
        title: "Sign-in fails",
      });
      const manager = await createUser(request, ["user"], "Alan Turing");
      await addMemberWith(request, place.workspace, place.owner, manager, [
        "intake.manage",
        "intake.view",
      ]);
      await signInAndOpen(page, manager, text, `/${place.workspace.slug}/settings`);
      await expect(page).toHaveURL(`/${place.workspace.slug}/settings/triage-statuses`);
      await expect(page.getByRole("heading", { name: text.statuses, level: 2 })).toBeVisible();
      await expect(page.getByRole("link", { name: text.general })).toHaveCount(0);
      await page.getByRole("button", { name: `${text.edit}: Submitted` }).click();
      await page.getByLabel(text.name, { exact: true }).fill("Accepted");
      await page.getByRole("button", { name: text.save }).first().click();
      await expect(page.getByText(text.nameTaken)).toBeVisible();
      await page.getByLabel(text.name, { exact: true }).fill("Brand new");
      await page.getByRole("button", { name: text.save }).first().click();
      await expect(page.getByText(text.statusSaved)).toBeVisible();

      await page.goto(place.intakePath);
      const main = page.getByRole("main");
      await expect(main.getByRole("listitem").filter({ hasText: "Sign-in fails" })).toContainText(
        "Brand new",
      );
    });
  });
}

test("stays readable in the dark theme and usable by touch on a phone", async ({
  browser,
  request,
}) => {
  const text = ENGLISH;
  const place = await preparePlace(request);
  const { id } = await submitIntakeRequest(request, place, place.submitter, place.form, {
    title: "Sign-in fails",
    answers: { Steps: "Open the page" },
  });
  await submitIntakeRequest(request, place, place.submitter, place.form, { title: "Slow page" });
  await triageIntakeRequest(request, place, id, {
    status: "needs_information",
    message: "Which browser?",
  });
  await savePreferences(request, place.owner, { theme: "dark" });
  const context = await browser.newContext({
    locale: text.locale,
    hasTouch: true,
    isMobile: true,
    viewport: { width: 390, height: 844 },
  });
  const page = await context.newPage();
  await signInAndOpen(page, place.owner, text, `${place.intakePath}/requests/${id}`);
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  const decision = decisionOf(page, text);

  async function expectUsable(): Promise<void> {
    await page.keyboard.press("Tab");
    expect(await smallTargets(page, "main")).toEqual([]);
    expect(await findFaintParts(page, "main")).toEqual([]);
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow).toBe(0);
  }

  await expect(page.getByText("Which browser?").first()).toBeVisible();
  await expectUsable();
  await decision.getByRole("button", { name: text.duplicate }).tap();
  await expect(decision.getByRole("button", { name: /Slow page/ })).toBeVisible();
  await expectUsable();
  await decision.getByRole("button", { name: "Cancel" }).tap();
  await decision.getByRole("button", { name: text.accept }).tap();
  await expect(decision.getByRole("textbox", { name: text.description })).toBeVisible();
  await expectUsable();
  await page.goto(`/${place.workspace.slug}/settings/triage-statuses`);
  await expect(page.getByText("Needs Information")).toBeVisible();
  await expectUsable();
  await context.close();
});

/** Somebody who may accept requests, with these rights on the fields of the work items. */
async function addReviewerOfFields(
  request: APIRequestContext,
  { workspace, owner }: IntakePlace,
  { viewed, edited }: { viewed: string[]; edited: string[] },
): Promise<Account> {
  const reviewer = await createUser(request, ["user"], "Alan Turing");
  await addMemberWith(request, workspace, owner, reviewer, [
    "folder.view",
    "intake.view",
    "intake.triage",
    "work_item.view",
    "work_item.create",
    ...viewed.map((target) => ({
      permission: "work_item.view_field" as const,
      condition: "ALL" as const,
      target,
    })),
    ...edited.map((target) => ({
      permission: "work_item.edit_field" as const,
      condition: "ALL" as const,
      target,
    })),
  ]);
  return reviewer;
}

/** A request that answers "Steps", which is for the description, and the custom fields Budget and Margin. */
async function submitBudgetRequest(request: APIRequestContext) {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const fields = [
    { key: "budget", name: "Budget", type: "text" },
    { key: "margin", name: "Margin", type: "text" },
  ] as const;
  const { projectId, listId } = await createWorkplace(request, workspace, owner, fields, () => []);
  const place = { workspace, owner, projectId };
  const form = await createIntakeForm(request, place, {
    name: "Purchase",
    listId,
    questions: [
      { type: "long_text", label: "Steps" },
      { fieldId: await findFieldId(request, place, "budget"), label: "Budget" },
      { fieldId: await findFieldId(request, place, "margin"), label: "Margin" },
    ],
  });
  const submitter = await addSubmitter(request, place);
  const { id } = await submitIntakeRequest(request, place, submitter, form, {
    title: "New laptop",
    answers: { Steps: "Order it", Budget: "About 4711", Margin: "Thin 0815" },
  });
  return { ...place, id, path: `/${workspace.slug}/projects/ATL/intake/requests/${id}` };
}

test("carries no answer over that the reviewer may not fill in, until they leave it out", async ({
  browser,
  request,
}) => {
  const { id, path, ...place } = await submitBudgetRequest(request);
  const reviewer = await addReviewerOfFields(request, place, {
    viewed: ["status", "description", "budget"],
    edited: ["description"],
  });
  const page = await openAs(browser, path, ENGLISH, reviewer);
  const decision = decisionOf(page, ENGLISH);
  await decision.getByRole("button", { name: ENGLISH.accept }).click();
  const description = decision.getByRole("textbox", { name: ENGLISH.description });
  await expect(description).toContainText("Order it");
  await expect(description).not.toContainText("4711");
  await expect(description).not.toContainText("0815");
  const kept = decision.getByRole("region", { name: "Answers that stay in the request" });
  await expect(kept.getByRole("listitem")).toContainText([
    /Budget.*You may not fill in this field/s,
    /Margin.*You may not view this field/s,
  ]);

  const accept = decision.getByRole("button", { name: ENGLISH.acceptSubmit });
  await accept.click();
  const leaveBudget = kept.getByRole("checkbox", { name: "Leave out the answer to Budget" });
  await expect(leaveBudget).toBeFocused();
  await expect(kept.getByText(/^The request is not accepted yet, because/)).toHaveCount(2);
  await expect(decision.getByText(ENGLISH.refused)).toBeVisible();
  // The focus from the refusal shows no ring until the keyboard moves it.
  await page.keyboard.press("Tab");
  expect(await findFaintParts(page, "main")).toEqual([]);
  expect((await readIntakeRequest(request, place, id)).status.kind).toBe("submitted");

  await leaveBudget.press("Space");
  await accept.click();
  const leaveMargin = kept.getByRole("checkbox", { name: "Leave out the answer to Margin" });
  await expect(leaveMargin).toBeFocused();
  await leaveMargin.press("Space");
  await accept.click();
  await expect(decision.getByText(ENGLISH.accepted)).toBeVisible();
  const item = await readWorkItem(request, place.workspace, place.owner, "ATL-1");
  expect(item.description).toBe("**Steps**\n\nOrder it");
  expect(JSON.stringify(item.customFields)).not.toMatch(/4711|0815/);
});

test("names what gets lost when the reviewer may not write the description", async ({
  browser,
  request,
}) => {
  const { path, ...place } = await submitBudgetRequest(request);
  const reviewer = await addReviewerOfFields(request, place, {
    viewed: ["status", "budget", "margin"],
    edited: ["budget", "margin"],
  });
  const page = await openAs(browser, path, ENGLISH, reviewer);
  const decision = decisionOf(page, ENGLISH);
  await decision.getByRole("button", { name: ENGLISH.accept }).click();
  await expect(decision.getByLabel("Budget")).toHaveValue("About 4711");
  await expect(decision.getByRole("textbox", { name: ENGLISH.description })).toHaveCount(0);
  const kept = decision.getByRole("region", { name: "Answers that stay in the request" });
  await expect(kept.getByRole("listitem")).toHaveText([/Steps.*may not write the description/s]);
  await expect(kept.getByRole("checkbox")).toHaveCount(0);
  await decision.getByRole("button", { name: ENGLISH.acceptSubmit }).click();
  await expect(decision.getByText(ENGLISH.accepted)).toBeVisible();
});

test("marks a request as a duplicate of a work item, or of a request in another project", async ({
  page,
  request,
}) => {
  const place = await preparePlace(request);
  const { workspace, owner, submitter, form, listId, options } = place;
  await createWorkItem(request, workspace, owner, {
    listId,
    title: "Repair the sign-in",
    customFields: { severity: options.Minor },
  });
  const billingListId = await createProject(request, workspace, owner, "Billing", "BIL");
  const billing = {
    workspace,
    owner,
    projectId: await findProjectId(request, workspace, owner, "Billing"),
  };
  const billingForm = await createIntakeForm(request, billing, {
    name: "Invoice problem",
    listId: billingListId,
  });
  await submitIntakeRequest(request, billing, owner, billingForm, { title: "Wrong invoice" });
  const first = await submitIntakeRequest(request, place, submitter, form, { title: "No login" });
  const second = await submitIntakeRequest(request, place, submitter, form, { title: "Invoices" });

  await signInAndOpen(page, owner, ENGLISH, `${place.intakePath}/requests/${first.id}`);
  const decision = decisionOf(page, ENGLISH);
  const main = page.getByRole("main");
  const duplicate = decision.getByRole("button", { name: ENGLISH.duplicate });
  await duplicate.click();
  await decision.getByRole("radio", { name: "A work item" }).click();
  await decision.getByLabel("Search by title or key").fill("Repair");
  await decision.getByRole("button", { name: /Repair the sign-in/ }).click();
  await duplicate.click();
  await expect(decision.getByText(ENGLISH.saved("Duplicate"))).toBeVisible();
  await expect(main.getByRole("link", { name: /^ATL-1/ })).toBeVisible();

  await page.goto(`${place.intakePath}/requests/${second.id}`);
  await duplicate.click();
  const project = decision.getByLabel("Project", { exact: true });
  await expect(project.locator("option:checked")).toHaveText("Atlas");
  await expect(decision.getByRole("button", { name: /No login/ })).toBeVisible();
  await project.selectOption("Billing");
  await expect(decision.getByRole("listitem")).toHaveText([/Wrong invoice/]);
  await decision.getByRole("button", { name: /Wrong invoice/ }).click();
  await duplicate.click();
  await expect(decision.getByText(ENGLISH.saved("Duplicate"))).toBeVisible();
  await main.getByRole("link", { name: "Wrong invoice" }).click();
  await expect(page.getByRole("heading", { name: "Wrong invoice" })).toBeVisible();
  await expect(page).toHaveURL(/projects\/BIL\/intake/);
});

test("reorders and recolors the triage statuses", async ({ page, request }) => {
  const place = await preparePlace(request);
  const path = `/${place.workspace.slug}/settings/triage-statuses`;
  await signInAndOpen(page, place.owner, ENGLISH, path);
  const statuses = page.getByRole("region", { name: "Order" }).getByRole("listitem");
  await expect(statuses.first()).toContainText("Submitted");
  await page.getByRole("button", { name: "Move Submitted down" }).press("Enter");
  await page.getByRole("button", { name: "Save order" }).click();
  await page.getByRole("button", { name: "Edit: Snoozed" }).click();
  await page.getByLabel("Color", { exact: true }).fill("#30a46c");
  await page.getByRole("button", { name: ENGLISH.save, exact: true }).click();
  await expect(page.getByText("The changes to Snoozed are saved.")).toBeVisible();

  await page.reload();
  await expect(statuses.nth(0)).toContainText("Under Review");
  await expect(statuses.nth(1)).toContainText("Submitted");
  await page.getByRole("button", { name: "Edit: Snoozed" }).click();
  await expect(page.getByLabel("Color", { exact: true })).toHaveValue("#30a46c");
});
