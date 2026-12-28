<script setup lang="ts">
import type { WorkItemLayoutControl, WorkItemLayoutProps } from "~/utils/workItemLayouts";

/** Shows the work items as rows, in pages or one group below the other. The address keeps the page. */
const props = defineProps<WorkItemLayoutProps>();
const emit = defineEmits<{ shown: [items: readonly WorkItem[]]; failed: [error: unknown] }>();
defineSlots<{ failure(): unknown; empty(): unknown }>();

const ITEM_CLASS = "py-2 hover:bg-accent";

const route = useRoute();
const router = useRouter();
const id = useId();
const queryWorkItems = useWorkItemQuery(props.workspaceId);
const control = useTemplateRef<WorkItemLayoutControl>("control");

const page = computed<number>({
  get: () => {
    const asked = Number(route.query.page);
    return Number.isInteger(asked) && asked > 1 ? asked : 1;
  },
  set: (chosen) => {
    void router.replace({
      query: { ...route.query, page: chosen > 1 ? String(chosen) : undefined },
    });
  },
});
const load = computed(() => {
  const { query } = props;
  return createCursorPages((part) => queryWorkItems({ ...query, ...part }));
});

const shownProperties = computed(
  () =>
    props.properties ??
    listStandardProperties("list", props.groupBy, props.place.listId !== undefined),
);

defineExpose({
  showFirstPage: async () => control.value?.showFirstPage(),
  checkAgain: async () => control.value?.checkAgain(),
});
</script>

<template>
  <WorkItemGroups
    v-if="groupBy"
    v-bind="props"
    :key="groupBy"
    ref="control"
    @shown="emit('shown', $event)"
    @failed="emit('failed', $event)"
  >
    <template #default="{ groups }">
      <section v-for="group in groups" :key="group.value" :aria-labelledby="`${id}-${group.value}`">
        <h3 class="flex min-h-9 items-center gap-2 py-1 text-xs font-medium">
          <WorkItemGroupName :id="`${id}-${group.value}`" :group="group" />
          <WorkItemGroupCount :count="group.count" />
        </h3>
        <WorkItemGroupItems
          v-slot="{ item }"
          :group="group"
          class="divide-y border-y"
          :item-class="ITEM_CLASS"
        >
          <WorkItemEntry :item="item" :properties="shownProperties" />
        </WorkItemGroupItems>
      </section>
    </template>
    <template #failure><slot name="failure" /></template>
    <template #empty><slot name="empty" /></template>
  </WorkItemGroups>
  <PagedList
    v-else
    ref="control"
    v-model:page="page"
    :name="name"
    :load="load"
    empty=""
    refresh-on-return
    @shown="emit('shown', $event)"
    @failed="emit('failed', $event)"
  >
    <template v-if="isRefused" #failure><slot name="failure" /></template>
    <template #summary="{ total }"><WorkItemTotal :total="total" /></template>
    <template #empty><slot name="empty" /></template>
    <template #rows="{ items }">
      <ul class="divide-y border-y">
        <li v-for="item in items" :key="item.id" :class="ITEM_CLASS">
          <WorkItemEntry :item="item" :properties="shownProperties" />
        </li>
      </ul>
    </template>
  </PagedList>
</template>
