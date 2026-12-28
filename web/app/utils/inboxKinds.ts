import {
  AtSign,
  Bell,
  CalendarClock,
  CircleDot,
  MessageSquare,
  MessageSquareDot,
  UserCheck,
} from "@lucide/vue";
import type { Component } from "vue";

import type { InboxNotification } from "./inbox";

interface InboxKind {
  icon: Component;
  /**
   * What only an entry of this kind offers, in front of the actions that all have. The component gets the
   * latest notification as `notification`, and `workspaceId` and `workspaceSlug`.
   */
  actions?: Component;
}

/** How the inbox shows each kind of notification. What it says is in `useInboxTexts()`. */
export const INBOX_KINDS: Record<InboxNotification["kind"], InboxKind> = {
  assigned_item: { icon: UserCheck },
  mention: { icon: AtSign },
  reply: { icon: MessageSquare },
  assigned_comment: { icon: MessageSquareDot },
  status: { icon: CircleDot },
  due: { icon: CalendarClock },
  subscribed: { icon: Bell },
  reminder: { icon: CalendarClock },
};

/** The API can be newer than this build. */
export const UNKNOWN_INBOX_KIND: InboxKind = { icon: Bell };
