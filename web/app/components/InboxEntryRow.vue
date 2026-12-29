<script setup lang="ts">
import { ChevronDown } from "@lucide/vue";
import type { Component } from "vue";

import { inboxMessages } from "~/messages/inbox";

/**
 * An entry of the inbox: the latest of the notifications that belong together, and the others behind a
 * button. Its links lead to what they are about. What a kind shows and offers on its own is in `INBOX_KINDS`.
 */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  entry: InboxEntry;
  latest: InboxNotification;
  view: InboxView;
  /** Whether to offer the automation runs about a work item. */
  canOpenRuns: (itemId: string) => boolean;
  /** Reads the inbox again. */
  reload: () => Promise<unknown>;
}>();
const emit = defineEmits<{
  act: [action: InboxAction, until?: string];
  askEnd: [];
  /** The user went to one of the other notifications. */
  readOne: [notification: InboxNotification];
  /** Whether the entry holds something that the user typed and did not send. */
  input: [hasInput: boolean];
}>();
const isChosen = defineModel<boolean>("chosen", { required: true });

const messages = useMessages(inboxMessages);
const { nameSource } = useInboxTexts();
const detailId = useId();
const othersId = useId();
const isExpanded = ref(false);
/** Such as the reason for a rejection. It goes when the entry leaves the view. */
const hasInput = collectUnsavedEdits();
reportUnsavedEdits(hasInput);
watch(hasInput, (isThere) => emit("input", isThere), { immediate: true });
/** The page asks before the link takes the user away, and reading must not take the input before that. */
const isKeptUnread = computed(() => props.view === "unread" && hasInput.value);

const name = computed(() => nameSource(props.latest));
const kind = computed(() => INBOX_KINDS[props.latest.kind] ?? UNKNOWN_INBOX_KIND);
/** Something newer in the entry does not take away what an earlier notification offers. */
const actionsOffer = computed(() => findOffer("actions"));
const panelOffer = computed(() => findOffer("panel"));
const source = computed(() => toNotificationSource(props.workspaceSlug, props.latest));
const others = computed(() =>
  props.entry.notifications.slice(1).map((notification) => ({
    notification,
    source: toNotificationSource(props.workspaceSlug, notification),
  })),
);
const earlierCount = computed(() => props.entry.count - props.entry.notifications.length);

function findOffer(
  part: "actions" | "panel",
): { component: Component; notification: InboxNotification } | undefined {
  for (const notification of props.entry.notifications) {
    const component = INBOX_KINDS[notification.kind]?.[part];
    if (component) return { component, notification };
  }
  return undefined;
}

function canOpenRun({ item }: InboxNotification): boolean {
  return item !== undefined && props.canOpenRuns(item.id);
}

/** Opening the latest one shows all of the entry. */
function handleOpen(): void {
  if (props.entry.unreadCount > 0 && !isKeptUnread.value) emit("act", "read");
}

function handleOpenOther(notification: InboxNotification): void {
  if (!notification.isRead && !isKeptUnread.value) emit("readOne", notification);
}
</script>

<template>
  <li
    :data-place="entry.groupKey"
    class="flex scroll-mt-28 scroll-mb-24 flex-wrap items-start gap-x-2 gap-y-1 border-b py-2 pr-1 text-sm hover:bg-accent"
    :class="{ 'bg-secondary': isChosen }"
  >
    <Label class="touch-target min-h-5 shrink-0 justify-center">
      <Checkbox v-model="isChosen" />
      <span class="sr-only">{{ messages.choose(name) }}</span>
    </Label>
    <component
      :is="kind.icon"
      aria-hidden="true"
      class="mt-0.5 size-4 shrink-0 text-muted-foreground max-md:hidden"
    />
    <div class="min-w-0 flex-1 basis-48 space-y-1">
      <div class="flex items-center gap-2" :class="{ 'font-semibold': entry.unreadCount > 0 }">
        <template v-if="entry.unreadCount > 0">
          <span class="size-2 shrink-0 rounded-full bg-primary" aria-hidden="true" />
          <span class="sr-only">{{ messages.isUnread }}</span>
        </template>
        <NuxtLink
          v-if="source"
          :to="source"
          :aria-describedby="detailId"
          class="flex touch-target min-w-0 items-center rounded-sm wrap-anywhere underline-offset-4 hover:underline"
          @click="handleOpen"
          @auxclick.middle="handleOpen"
        >
          {{ name }}
        </NuxtLink>
        <span v-else class="min-w-0 wrap-anywhere">{{ name }}</span>
      </div>
      <p :id="detailId"><InboxNotificationText :notification="latest" /></p>
      <AutomationSourceNote
        v-if="latest.automation"
        :workspace-slug="workspaceSlug"
        :source="latest.automation"
        :can-open="canOpenRun(latest)"
      />
      <component
        :is="panelOffer.component"
        v-if="panelOffer"
        :workspace-id="workspaceId"
        :notification="panelOffer.notification"
        :reload="reload"
      />
      <template v-if="entry.count > 1">
        <button
          type="button"
          class="flex touch-target items-center gap-1 rounded-sm text-xs font-medium text-muted-foreground hover:text-foreground"
          :aria-expanded="isExpanded"
          :aria-controls="othersId"
          @click="isExpanded = !isExpanded"
        >
          <ChevronDown
            aria-hidden="true"
            class="size-4 shrink-0"
            :class="{ '-rotate-90': !isExpanded }"
          />
          {{ messages.showOthers(entry.count - 1) }}
        </button>
        <ul v-show="isExpanded" :id="othersId" class="space-y-2 border-l pl-3">
          <li v-for="{ notification, source: to } in others" :key="notification.id">
            <NuxtLink
              v-if="to"
              :to="to"
              class="block touch-target rounded-sm underline-offset-4 hover:underline"
              @click="handleOpenOther(notification)"
              @auxclick.middle="handleOpenOther(notification)"
            >
              <span v-if="!notification.isRead" class="block text-xs font-semibold">
                {{ messages.isUnread }}
              </span>
              <InboxNotificationText :notification="notification" />
            </NuxtLink>
            <InboxNotificationText v-else :notification="notification" />
            <AutomationSourceNote
              v-if="notification.automation"
              :workspace-slug="workspaceSlug"
              :source="notification.automation"
              :can-open="canOpenRun(notification)"
            />
          </li>
          <li v-if="earlierCount > 0" class="text-xs text-muted-foreground">
            {{ messages.earlier(earlierCount) }}
          </li>
        </ul>
      </template>
    </div>
    <div class="ml-auto flex shrink-0 flex-wrap items-center justify-end gap-1">
      <component
        :is="actionsOffer.component"
        v-if="actionsOffer"
        :notification="actionsOffer.notification"
      />
      <InboxActions
        :entries="[entry]"
        :view="view"
        :subject="name"
        @act="(action, until) => emit('act', action, until)"
        @ask-end="emit('askEnd')"
      />
    </div>
  </li>
</template>
