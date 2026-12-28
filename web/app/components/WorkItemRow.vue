<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** A work item in a list of them, with what the user may view of it. Its link opens it over the page. */
const props = defineProps<{
  item: WorkItem;
  isSelected: boolean;
  /** Names by ID, for the type and the priority. */
  names: ReadonlyMap<string, string>;
  /** The list that holds it, where that is not clear from the page. */
  listName?: string;
}>();

const route = useRoute();
const messages = useMessages(workItemMessages);
const { formatCalendarDate, formatDate } = useDates();

const details = computed(() => {
  const { typeId = "", priorityId = "", assignees = [], dueDate, archivedAt } = props.item;
  const { list } = messages.value;
  const priority = props.names.get(priorityId);
  const parent = nameParent(props.item);
  return [
    archivedAt && list.archived(formatDate(archivedAt)),
    props.names.get(typeId),
    priority && list.priority(priority),
    assignees.length > 0 && list.assignees(assignees.map(({ name }) => name).join(", ")),
    dueDate && list.due(formatCalendarDate(dueDate)),
    props.listName,
    parent ? list.parent(parent) : props.item.parent && list.hiddenParent,
  ].filter(Boolean);
});
</script>

<template>
  <div class="-mx-2 space-y-1 rounded-md px-2 text-sm" :class="{ 'bg-accent': isSelected }">
    <p class="flex flex-wrap items-baseline gap-x-3">
      <span class="text-muted-foreground">{{ item.key }}</span>
      <NuxtLink
        :data-item-id="item.id"
        :to="toOpenWorkItem(route.query, item.key)"
        :replace="Boolean(route.query.item)"
        :aria-current="isSelected || undefined"
        class="inline-flex touch-target min-w-0 items-center rounded-sm text-base font-medium wrap-anywhere underline underline-offset-4"
      >
        {{ item.title }}
      </NuxtLink>
    </p>
    <p class="flex flex-wrap gap-x-3 text-muted-foreground">
      <WorkItemStatus :status="item.status" class="text-foreground" />
      <span class="min-w-0 wrap-anywhere">{{ details.join(" · ") }}</span>
    </p>
  </div>
</template>
