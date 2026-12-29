import type { components } from "../generated/api";
import { findDifferences, rebaseContent } from "./edits";
import { isSame } from "./storedValue";

export type NotificationSettings = components["schemas"]["v1NotificationSettings"];
export type NotificationSettingsChange =
  components["schemas"]["NotificationSettingsServiceUpdateNotificationSettingsBody"];
export type NotificationChannels = NotificationSettings["channels"];
export type EventDelivery = components["schemas"]["v1EventDelivery"];
export type NotificationEventGroup = EventDelivery["event"];

/** How somebody hears of an event. */
export type Delivery = Omit<EventDelivery, "event">;
export type Deliveries = Record<NotificationEventGroup, Delivery>;
/** The choices for one project. `null` where it follows the whole workspace. */
export type ProjectDeliveries = Record<NotificationEventGroup, Delivery | null>;

/** The groups of events in the order shown. */
export const NOTIFICATION_EVENTS = [
  "assignments",
  "mentions",
  "replies",
  "status_changes",
  "due_dates",
  "approvals",
  "followed_items",
] as const satisfies NotificationEventGroup[];

/** The hours in which nothing leaves the application. */
export interface QuietHours {
  isOn: boolean;
  /** Times such as "22:00". They keep a proposal while there are no quiet hours. */
  from: string;
  until: string;
}

/** What the form for the whole workspace edits. The groups of events are fields of their own. */
export interface WorkspaceChoices extends Deliveries {
  quietHours: QuietHours;
  /** A text, because a drop-down list has only those. */
  digestHour: string;
}

const PROPOSED_QUIET_HOURS = { from: "22:00", until: "07:00" };
/** The same as in internal/biz/notification_settings.go. */
const DEFAULT_DELIVERY: Delivery = { inbox: true, email: "off", push: "off" };

function mapEvents<Value>(
  read: (event: NotificationEventGroup) => Value,
): Record<NotificationEventGroup, Value> {
  return {
    assignments: read("assignments"),
    mentions: read("mentions"),
    replies: read("replies"),
    status_changes: read("status_changes"),
    due_dates: read("due_dates"),
    approvals: read("approvals"),
    followed_items: read("followed_items"),
  };
}

function findDelivery(
  events: readonly EventDelivery[],
  name: NotificationEventGroup,
): Delivery | undefined {
  const found = events.find(({ event }) => event === name);
  return found && { inbox: found.inbox, email: found.email, push: found.push };
}

export function readDeliveries(events: readonly EventDelivery[]): Deliveries {
  return mapEvents((event) => findDelivery(events, event) ?? DEFAULT_DELIVERY);
}

export function readProjectDeliveries(events: readonly EventDelivery[]): ProjectDeliveries {
  return mapEvents((event) => findDelivery(events, event) ?? null);
}

/** The choices as the API takes them, without the groups that have none. */
export function listEventDeliveries(deliveries: Partial<ProjectDeliveries>): EventDelivery[] {
  return NOTIFICATION_EVENTS.flatMap((event) => {
    const delivery = deliveries[event];
    return delivery ? [{ event, ...delivery }] : [];
  });
}

export function readWorkspaceChoices(settings: NotificationSettings): WorkspaceChoices {
  const { from, until } = settings.quietHours ?? PROPOSED_QUIET_HOURS;
  return {
    ...readDeliveries(settings.events),
    quietHours: { isOn: Boolean(settings.quietHours), from, until },
    digestHour: String(settings.digestHour),
  };
}

/** The request that leads from the `stored` choices to the `wanted` ones, and changes nothing else. */
export function toSettingsChange(
  stored: WorkspaceChoices,
  wanted: WorkspaceChoices,
): NotificationSettingsChange {
  const { quietHours, digestHour, ...deliveries } = findDifferences(stored, wanted);
  const change: NotificationSettingsChange = { events: listEventDeliveries(deliveries) };
  if (quietHours) {
    const { isOn, from, until } = quietHours;
    change.quietHours = isOn ? { hours: { from, until } } : {};
  }
  if (digestHour !== undefined) change.digestHour = Number(digestHour);
  return change;
}

/** Each channel and each time is a choice of its own, which two devices can change without a conflict. */
export function rebaseWorkspaceChoices(
  before: WorkspaceChoices,
  edited: WorkspaceChoices,
  stored: WorkspaceChoices,
): WorkspaceChoices {
  return {
    ...rebaseContent(before, edited, stored),
    ...mapEvents((event) => rebaseContent(before[event], edited[event], stored[event])),
    quietHours: rebaseQuietHours(before.quietHours, edited.quietHours, stored.quietHours),
  };
}

function rebaseQuietHours(before: QuietHours, edited: QuietHours, stored: QuietHours): QuietHours {
  if (isSame(before, edited)) return stored;
  if (!edited.isOn) return before.isOn ? { ...stored, isOn: false } : stored;
  // Without quiet hours, the stored times are only a proposal.
  return stored.isOn ? rebaseContent(before, edited, stored) : edited;
}

/** The same for one project. `inherited` is what counts for an event without a choice of its own. */
export function rebaseProjectDeliveries(
  before: ProjectDeliveries,
  edited: ProjectDeliveries,
  stored: ProjectDeliveries,
  inherited: Deliveries,
): ProjectDeliveries {
  return mapEvents((event) => {
    const own = edited[event];
    const storedOwn = stored[event];
    if (isSame(before[event], own)) return storedOwn;
    // An edit makes a choice that is gone again.
    if (!own || !storedOwn) return own;
    return rebaseContent(before[event] ?? inherited[event], own, storedOwn);
  });
}

/** Whether browser push has anything to carry, in the workspace or in one of its projects. */
export function carriesPush({ events, projects }: NotificationSettings): boolean {
  return [events, ...projects.map((project) => project.events)]
    .flat()
    .some(({ inbox, push }) => inbox && push === "immediate");
}
