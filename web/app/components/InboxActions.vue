<script setup lang="ts">
import {
  AlarmClock,
  AlarmClockOff,
  Archive,
  ArchiveRestore,
  CalendarClock,
  Mail,
  MailOpen,
} from "@lucide/vue";
import type { Component } from "vue";

import { inboxMessages } from "~/messages/inbox";

/**
 * What the user can do with `entries` of a view. With `subject`, which names a single entry, the buttons
 * are icons. The snooze has a menu with its usual ends.
 */
const props = defineProps<{ entries: readonly InboxEntry[]; view: InboxView; subject?: string }>();
const emit = defineEmits<{
  /** `until` is the end of a snooze. */
  act: [action: InboxAction, until?: string];
  /** The user wants to enter the end of the snooze. */
  askEnd: [];
}>();

const ICONS: Record<InboxAction, Component> = {
  read: MailOpen,
  unread: Mail,
  snooze: AlarmClock,
  unsnooze: AlarmClockOff,
  archive: Archive,
  unarchive: ArchiveRestore,
};

const messages = useMessages(inboxMessages);
const { formatDateTime } = useDates();
const { preferences } = usePreferences();
const frame = useTemplateRef("frame");

const actions = computed(() => {
  const offered = listInboxActions(props.view, props.entries);
  // One button is enough for one entry.
  const isUnreadNeeded = !props.subject || !offered.includes("read");
  return offered.filter((action) => action !== "unread" || isUnreadNeeded);
});

/** The button keeps the focus while it changes between the two. */
function toButtonKey(action: InboxAction): string {
  return props.subject && action === "unread" ? "read" : action;
}

function nameButton(action: InboxAction): string {
  const { actions: names, actionFor } = messages.value;
  return props.subject ? actionFor(names[action], props.subject) : names[action];
}

const isMenuOpen = ref(false);
/** Taken when the menu opens, because the ends depend on the time. */
const snoozeEnds = shallowRef<TreeAction[]>([]);

function findSnoozeButton(): HTMLElement | undefined {
  return frame.value?.querySelector<HTMLElement>("[data-action='snooze']") ?? undefined;
}

function toggleMenu(): void {
  const { snooze } = messages.value;
  const timeZone = preferences.value.timeZone || readDeviceTimeZone();
  snoozeEnds.value = [
    ...listSnoozeEnds(new Date(), timeZone).map(({ preset, until }) => ({
      id: preset,
      label: snooze[preset](formatDateTime(until)),
      icon: AlarmClock,
      group: "place" as const,
      run: () => emit("act", "snooze", until),
    })),
    {
      id: "other",
      label: snooze.other,
      icon: CalendarClock,
      group: "edit",
      run: () => emit("askEnd"),
    },
  ];
  isMenuOpen.value = !isMenuOpen.value;
}

function handleClick(action: InboxAction): void {
  if (action === "snooze") toggleMenu();
  else emit("act", action);
}
</script>

<template>
  <div ref="frame" class="flex flex-wrap" :class="subject ? 'gap-1' : 'gap-2'">
    <Button
      v-for="action in actions"
      :key="toButtonKey(action)"
      type="button"
      :variant="subject ? 'ghost' : 'outline'"
      :size="subject ? 'icon-sm' : 'sm'"
      class="touch-target"
      :data-action="action"
      :aria-label="nameButton(action)"
      :title="subject ? messages.actions[action] : undefined"
      :aria-haspopup="action === 'snooze' ? 'menu' : undefined"
      :aria-expanded="action === 'snooze' ? isMenuOpen : undefined"
      @click="handleClick(action)"
    >
      <component :is="ICONS[action]" aria-hidden="true" />
      <template v-if="!subject">{{ messages.actions[action] }}</template>
    </Button>
    <TreeMenu
      v-model:open="isMenuOpen"
      :label="nameButton('snooze')"
      :actions="snoozeEnds"
      :anchor="isMenuOpen ? findSnoozeButton() : undefined"
      @closed="findSnoozeButton()?.focus()"
    />
  </div>
</template>
