import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

type Schemas = components["schemas"];
type Workspace = Schemas["v1WorkspaceView"];
type Settings = Schemas["v1NotificationSettings"];

/** What the notification settings say in each language. */
export const SETTINGS_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    title: "Notification settings",
    inboxTitle: "Inbox",
    assignments: "Assignments",
    mentions: "Mentions",
    replies: "Replies",
    inbox: "Inbox",
    email: "Email",
    push: "Browser push",
    daily: "In the daily digest",
    noPush: "This installation does not offer browser push.",
    noneOffered:
      "This installation offers neither email nor browser push, so everything arrives in the inbox.",
    save: "Save settings",
    saved: "Your settings are saved.",
    unsaved: "Your changes are not saved yet.",
    changedMeanwhile: "These settings changed elsewhere in the meantime.",
    unreachable: "The server could not be reached. Check your connection and try again.",
    quiet: "Quiet hours",
    from: "From",
    until: "Until",
    quietInvalid: "Enter two different times.",
    digestHour: "Daily digest at",
    six: "06:00",
    zone: "Times are in the time zone Asia/Jakarta.",
    zoneBefore:
      "Times are in the time zone UTC. When you save here, they move to that of this device, Asia/Jakarta.",
    noProjects: "No project has choices of its own.",
    project: "Project",
    addProject: "Add project",
    change: "Choose for this project",
    inherit: "Use the workspace choice",
    inheritedMuted: "Same as the workspace: Muted",
    inheritedDaily: "Same as the workspace: Inbox, email in the daily digest",
    own: "Only for this project",
    saveProject: "Save project",
    discard: "Discard changes",
    projectSaved: "The choices for this project are saved.",
    remove: "Remove: Orbit",
    removed: "Orbit follows the whole workspace again.",
    removedElsewhere: "The choices for this project were removed elsewhere in the meantime.",
    leave: "Leave without saving?",
    stay: "Keep editing",
    pushSection: "Browser push in this browser",
    turnOn: "Turn on in this browser",
    turnOff: "Turn off in this browser",
    pushOn: "This browser shows your notifications until you sign out.",
    pushOff: "This browser does not show your notifications.",
    nothingChosen: "No event is set to browser push yet",
    denied: "This browser blocks notifications from this address.",
    dismissed:
      "Nothing was turned on, because the question of the browser stayed without an answer.",
    serviceUnreachable: "The push service of this browser did not answer",
    signOut: "Sign out",
    due: "Due on ",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    title: "Pengaturan notifikasi",
    inboxTitle: "Kotak masuk",
    assignments: "Penugasan",
    mentions: "Sebutan",
    replies: "Balasan",
    inbox: "Kotak masuk",
    email: "Email",
    push: "Push peramban",
    daily: "Dalam ringkasan harian",
    noPush: "Instalasi ini tidak menyediakan push peramban.",
    noneOffered:
      "Instalasi ini tidak menyediakan email maupun push peramban, jadi semuanya tiba di kotak masuk.",
    save: "Simpan pengaturan",
    saved: "Pengaturan Anda sudah disimpan.",
    unsaved: "Perubahan Anda belum disimpan.",
    changedMeanwhile: "Pengaturan ini sudah berubah di tempat lain.",
    unreachable: "Server tidak dapat dihubungi. Periksa koneksi Anda, lalu coba lagi.",
    quiet: "Jam tenang",
    from: "Dari",
    until: "Sampai",
    quietInvalid: "Masukkan dua waktu yang berbeda.",
    digestHour: "Ringkasan harian pukul",
    six: "06.00",
    zone: "Waktu memakai zona waktu Asia/Jakarta.",
    zoneBefore:
      "Waktu memakai zona waktu UTC. Jika Anda menyimpan di sini, waktu beralih ke zona waktu perangkat ini, Asia/Jakarta.",
    noProjects: "Belum ada proyek dengan pilihan sendiri.",
    project: "Proyek",
    addProject: "Tambahkan proyek",
    change: "Pilih untuk proyek ini",
    inherit: "Pakai pilihan ruang kerja",
    inheritedMuted: "Sama dengan ruang kerja: Dibisukan",
    inheritedDaily: "Sama dengan ruang kerja: Kotak masuk, email dalam ringkasan harian",
    own: "Hanya untuk proyek ini",
    saveProject: "Simpan proyek",
    discard: "Buang perubahan",
    projectSaved: "Pilihan untuk proyek ini sudah disimpan.",
    remove: "Hapus: Orbit",
    removed: "Orbit kembali mengikuti seluruh ruang kerja.",
    removedElsewhere: "Pilihan untuk proyek ini sudah dihapus di tempat lain.",
    leave: "Tinggalkan halaman tanpa menyimpan?",
    stay: "Lanjutkan mengedit",
    pushSection: "Push peramban di peramban ini",
    turnOn: "Aktifkan di peramban ini",
    turnOff: "Nonaktifkan di peramban ini",
    pushOn: "Peramban ini menampilkan notifikasi Anda sampai Anda keluar.",
    pushOff: "Peramban ini tidak menampilkan notifikasi Anda.",
    nothingChosen: "Belum ada kejadian yang memakai push peramban",
    denied: "Peramban ini memblokir notifikasi dari alamat ini.",
    dismissed: "Tidak ada yang diaktifkan, karena pertanyaan peramban tidak dijawab.",
    serviceUnreachable: "Layanan push peramban ini tidak menjawab",
    signOut: "Keluar",
    due: "Jatuh tempo pada ",
  },
] as const;
export type SettingsText = (typeof SETTINGS_LANGUAGES)[number];

