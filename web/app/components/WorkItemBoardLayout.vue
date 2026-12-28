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

const groupKey = computed(() => props.groupBy || DEFAULT_GROUPS.board);
const control = useTemplateRef<WorkItemLayoutControl>("control");
const columns = useTemplateRef("columns");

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
  revealPlace: async (placeKey: string) => columns.value?.reveal(placeKey),
});
</script>

<template>
  <WorkItemBoardField
    :key="groupKey"
    v-slot="{ field, expectedValues }"
    :workspace-id="workspaceId"
    :place="place"
    :field-key="groupKey"
  >
    <WorkItemGroups
      v-bind="props"
      ref="control"
      :group-by="groupKey"
      :properties="[...shownProperties, groupKey]"
      :expected="expectedValues"
      @shown="emit('shown', $event)"
      @failed="emit('failed', $event)"
      @refused="emit('refused', $event)"
    >
      <template #default="{ groups, loadMore }">
        <WorkItemBoard
          v-if="groups.length > 0"
          ref="columns"
          :workspace-id="workspaceId"
          :place="place"
          :groups="groups"
          :field="field"
          :properties="shownProperties"
          :sorts="query.sorts ?? []"
          :is-archive="query.archived ?? false"
          :load-more="loadMore"
          @outdated="control?.checkAgain()"
        />
      </template>
      <template #failure><slot name="failure" /></template>
      <template #empty><slot name="empty" /></template>
    </WorkItemGroups>
  </WorkItemBoardField>
</template>
