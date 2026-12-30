import {
  AlarmClock,
  AtSign,
  BadgeCheck,
  Bell,
  CalendarClock,
  CircleDot,
  CircleMinus,
  ClipboardCheck,
  Gavel,
  MessageSquare,
  MessageSquareDot,
  MessagesSquare,
  UserCheck,
  Zap,
} from "@lucide/vue";
import type { Component } from "vue";

import InboxApproval from "~/components/InboxApproval.vue";
import InboxConversion from "~/components/InboxConversion.vue";

import type { InboxNotification } from "./inbox";

interface InboxKind {
  icon: Component;
  /**
   * What only this kind offers, in front of the actions that all entries have. The component gets the latest
   * notification of the kind in the entry as `notification`.
   */
  actions?: Component;
  /**
   * What only this kind shows, below the text of the entry. The component gets the same `notification`, the
   * `workspaceId`, and `reload`, which reads the inbox again.
   */
  panel?: Component;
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
  approval_requested: { icon: ClipboardCheck, panel: InboxApproval },
  approval_decided: { icon: BadgeCheck, panel: InboxApproval },
  approval_invalidated: { icon: CircleMinus, panel: InboxApproval },
  intake_message: { icon: MessagesSquare },
  intake_decided: { icon: Gavel },
};

/** The API can be newer than this build. */
export const UNKNOWN_INBOX_KIND: InboxKind = { icon: Bell };
