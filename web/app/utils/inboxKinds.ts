import {
  AlarmClock,
  AtSign,
  Bell,
  CalendarClock,
  CircleDot,
  MessageSquare,
  MessageSquareDot,
  UserCheck,
  Zap,
} from "@lucide/vue";
import type { Component } from "vue";

import InboxConversion from "~/components/InboxConversion.vue";

import type { InboxNotification } from "./inbox";

interface InboxKind {
  icon: Component;
  /**
   * What only this kind offers, in front of the actions that all entries have. The component gets the latest
   * notification of the kind in the entry as `notification`.
   */
  actions?: Component;
}

/** How the inbox shows each kind of notification. What it says is in `useInboxTexts()`. */
export const INBOX_KINDS: Record<InboxNotification["kind"], InboxKind> = {
  assigned_item: { icon: UserCheck },
  mention: { icon: AtSign },
  reply: { icon: MessageSquare },
  assigned_comment: { icon: MessageSquareDot, actions: InboxConversion },
  status: { icon: CircleDot },
  due: { icon: CalendarClock },
  subscribed: { icon: Bell },
  reminder: { icon: AlarmClock },
  automation: { icon: Zap },
};

/** The API can be newer than this build. */
export const UNKNOWN_INBOX_KIND: InboxKind = { icon: Bell };
