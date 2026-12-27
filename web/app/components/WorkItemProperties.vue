<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";

/** The properties of the open work item. One that the user may not view does not appear. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const messages = useMessages(workItemMessages);
const { formatDateTime } = useDates();
const { tree } = useWorkspaceTree();
const titleId = useId();
const { offered, priorities, nameChoice, reload } = useWorkItemChoices(
  props.workspace.id,
  props.item,
);

/** The list and what holds it, as far as the user can open that. */
const place = computed(() => {
  const list = tree.value?.find(props.item.listId);
  if (!tree.value || !list) return [];
  return [...tree.value.ancestorsOf(list.id), list].flatMap((entry) =>
    entry.isPathOnly
      ? []
      : [{ id: entry.id, name: entry.name, path: findEntryPath(props.workspace.slug, entry) }],
  );
});
const record = computed(() => {
  const { createdBy, createdAt, updatedAt } = props.item;
  const { details } = messages.value;
  return [
    { name: details.createdBy, value: createdBy?.name ?? details.deletedUser },
    { name: details.createdAt, value: formatDateTime(createdAt) },
    { name: details.updatedAt, value: formatDateTime(updatedAt) },
  ];
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-5">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.details.properties }}</h2>
    <WorkItemStatusProperty
      :key="item.listId"
      :workspace-id="workspace.id"
      :open-item="openItem"
      :item="item"
    />
    <WorkItemChoiceProperty
      v-if="item.typeId !== undefined"
      field="typeId"
      :open-item="openItem"
      :offered="offered?.types ?? []"
      :name-choice="nameChoice"
      @outdated="reload"
    />
    <WorkItemChoiceProperty
      v-if="item.priorityId !== undefined"
      field="priorityId"
      :open-item="openItem"
      :offered="priorities"
      :name-choice="nameChoice"
      @outdated="reload"
    />
    <WorkItemPeopleProperty
      v-if="item.assignees"
      :key="item.listId"
      :workspace-id="workspace.id"
      :open-item="openItem"
      :item="item"
    />
    <WorkItemDatesProperty
      v-if="item.startDate !== undefined || item.dueDate !== undefined"
      :open-item="openItem"
    />
    <WorkItemLabelsProperty
      v-if="item.labelIds"
      :open-item="openItem"
      :labels="offered?.labels"
      :name-choice="nameChoice"
      @outdated="reload"
    />
    <WorkItemTextProperty
      v-if="item.reviewLink !== undefined"
      field="reviewLink"
      :open-item="openItem"
    />
    <WorkItemCustomFields
      v-if="item.customFields"
      :key="item.listId"
      :workspace="workspace"
      :open-item="openItem"
      :item="item"
    />
    <dl class="space-y-3 text-sm">
      <div v-if="place.length > 0" class="space-y-1">
        <dt class="font-medium">{{ messages.details.place }}</dt>
        <dd>
          <ul class="flex flex-wrap gap-x-3">
            <li v-for="{ id, name, path } in place" :key="id">
              <NuxtLink
                :to="path"
                class="inline-flex touch-target items-center rounded-sm wrap-anywhere underline underline-offset-4"
              >
                {{ name }}
              </NuxtLink>
            </li>
          </ul>
        </dd>
      </div>
      <div v-for="{ name, value } in record" :key="name" class="space-y-1">
        <dt class="font-medium">{{ name }}</dt>
        <dd class="wrap-anywhere">{{ value }}</dd>
      </div>
    </dl>
  </section>
</template>
