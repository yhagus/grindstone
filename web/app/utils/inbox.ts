import type { LocationQueryValue } from "vue-router";

import type { components } from "../generated/api";
import { fromLocalDateTime, readToday } from "./dates";
import { HOURS_UNTIL_LATER, toMorning } from "./dayPresets";
import { toIntakeRequestPath } from "./intake";
import { hideReminderSource, toReminderSourceLink } from "./reminders";
import { toWorkItemPath } from "./workItems";
import { toNodePath } from "./workspaceTree";

export type InboxCounts = components["schemas"]["v1InboxCounts"];
export type InboxEntry = components["schemas"]["v1InboxEntry"];
export type InboxNotification = components["schemas"]["v1Notification"];
export type InboxChange = Pick<
  components["schemas"]["InboxServiceUpdateInboxBody"],
  "isRead" | "isArchived" | "snooze"
>;

/** The ID of the destination, which stored favorites refer to. */
export const INBOX_DESTINATION = "inbox";

/** The views in the order of their tabs. The API knows them by these names, and so does the address. */
export const INBOX_VIEWS = [
  "all",
  "unread",
  "mentions",
  "replies",
  "assigned_comments",
  "assigned_work_items",
  "reminders",
  "snoozed",
  "archived",
] as const;
export type InboxView = (typeof INBOX_VIEWS)[number];

const COUNT_KEYS: Record<InboxView, keyof InboxCounts> = {
  all: "all",
  unread: "unread",
  mentions: "mentions",
  replies: "replies",
  assigned_comments: "assignedComments",
  assigned_work_items: "assignedWorkItems",
  reminders: "reminders",
  snoozed: "snoozed",
  archived: "archived",
};

/** How many unread notifications the view has. */
export function countUnread(counts: InboxCounts | undefined, view: InboxView): number {
  return counts?.[COUNT_KEYS[view]] ?? 0;
}

/** The view that `?view=` names. Everything else means "all". */
export function readInboxView(
  name: LocationQueryValue | LocationQueryValue[] | undefined,
): InboxView {
  return INBOX_VIEWS.find((view) => view === name) ?? "all";
}

/** Where the notification leads. `undefined` for one that is about nothing the user can open. */
export function toNotificationSource(
  slug: string,
  { item, page, comment, approval, reminder, intakeRequest }: InboxNotification,
): { path: string; query?: { comment: string } | { approval: string } } | undefined {
  if (intakeRequest) return { path: toIntakeRequestPath(slug, intakeRequest) };
  if (!item && !page) return toReminderSourceLink(slug, reminder?.source);
  const path = item ? toWorkItemPath(slug, item.key) : page && toNodePath(slug, "page", page.id);
  if (!path) return undefined;
  if (approval) return { path, query: { approval: approval.requestId } };
  return comment ? { path, query: { comment: comment.id } } : { path };
}

/**
 * The entries once the user cannot see the work items or pages with these IDs any more. What is about one of them
 * goes. A reminder
 * stays, because its note and time are the user's own, but it no longer says what it is about.
 */
export function hideLostSources(
  entries: readonly InboxEntry[],
  lostIds: readonly string[],
): InboxEntry[] {
  return entries
    .filter(
      ({ notifications }) =>
        !notifications.some(({ item, page }) => {
          const id = (item ?? page)?.id;
          return id !== undefined && lostIds.includes(id);
        }),
    )
    .map((entry) => ({
      ...entry,
      notifications: entry.notifications.map((notification) =>
        notification.reminder
          ? { ...notification, reminder: hideReminderSource(notification.reminder, lostIds) }
          : notification,
      ),
    }));
}

/** What the user can do with entries of the inbox. */
export type InboxAction = "read" | "unread" | "snooze" | "unsnooze" | "archive" | "unarchive";

/** What to offer for `entries` of the view, in this order. */
export function listInboxActions(view: InboxView, entries: readonly InboxEntry[]): InboxAction[] {
  const reading: InboxAction[] = [];
  if (entries.some(({ unreadCount }) => unreadCount > 0)) reading.push("read");
  if (entries.some(({ count, unreadCount }) => unreadCount < count)) reading.push("unread");
  if (view === "archived") return [...reading, "unarchive"];
  if (view === "snoozed") return [...reading, "snooze", "unsnooze", "archive"];
  return [...reading, "snooze", "archive"];
}

/** `until` is the end of a snooze. */
export function toInboxChange(action: InboxAction, until?: string): InboxChange {
  switch (action) {
    case "read":
      return { isRead: true };
    case "unread":
      return { isRead: false };
    case "archive":
      return { isArchived: true };
    case "unarchive":
      return { isArchived: false };
    case "snooze":
      return { snooze: { until } };
    case "unsnooze":
      return { snooze: {} };
  }
}

/** Whether what `change` changed is no longer in the view. */
export function leavesView(view: InboxView, { isRead, isArchived, snooze }: InboxChange): boolean {
  if (isArchived !== undefined) return isArchived !== (view === "archived");
  if (snooze) return Boolean(snooze.until) !== (view === "snoozed");
  return view === "unread" && isRead === true;
}

/** The entries of the view after `change` of those with `groupKeys`, until the API says it itself. */
export function changeEntries(
  entries: readonly InboxEntry[],
  view: InboxView,
  groupKeys: readonly string[],
  change: InboxChange,
): InboxEntry[] {
  return entries.flatMap((entry) => {
    if (!groupKeys.includes(entry.groupKey)) return entry;
    if (leavesView(view, change)) return [];
    const { isRead, snooze } = change;
    const notifications = entry.notifications.map((notification) => ({
      ...notification,
      isRead: isRead ?? notification.isRead,
      snoozedUntil: snooze ? snooze.until : notification.snoozedUntil,
    }));
    if (isRead === undefined) return { ...entry, notifications };
    return { ...entry, notifications, unreadCount: isRead ? 0 : entry.count };
  });
}

/** The entries of the view after the user read a single notification. */
export function readNotification(
  entries: readonly InboxEntry[],
  view: InboxView,
  notificationId: string,
): InboxEntry[] {
  return entries.flatMap((entry) => {
    const isUnread = entry.notifications.some(({ id, isRead }) => id === notificationId && !isRead);
    if (!isUnread) return entry;
    const unreadCount = entry.unreadCount - 1;
    if (view !== "unread") {
      const notifications = entry.notifications.map((notification) =>
        notification.id === notificationId ? { ...notification, isRead: true } : notification,
      );
      return { ...entry, unreadCount, notifications };
    }
    const notifications = entry.notifications.filter(({ id }) => id !== notificationId);
    return notifications.length > 0
      ? { ...entry, count: entry.count - 1, unreadCount, notifications }
      : [];
  });
}

const HOUR_MS = 60 * 60 * 1000;

export type SnoozePreset = "hours" | "tomorrow" | "week";

/** The ends that a snooze can have with one press: some hours from now, or a morning where the user is. */
export function listSnoozeEnds(
  now: Date,
  timeZone: string,
): { preset: SnoozePreset; until: string }[] {
  const today = readToday(now, timeZone);
  const readMorning = (day: Parameters<typeof toMorning>[1]): string | undefined =>
    fromLocalDateTime(toMorning(today, day), timeZone);
  const ends: { preset: SnoozePreset; until?: string }[] = [
    {
      preset: "hours",
      until: new Date(now.getTime() + HOURS_UNTIL_LATER * HOUR_MS).toISOString(),
    },
    { preset: "tomorrow", until: readMorning("tomorrow") },
    { preset: "week", until: readMorning("nextWeek") },
  ];
  return ends.flatMap(({ preset, until }) => (until ? { preset, until } : []));
}
