<script setup lang="ts">
import { Flag } from "@lucide/vue";

import { workItemMessages } from "~/messages/workItems";

/**
 * One property of a work item in a row, below `<WorkItemList>`: its value, and for whoever may change it a
 * button that opens `<WorkItemCellEditor>`. A compact cell names the property too, because no column does.
 */
const props = withDefaults(
  defineProps<{
    item: WorkItem;
    property: string;
    isCompact?: boolean;
    /** Cuts off what does not fit, for rows of one height. */
    isSingleLine?: boolean;
    /** Whether Tab stops at the button. In a grid, it does at one cell only. */
    isTabStop?: boolean;
  }>(),
  { isTabStop: true },
);

const messages = useMessages(workItemMessages);
const { catalog, nameProperty, describeProperty, canEditProperty, leaveOutItem } =
  useWorkItemContext();
const frame = useTemplateRef("frame");
const isOpen = ref(false);

const name = computed(() => nameProperty(props.property));
const text = computed(() => describeProperty(props.item, props.property));
const canEdit = computed(() => canEditProperty(props.item, props.property));

/** The user pressed elsewhere when `isLeft`, and the focus is there. */
async function handleClosed(isLeft: boolean): Promise<void> {
  isOpen.value = false;
  if (isLeft) return;
  await nextTick();
  // The user may no longer change the value, and a compact cell without one is gone.
  const row = frame.value?.closest("[data-place]");
  const target = frame.value?.querySelector("button") ?? row?.querySelector("[data-item-id]");
  if (target instanceof HTMLElement) target.focus();
}

async function handleGone(): Promise<void> {
  isOpen.value = false;
  await leaveOutItem(props.item.id);
}
</script>

<template>
  <div ref="frame" class="min-w-0" :class="{ 'empty:hidden': isCompact }">
    <component
      :is="canEdit ? 'button' : 'div'"
      v-if="!isCompact || text || isOpen"
      :type="canEdit ? 'button' : undefined"
      :aria-haspopup="canEdit ? 'dialog' : undefined"
      :aria-expanded="canEdit ? isOpen : undefined"
      :tabindex="canEdit && !isTabStop ? -1 : undefined"
      class="flex min-h-7 min-w-0 items-center gap-1 rounded-md text-left"
      :class="{
        '-mx-1.5 touch-target max-w-[calc(100%+0.75rem)] px-1.5 hover:bg-secondary aria-expanded:bg-secondary':
          canEdit,
        'w-[calc(100%+0.75rem)]': canEdit && !isCompact,
      }"
      @click="isOpen = canEdit"
    >
      <span
        v-if="isCompact || canEdit"
        :class="isCompact ? 'shrink-0 text-muted-foreground' : 'sr-only'"
      >
        {{ name }}:
      </span>
      <template v-if="!text">
        <span class="sr-only">{{ messages.none }}</span>
        <span aria-hidden="true" class="text-muted-foreground">–</span>
      </template>
      <WorkItemStatus
        v-else-if="property === 'status'"
        :status="item.status"
        :class="{ 'overflow-hidden whitespace-nowrap': isSingleLine }"
      />
      <WorkItemLabels
        v-else-if="property === 'labels'"
        :label-ids="item.labelIds ?? []"
        :class="{ 'flex-nowrap overflow-hidden whitespace-nowrap': isSingleLine }"
        :title="isSingleLine ? text : undefined"
      />
      <template v-else>
        <Flag
          v-if="property === 'priority'"
          :style="{ color: catalog.get(item.priorityId ?? '')?.color }"
          class="size-3.5 shrink-0 fill-current"
          aria-hidden="true"
        />
        <span class="min-w-0" :class="isCompact ? 'wrap-break-word' : 'truncate'" :title="text">{{
          text
        }}</span>
      </template>
    </component>
    <WorkItemCellEditor
      v-if="isOpen"
      :item="item"
      :property="property"
      :name="name"
      :anchor="frame"
      @closed="handleClosed"
      @gone="handleGone"
    />
  </div>
</template>
