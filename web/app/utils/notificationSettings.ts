import type { components } from "../generated/api";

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
  "followed_items",
] as const satisfies NotificationEventGroup[];

/** What the form for the whole workspace edits. The groups of events are fields of their own. */
export interface WorkspaceChoices extends Deliveries {
  hasQuietHours: boolean;
  /** Times such as "22:00". They keep a proposal while there are no quiet hours. */
  quietFrom: string;
  quietUntil: string;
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
    hasQuietHours: Boolean(settings.quietHours),
    quietFrom: from,
    quietUntil: until,
    digestHour: String(settings.digestHour),
  };
}

/** The request that brings the edited fields of `choices` to the API, and nothing else. */
export function toSettingsChange(
  choices: WorkspaceChoices,
  edits: Partial<WorkspaceChoices>,
): NotificationSettingsChange {
  const change: NotificationSettingsChange = { events: listEventDeliveries(edits) };
  const { hasQuietHours, quietFrom: from, quietUntil: until } = choices;
  const isQuietEdited =
    edits.hasQuietHours !== undefined ||
    edits.quietFrom !== undefined ||
    edits.quietUntil !== undefined;
  if (isQuietEdited) change.quietHours = hasQuietHours ? { hours: { from, until } } : {};
  if (edits.digestHour !== undefined) change.digestHour = Number(edits.digestHour);
  return change;
}

/** Whether browser push has anything to carry, in the workspace or in one of its projects. */
export function carriesPush({ events, projects }: NotificationSettings): boolean {
  return [events, ...projects.map((project) => project.events)]
    .flat()
    .some(({ inbox, push }) => inbox && push === "immediate");
}
