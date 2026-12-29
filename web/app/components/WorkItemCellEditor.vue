<script setup lang="ts">
import { useMutationObserver } from "@vueuse/core";
import { PopoverContent, PopoverPortal, PopoverRoot } from "reka-ui";

import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages as detailMessages } from "~/messages/workItemView";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * Edits one property of a work item beside its cell, with the editor that the details have for it. Closing
 * saves what is still open. When that is refused, it stays and explains why, so that nobody loses their input.
 */
const props = defineProps<{
  item: WorkItem;
  property: string;
  /** What to call the property. */
  name: string;
  anchor: HTMLElement | null;
  /** A refused move to go on with. This closes once the user made it or gave it up. */
  attempt?: StatusAttempt;
}>();
const emit = defineEmits<{
  /** `isLeft` tells that the user pressed elsewhere. Otherwise, the focus needs a place. */
  closed: [isLeft: boolean];
  /** The work item is no longer there for the user, who has read that. */
  gone: [];
}>();

const messages = useMessages(workItemViewMessages);
const itemTexts = useMessages(workItemMessages);
const detailTexts = useMessages(detailMessages);
const { workspace, replaceItem } = useWorkItemContext();

const openItem = useOpenWorkItem(
  workspace.value.id,
  () => props.item.key,
  () => props.item,
);
const { isUnavailable, progress, finishSaving } = openItem;
/** The last known state stays under what the user typed, also after they lost access. */
const current = computed(() => openItem.item.value ?? props.item);
const hasUnsavedEdits = collectUnsavedEdits();
/** Whether the user tried to close this and something was left. */
const isHeldOpen = ref(false);
let isPressedElsewhere = false;
/** The cell takes this component away once it is closed. */
const isOpen = ref(true);

watch(openItem.item, (item) => {
  if (item) replaceItem(item);
});
watch(hasUnsavedEdits, (isAnyLeft) => {
  if (isAnyLeft) return;
  isHeldOpen.value = false;
  if (props.attempt) emit("closed", false);
});

async function close(): Promise<void> {
  if (!isUnavailable.value) {
    await finishSaving();
    await nextTick();
  }
  if (isUnavailable.value) emit("gone");
  // The work item is where it was, and nobody entered anything.
  else if (hasUnsavedEdits.value && !props.attempt) isHeldOpen.value = true;
  else emit("closed", isPressedElsewhere);
}

function handlePressOutside(): void {
  isPressedElsewhere = true;
}

const route = useRoute();
// A link in the editor can lead to a work item over the same page, such as to a missing approval. The focus
// belongs there then, and not to the cell.
watch([() => route.query.item, () => route.query.approvalFor], ([itemKey]) => {
  if (itemKey && !hasUnsavedEdits.value) emit("closed", true);
});

function discard(): void {
  emit("closed", false);
}

const body = useTemplateRef("body");
/** Both dates are in one editor. Every other one starts with its only control. */
const CONTROL =
  props.property === "due_date" ? "[name=dueDate]" : "summary, select, input, textarea, button";
let hasFocusedControl = false;

/** The focus starts in the control, which some editors have only once they loaded what it offers. */
function focusControl(): void {
  if (hasFocusedControl) return;
  const disclosure = body.value?.querySelector("details");
  if (disclosure) disclosure.open = true;
  const control = body.value?.querySelector<HTMLElement>(CONTROL);
  (control ?? body.value)?.focus();
  hasFocusedControl = control !== null && control !== undefined;
}
useMutationObserver(body, focusControl, { childList: true, subtree: true });
</script>

<template>
  <PopoverRoot :open="isOpen" @update:open="close">
    <PopoverPortal>
      <PopoverContent
        :reference="anchor ?? undefined"
        :aria-label="`${name}, ${item.key}`"
        :aria-labelledby="undefined"
        data-place-editor
        align="start"
        :side-offset="4"
        :collision-padding="8"
        class="workspace menu-surface z-50 flex max-h-[max(20rem,var(--reka-popover-content-available-height))] w-80 max-w-[calc(100vw-1rem)] flex-col gap-3 overflow-y-auto rounded-2xl bg-popover p-3 text-sm text-popover-foreground shadow-menu outline-none"
        @open-auto-focus.prevent="focusControl"
        @close-auto-focus.prevent
        @pointer-down-outside="handlePressOutside"
      >
        <p v-if="isUnavailable" role="alert">{{ messages.rows.gone }}</p>
        <div v-else ref="body" tabindex="-1" class="space-y-3 outline-none">
          <WorkItemPropertyEditor
            :workspace="workspace"
            :open-item="openItem"
            :item="current"
            :property="property"
            :attempt="attempt"
          />
        </div>
        <p v-if="isHeldOpen" role="alert" class="text-destructive">{{ messages.rows.unsaved }}</p>
        <div class="flex flex-wrap items-center justify-end gap-2">
          <p role="status" class="mr-auto text-xs text-muted-foreground">
            {{ itemTexts.details.progress[progress] }}
          </p>
          <Button
            v-if="isHeldOpen"
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            @click="discard"
          >
            {{ itemTexts.details.edit.discard }}
          </Button>
          <Button type="button" variant="outline" size="sm" class="touch-target" @click="close">
            {{ messages.rows.close }}
          </Button>
        </div>
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
  <LeaveConfirmation
    :is-edited="hasUnsavedEdits"
    :detail="detailTexts.unsaved(item.key)"
    :finish-saving="finishSaving"
  />
</template>
