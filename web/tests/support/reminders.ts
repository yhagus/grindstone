import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { COMMAND_LANGUAGES } from "./commands";
import { COMMENT_LANGUAGES } from "./comments";
import { apiUrl } from "./environment";
import { INBOX_LANGUAGES } from "./inbox";

type Schemas = components["schemas"];
type Reminder = Schemas["v1Reminder"];

const [ENGLISH_INBOX, INDONESIAN_INBOX] = INBOX_LANGUAGES;
const [ENGLISH_COMMENTS, INDONESIAN_COMMENTS] = COMMENT_LANGUAGES;
const [ENGLISH_COMMANDS, INDONESIAN_COMMANDS] = COMMAND_LANGUAGES;

/** What reminders say in each language, together with the inbox around them. */
export const REMINDER_LANGUAGES = [
  {
    ...ENGLISH_INBOX,
    commandTexts: ENGLISH_COMMANDS,
    commentTexts: ENGLISH_COMMENTS,
    remindersView: "Reminders",
    remindMe: "Remind me",
    command: "Set a reminder",
    newReminder: "New reminder",
    changeTitle: "Change reminder",
    private: /^Only you see this reminder/,
    moment: "Date and time",
    zone: (name: string) => `Time zone: ${name}`,
    note: "Note",
    noteOptional: "Note (optional)",
    submit: "Set reminder",
    save: "Save",
    laterToday: /^Later today/,
    tomorrow: /^Tomorrow/,
    nextWeek: /^Next week/,
    scheduled: "Scheduled",
    noneScheduled: "You have no reminder ahead of you.",
    change: "Change",
    cancel: "Cancel reminder",
    keep: "Keep it",
    invalidMoment: "Enter a date and time in the future.",
    noteMissing: "Write what to remind you of.",
    delivered:
      "This reminder has arrived in your inbox, so it can no longer be changed. Nothing was saved.",
    aboutItem: (item: string) => `Reminder about ${item}`,
    aboutComment: (item: string) => `Reminder about a comment on ${item}`,
    unavailableItem: "Reminder about a work item that is not available to you",
    set: (time: string) => `The reminder arrives on ${time}.`,
    midnight: "5 Jan 2099, 00:00",
    later: "6 Jan 2099, 00:30",
    tomorrowMorning: "6 Jan 2099, 09:00",
    dueDate: "Due date",
    leaveQuestion: "Leave without saving?",
    stay: "Keep editing",
    discard: "Discard",
  },
  {
    ...INDONESIAN_INBOX,
    commandTexts: INDONESIAN_COMMANDS,
    commentTexts: INDONESIAN_COMMENTS,
    remindersView: "Pengingat",
    remindMe: "Ingatkan saya",
    command: "Pasang pengingat",
    newReminder: "Pengingat baru",
    changeTitle: "Ubah pengingat",
    private: /^Hanya Anda yang melihat pengingat ini/,
    moment: "Tanggal dan waktu",
    zone: (name: string) => `Zona waktu: ${name}`,
    note: "Catatan",
    noteOptional: "Catatan (opsional)",
    submit: "Pasang pengingat",
    save: "Simpan",
    laterToday: /^Nanti hari ini/,
    tomorrow: /^Besok/,
    nextWeek: /^Minggu depan/,
    scheduled: "Terjadwal",
    noneScheduled: "Tidak ada pengingat yang akan datang.",
    change: "Ubah",
    cancel: "Batalkan pengingat",
    keep: "Jangan batalkan",
    invalidMoment: "Masukkan tanggal dan waktu yang akan datang.",
    noteMissing: "Tulis apa yang perlu diingatkan.",
    delivered:
      "Pengingat ini sudah masuk ke kotak masuk Anda, jadi tidak dapat diubah lagi. Tidak ada yang disimpan.",
    aboutItem: (item: string) => `Pengingat tentang ${item}`,
    aboutComment: (item: string) => `Pengingat tentang komentar di ${item}`,
    unavailableItem: "Pengingat tentang item kerja yang tidak tersedia untuk Anda",
    set: (time: string) => `Pengingat tiba pada ${time}.`,
    midnight: "5 Jan 2099, 00.00",
    later: "6 Jan 2099, 00.30",
    tomorrowMorning: "6 Jan 2099, 09.00",
    dueDate: "Tenggat",
    leaveQuestion: "Tinggalkan halaman tanpa menyimpan?",
    stay: "Lanjutkan mengedit",
    discard: "Buang",
  },
] as const;
export const [ENGLISH] = REMINDER_LANGUAGES;
export type ReminderText = (typeof REMINDER_LANGUAGES)[number];

/** The form for a reminder and the list of those that did not arrive yet. */
export function remindersOf(page: Page, text: ReminderText = ENGLISH) {
  const form = page.getByRole("dialog", {
    name: new RegExp(`^(${text.remindMe}|${text.changeTitle})$`),
  });
  const scheduled = page.getByRole("region", { name: text.scheduled });
  const rows = scheduled.getByRole("listitem");
  return {
    form,
    moment: form.getByLabel(text.moment),
    note: form.getByRole("textbox", { name: new RegExp(`^${text.note}`) }),
    submit: form.getByRole("button", { name: text.submit, exact: true }),
    save: form.getByRole("button", { name: text.save, exact: true }),
    preset: (name: RegExp): Locator => form.getByRole("button", { name }),
    scheduled,
    rows,
    row: (words: string): Locator => rows.filter({ hasText: words }),
  };
}

function remindersUrl(workspace: { id: string }): string {
  return `${apiUrl}/api/v1/workspaces/${workspace.id}/reminders`;
}

/** What the API still has to deliver to the user. */
export async function readReminders(
  request: APIRequestContext,
  workspace: { id: string },
  user: Account,
): Promise<Reminder[]> {
  return asUser(request, user, async (headers) => {
    const answer = await request.get(remindersUrl(workspace), { headers });
    expect(answer.status()).toBe(200);
    const { items }: Schemas["v1ListRemindersResponse"] = await answer.json();
    return items;
  });
}

/** Sets a reminder as another device of the user would. */
export async function createReminder(
  request: APIRequestContext,
  workspace: { id: string },
  user: Account,
  data: Schemas["ReminderServiceCreateReminderBody"],
): Promise<Reminder> {
  return asUser(request, user, async (headers) => {
    const answer = await request.post(remindersUrl(workspace), { headers, data });
    expect(answer.status(), await answer.text()).toBe(201);
    return answer.json();
  });
}

/** Cancels a reminder as another device of the user would. */
export async function cancelReminder(
  request: APIRequestContext,
  workspace: { id: string },
  user: Account,
  reminderId: string,
): Promise<void> {
  await asUser(request, user, async (headers) => {
    const url = `${remindersUrl(workspace)}/${reminderId}`;
    expect((await request.delete(url, { headers })).status()).toBe(204);
  });
}

const MINUTE_MS = 60_000;

/**
 * The next full minute in UTC that leaves `margin` milliseconds to set reminders for it, because they have no
 * seconds. Waiting for it takes up to a minute and the margin.
 */
export function findNextMinute(margin = 20_000): string {
  const next = Math.ceil((Date.now() + margin) / MINUTE_MS) * MINUTE_MS;
  return new Date(next).toISOString().slice(0, "2099-01-05T09:00".length);
}
