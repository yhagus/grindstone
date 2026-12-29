<script setup lang="ts">
import { Pause, Timer } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { timeTrackingMessages } from "~/messages/timeTracking";

/**
 * The open timers of the user, on every page of the workspace, with the way back to their work items. Absent
 * without any. On a narrow screen its list is as wide as the page.
 */
const props = defineProps<{ workspaceId: string; workspaceSlug: string }>();

const messages = useMessages(timeTrackingMessages);
const toItemLink = useWorkItemLink(props.workspaceSlug);
followOpenTimers(props.workspaceId);
const { timers } = useOpenTimers(props.workspaceId);

const contentId = useId();
const menu = useTemplateRef("menu");
const toggle = useTemplateRef("toggle");
const frame = useTemplateRef("frame");
const { isExpanded, close, handleEscape, handleFocusOut } = useDropdown(menu, toggle);

const outcome = useTimeOutcome(frame);
const { notice, problem } = outcome;

const first = computed(() => timers.value?.[0]);
const isRunning = computed(() => first.value?.entry.state === "running");
// After the last timer is stopped, the open list still says what came of that.
const isShown = computed(() => first.value !== undefined || isExpanded.value);
const label = computed(() => {
  if (first.value && isRunning.value) return messages.value.menu.running(first.value.item.key);
  return messages.value.menu.paused(timers.value?.length ?? 0);
});

watch(isExpanded, async (isStillExpanded) => {
  if (isStillExpanded) return outcome.announce(undefined);
  await nextTick();
  // The button went with the last timer.
  if (!isShown.value && document.activeElement === document.body) {
    document.getElementById("main-content")?.focus({ preventScroll: true });
  }
});
</script>

<template>
  <div
    v-if="isShown"
    ref="menu"
    class="sm:relative"
    @keydown.esc="handleEscape"
    @focusout="handleFocusOut"
  >
    <button
      ref="toggle"
      type="button"
      :aria-expanded="isExpanded"
      :aria-controls="contentId"
      :aria-label="label"
      :title="label"
      :class="[
        buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' }),
        { 'border-theme-border bg-theme-subtle text-theme-text': isRunning },
      ]"
      @click="isExpanded = !isExpanded"
    >
      <component :is="isRunning ? Timer : Pause" aria-hidden="true" />
      <TimerClock v-if="first" :entry="first.entry" />
    </button>

    <div
      :id="contentId"
      class="menu-surface absolute inset-x-5 z-10 mt-2 max-h-[70dvh] overflow-y-auto rounded-2xl bg-popover p-4 text-sm text-popover-foreground shadow-menu sm:inset-x-auto sm:right-0 sm:w-80"
      :class="{ hidden: !isExpanded }"
    >
      <div
        v-if="isExpanded"
        ref="frame"
        role="group"
        :aria-label="messages.menu.title"
        tabindex="-1"
        class="space-y-3 outline-none"
      >
        <p class="font-semibold">{{ messages.menu.title }}</p>
        <p v-if="!timers?.length" class="text-muted-foreground">{{ messages.menu.none }}</p>
        <ul v-else class="divide-y border-y">
          <li v-for="timer in timers" :key="timer.entry.id" class="space-y-2 py-3">
            <NuxtLink
              :to="toItemLink(timer.item.key)"
              class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline underline-offset-4"
              @click="close"
            >
              {{ timer.item.key }}: {{ timer.item.title }}
            </NuxtLink>
            <p v-if="timer.entry.description" class="wrap-anywhere text-muted-foreground">
              {{ timer.entry.description }}
            </p>
            <p>
              {{ messages.state[timer.entry.state] }}&nbsp;·
              <TimerClock :entry="timer.entry" class="font-medium" />
            </p>
            <TimerActions :workspace-id="workspaceId" :timer="timer" :outcome="outcome" />
          </li>
        </ul>
        <p role="status" :class="{ 'sr-only': !notice }">{{ notice }}</p>
        <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
      </div>
    </div>
  </div>
</template>