/** The choices for one group of events in the form for the workspace or a project. */
function eventIn(form: Locator, name: string): Locator {
  return form.getByRole("group", { name, exact: true });
}

/** The open notification settings and their parts. */
export function settingsOf(page: Page, text: SettingsText) {
  const main = page.getByRole("main");
  const project = (name: string): Locator => main.getByRole("region", { name, exact: true });
  return {
    main,
    /** The choices of the whole workspace for one group of events. */
    event: (name: string) => eventIn(main.locator("form").first(), name),
    save: main.getByRole("button", { name: text.save }),
    project,
    /** The choices of a project for one group of events. */
    projectEvent: (projectName: string, name: string) => eventIn(project(projectName), name),
    async addProject(name: string): Promise<void> {
      await main.getByLabel(text.project, { exact: true }).selectOption({ label: name });
      await main.getByRole("button", { name: text.addProject }).click();
      await expect(project(name)).toBeVisible();
    },
    push: main.getByRole("region", { name: text.pushSection }),
  };
}

function settingsUrl(workspace: Workspace): string {
  return `${apiUrl}/api/v1/workspaces/${workspace.id}/notification-settings`;
}

/** What the API holds for the user, as another device would see it. */
export async function readSettings(
  request: APIRequestContext,
  workspace: Workspace,
  user: Account,
): Promise<Settings> {
  return asUser(request, user, async (headers) => {
    const answer = await request.get(settingsUrl(workspace), { headers });
    expect(answer.status()).toBe(200);
    return answer.json();
  });
}

/** Changes the settings of the user from another device. */
export async function changeSettings(
  request: APIRequestContext,
  workspace: Workspace,
  user: Account,
  data: Schemas["NotificationSettingsServiceUpdateNotificationSettingsBody"],
): Promise<void> {
  await asUser(request, user, async (headers) => {
    const answer = await request.patch(settingsUrl(workspace), { headers, data });
    expect(answer.status(), await answer.text()).toBe(200);
  });
}

/** Replaces the choices of the user for one project from another device. */
export async function replaceProjectSettings(
  request: APIRequestContext,
  workspace: Workspace,
  user: Account,
  projectId: string,
  events: Schemas["v1EventDelivery"][],
): Promise<void> {
  await asUser(request, user, async (headers) => {
    const url = `${settingsUrl(workspace)}/projects/${projectId}`;
    const answer = await request.put(url, { headers, data: { events } });
    expect(answer.status(), await answer.text()).toBe(200);
  });
}
