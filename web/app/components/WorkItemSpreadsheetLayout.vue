<script setup lang="ts">
import type {
  WorkItemLayoutControl,
  WorkItemLayoutProps,
  WorkItemPlace,
} from "~/utils/workItemLayouts";

/** Shows the work items as rows with a column for each property, for whoever edits many of them. */
const props = defineProps<WorkItemLayoutProps>();
const emit = defineEmits<{
  shown: [places: readonly WorkItemPlace[]];
  failed: [error: unknown];
  refused: [fields: readonly string[]];
}>();
defineSlots<{ failure(): unknown; empty(): unknown }>();

const control = useTemplateRef<WorkItemLayoutControl>("control");
const grid = useTemplateRef("grid");
const heldPlace = ref<string>();

const closedGroups = shallowRef<ReadonlySet<string>>(new Set());
watch(
  () => props.groupBy,
  () => {
    closedGroups.value = new Set();
  },
);
function toggle(groupValue: string): void {
  const { value: closed } = closedGroups;
  const others = [...closed].filter((value) => value !== groupValue);
  closedGroups.value = new Set(closed.has(groupValue) ? others : [...closed, groupValue]);
}

const shownProperties = computed(
  () =>
    props.properties ??
    listStandardProperties("spreadsheet", props.groupBy, props.place.listId !== undefined),
);

defineExpose({
  showFirstPage: async () => control.value?.showFirstPage(),
  checkAgain: async () => control.value?.checkAgain(),
  replaceItem: (item: WorkItem) => control.value?.replaceItem(item),
  forgetItem: (itemId: string) => control.value?.forgetItem(itemId),
  hasMoreAfter: (placeKey: string) => control.value?.hasMoreAfter(placeKey) ?? false,
  loadMoreAfter: async (placeKey: string) => control.value?.loadMoreAfter(placeKey),
  holdPlace(placeKey: string | undefined) {
    heldPlace.value = placeKey;
    control.value?.holdPlace?.(placeKey);
  },
  revealPlace: async (placeKey: string) => grid.value?.reveal(placeKey),
  focusPlace: async (placeKey: string) => grid.value?.focusPlace(placeKey),
});
</script>

<template>
  <WorkItemGroups
    v-bind="props"
    :key="groupBy"
    ref="control"
    :closed-groups="closedGroups"
    @shown="emit('shown', $event)"
    @failed="emit('failed', $event)"
    @refused="emit('refused', $event)"
  >
    <template #default="{ groups, loadMore }">
      <WorkItemGrid
        ref="grid"
        :groups="groups"
        :is-grouped="groupBy !== ''"
        :properties="shownProperties"
        :closed-groups="closedGroups"
        :held-place="heldPlace"
        :load-more="loadMore"
        @toggle="toggle"
      />
    </template>
    <template #failure><slot name="failure" /></template>
    <template #empty><slot name="empty" /></template>
  </WorkItemGroups>
</template>
