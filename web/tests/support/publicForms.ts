import { expect } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { asUser, createUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl, webUrl } from "./environment";
import { createIntakeForm, findFieldId } from "./intake";
import type { IntakeForm, IntakePlace } from "./intake";
import { createWorkplace } from "./workItems";
import { assignRoles, readRole } from "./workspaceRoles";
import { addMember, createWorkspace } from "./workspaces";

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

/** A project with a form to publish, whose list "Design" and other form "Salaries" the public must not learn of. */
export interface PublicFormPlace extends IntakePlace {
  /** Somebody with the role Member, which includes to submit requests but not to publish a form. */
  member: Account;
  listId: string;
  /** "Bug report": Steps is required, Severity has the choices Blocking and Minor, and files are welcome. */
  form: IntakeForm;
  intakePath: string;
}

export async function createPublicFormPlace(
  request: APIRequestContext,
  attachments: IntakeForm["attachments"] = "optional",
): Promise<PublicFormPlace> {
  const owner = await createUser(request, ["user"], "Ada Lovelace");
  const member = await createUser(request, ["user"], "Grace Hopper");
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, member);
  const role = await readRole(request, workspace, owner, "Member");
  await assignRoles(request, workspace, owner, member, [role]);
  const { projectId, listId } = await createWorkplace(
    request,
    workspace,
    owner,
    [SEVERITY],
    () => [],
  );
  const place = { workspace, owner, projectId };
  const fieldId = await findFieldId(request, place, SEVERITY.key);
  await createIntakeForm(request, place, { name: "Salaries", listId });
  const form = await createIntakeForm(request, place, {
    name: "Bug report",
    description: "Tell us what went wrong.",
    listId,
    attachments,
    questions: [
      { type: "long_text", label: "Steps", isRequired: true, help: "One step on each line." },
      { fieldId, label: "Severity" },
    ],
  });
  const intakePath = `/${workspace.slug}/projects/ATL/intake`;
  return { ...place, member, listId, form, intakePath };
}

/** Publishes or withdraws the form as the owner, through the API, and returns its state. */
async function changeAudience(
  request: APIRequestContext,
  { workspace, owner, projectId, form }: PublicFormPlace,
  action: "publish" | "withdraw",
): Promise<IntakeForm["publication"]> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/projects/${projectId}/intake-forms/${form.id}/${action}`;
    const change = await request.post(url, { headers });
    expect(change.status(), await change.text()).toBe(200);
    const { publication }: IntakeForm = await change.json();
    return publication;
  });
}

/** Publishes the form and returns its link. */
export async function publishForm(
  request: APIRequestContext,
  place: PublicFormPlace,
): Promise<string> {
  const { token } = await changeAudience(request, place, "publish");
  return `${webUrl}/public/form#token=${token}`;
}

export async function withdrawForm(
  request: APIRequestContext,
  place: PublicFormPlace,
): Promise<void> {
  await changeAudience(request, place, "withdraw");
}

