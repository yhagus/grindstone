<script setup lang="ts">
import type {
  WorkItemLayoutControl,
  WorkItemLayoutProps,
  WorkItemPlace,
} from "~/utils/workItemLayouts";

/** Shows the work items as cards in one column for each group, by status until somebody chooses a field. */
const props = defineProps<WorkItemLayoutProps>();
const emit = defineEmits<{
  shown: [places: readonly WorkItemPlace[]];
  failed: [error: unknown];
  refused: [fields: readonly string[]];
}>();
defineSlots<{ failure(): unknown; empty(): unknown }>();

const id = useId();
const { statuses } = useWorkItemContext();
const field = computed(() => props.groupBy || DEFAULT_BOARD_GROUP);
const control = useTemplateRef<WorkItemLayoutControl>("control");

const shownProperties = computed(
  () =>
    props.properties ??
    listStandardProperties("board", props.groupBy, props.place.listId !== undefined),
);

defineExpose({
  showFirstPage: async () => control.value?.showFirstPage(),
  checkAgain: async () => control.value?.checkAgain(),
  replaceItem: (item: WorkItem) => control.value?.replaceItem(item),
  forgetItem: (itemId: string) => control.value?.forgetItem(itemId),
  hasMoreAfter: (placeKey: string) => control.value?.hasMoreAfter(placeKey) ?? false,
  loadMoreAfter: async (placeKey: string) => control.value?.loadMoreAfter(placeKey),
});

function columnTone({ status, color }: WorkItemGroup) {
  if (!color || status?.effect === "not_started")
    return { "--status": "var(--muted-foreground)", "--tint": "10%" };
  // A pale or very dark custom fill cannot also serve as text on its tint.
  const luminance = colorLuminance(color);
  const lightCount = luminance <= 0.15 ? color : "var(--foreground)";
  const darkCount = luminance >= 0.28 ? color : "var(--foreground)";
  const yellow = color === STATUS_COLORS.yellow;
  return {
    "--status": color,
    "--tint": yellow ? "15%" : "5%",
    "--count": yellow
      ? "var(--warning-text)"
      : color === STATUS_COLORS.green
        ? "var(--success-text)"
        : `light-dark(${lightCount}, ${darkCount})`,
  };
}
</script>

<template>
  <WorkItemGroups
    v-bind="props"
    :key="field"
    ref="control"
    :group-by="field"
    :statuses="field === 'status' ? statuses : undefined"
    @shown="emit('shown', $event)"
    @failed="emit('failed', $event)"
    @refused="emit('refused', $event)"
  >
    <template #default="{ groups, loadMore }">
      <div v-if="groups.length > 0" class="flex items-start gap-2 overflow-x-auto pb-4">
        <section
          v-for="group in groups"
          :key="group.value"
          :aria-labelledby="`${id}-${group.value}`"
          :style="columnTone(group)"
          class="w-[264px] shrink-0 rounded-t-2xl rounded-b-lg bg-[color-mix(in_srgb,var(--status)_var(--tint),var(--background))] px-2"
        >
          <h3 class="flex min-h-10 items-center gap-2 py-2 text-xs font-medium">
            <WorkItemGroupName :id="`${id}-${group.value}`" :group="group" />
            <WorkItemGroupCount :count="group.count" />
          </h3>
          <WorkItemGroupItems
            v-slot="{ item, placeKey }"
            :group="group"
            :load-more="loadMore"
            class="space-y-2 pb-2"
            item-class="min-h-10 rounded-xl bg-card p-3 shadow-rest transition-shadow hover:shadow-raised has-aria-[current=true]:ring-1 has-aria-[current=true]:ring-primary"
          >
            <WorkItemEntry :item="item" :place-key="placeKey" :properties="shownProperties" />
          </WorkItemGroupItems>
        </section>
      </div>
    </template>
    <template #failure><slot name="failure" /></template>
    <template #empty><slot name="empty" /></template>
  </WorkItemGroups>
</template>