/** What the public access of a form and the published form say in each language. */
export const PUBLIC_FORM_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    action: "Public access",
    dialog: "Public access to Bug report",
    inList: (status: string) => `Bug report: ${status}. Show public access`,
    statusMembers: "Only members",
    statusOpen: "Public",
    membersOnly:
      "Only members of this workspace who may submit requests in this project can use this form.",
    everybody: "Everybody who has the link can send a request with this form, without signing in.",
    switchedOff:
      "Public sharing is turned off for this installation. Only an administrator can turn it on.",
    publish: "Publish",
    seen: "They see the name, the description and these questions: “Steps”; “Severity” with the choices Blocking, Minor.",
    staysPrivate: /^The project, the list and all requests stay private\./,
    submitPublish: "Publish to everybody with the link",
    published: "It is published. Everybody with the link can send a request now.",
    link: "Public link",
    badge: "Public. Show public access",
    badgeOff: "Public link off. Show public access",
    withdraw: "Withdraw",
    submitWithdraw: "Withdraw the link",
    withdrawn: "It is withdrawn. The link does not work any more.",
    history: "History",
    entries: ["Ada Lovelace withdrew the link", "Ada Lovelace published it"],
    notFound: "Nothing to read here",
    title: "Title",
    steps: "Steps (required)",
    severity: "Severity",
    choose: "Choose files",
    files: "Files",
    fileSent: "Sent",
    retry: "Try again",
    submit: "Submit request",
    sendAgain: "Send again",
    answerMissing: "This question needs an answer.",
    done: "Your request is submitted",
    another: "Submit another request",
    closed: "This form no longer takes requests",
    copy: "Copy your text",
    copied: "Your text is copied.",
    anonymous: "Anonymous",
    submittedBy: "Submitted by",
    cannotAnswer: /They hear nothing of what happens here and cannot answer\.$/,
    attachedBy: /Attached by Anonymous/,
    onlyTeam:
      "Only the team reads this, because the request came without an account and nobody can answer it.",
    memberDone: "Request submitted",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    action: "Akses publik",
    dialog: "Akses publik ke Bug report",
    inList: (status: string) => `Bug report: ${status}. Tampilkan akses publik`,
    statusMembers: "Hanya anggota",
    statusOpen: "Publik",
    membersOnly:
      "Hanya anggota ruang kerja ini yang boleh mengirim permintaan di proyek ini yang dapat memakai formulir ini.",
    everybody:
      "Semua orang yang memiliki tautan dapat mengirim permintaan dengan formulir ini tanpa masuk.",
    switchedOff:
      "Berbagi ke publik dinonaktifkan untuk instalasi ini. Hanya administrator yang dapat mengaktifkannya.",
    publish: "Terbitkan",
    seen: "Mereka melihat nama, deskripsi, dan pertanyaan ini: “Steps”; “Severity” dengan pilihan Blocking, Minor.",
    staysPrivate: /^Proyek, daftar, dan semua permintaan tetap pribadi\./,
    submitPublish: "Terbitkan untuk semua yang memiliki tautan",
    published:
      "Sudah diterbitkan. Semua orang yang memiliki tautan sekarang dapat mengirim permintaan.",
    link: "Tautan publik",
    badge: "Publik. Tampilkan akses publik",
    badgeOff: "Tautan publik nonaktif. Tampilkan akses publik",
    withdraw: "Tarik",
    submitWithdraw: "Tarik tautan",
    withdrawn: "Sudah ditarik. Tautannya tidak berfungsi lagi.",
    history: "Riwayat",
    entries: ["Ada Lovelace menarik tautannya", "Ada Lovelace menerbitkannya"],
    notFound: "Tidak ada yang dapat dibaca di sini",
    title: "Judul",
    steps: "Steps (wajib)",
    severity: "Severity",
    choose: "Pilih berkas",
    files: "Berkas",
    fileSent: "Terkirim",
    retry: "Coba lagi",
    submit: "Kirim permintaan",
    sendAgain: "Kirim lagi",
    answerMissing: "Pertanyaan ini memerlukan jawaban.",
    done: "Permintaan Anda terkirim",
    another: "Kirim permintaan lain",
    closed: "Formulir ini tidak lagi menerima permintaan",
    copy: "Salin teks Anda",
    copied: "Teks Anda sudah disalin.",
    anonymous: "Anonim",
    submittedBy: "Dikirim oleh",
    cannotAnswer: /tidak diberi tahu apa pun yang terjadi di sini dan tidak dapat menjawab\.$/,
    attachedBy: /Dilampirkan oleh Anonim/,
    onlyTeam:
      "Hanya tim yang membaca ini, karena permintaannya dikirim tanpa akun dan tidak ada yang dapat menjawabnya.",
    memberDone: "Permintaan terkirim",
  },
] as const;
export type PublicFormText = (typeof PUBLIC_FORM_LANGUAGES)[number];
const [ENGLISH] = PUBLIC_FORM_LANGUAGES;

/** The dialog about who can use the form without an account. */
export function formAccessOf(page: Page, text: PublicFormText = ENGLISH) {
  const dialog = page.getByRole("dialog", { name: text.dialog });
  return {
    dialog,
    publish: dialog.getByRole("button", { name: text.publish, exact: true }),
    withdraw: dialog.getByRole("button", { name: text.withdraw, exact: true }),
    link: dialog.getByRole("textbox", { name: text.link }),
    history: dialog.getByRole("region", { name: text.history }).getByRole("listitem"),
  };
}

/** The fields and buttons of the published form. */
export function publicFormOf(page: Page, text: PublicFormText = ENGLISH) {
  const main = page.getByRole("main");
  return {
    title: main.getByLabel(text.title, { exact: true }),
    steps: main.getByLabel(text.steps),
    severity: main.getByLabel(text.severity),
    choose: main.getByRole("button", { name: text.choose }),
    files: main.getByRole("list", { name: text.files }).getByRole("listitem"),
    submit: main.getByRole("button", { name: text.submit, exact: true }),
    done: main.getByRole("heading", { name: text.done }),
    closed: main.getByRole("heading", { name: text.closed }),
  };
}
