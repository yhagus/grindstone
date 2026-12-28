<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/**
 * A work item in a list whose page is about something else, with what the user may view of it. Its link opens it
 * over the page. `<WorkItemListRow>` is the one with columns.
 */
const props = defineProps<{
  item: WorkItem;
  isSelected: boolean;
  /** Names and colors by ID, for the type and the priority. */
  catalog: ReadonlyMap<string, { name: string; color: string }>;
  /** The list that holds it, where that is not clear from the page. */
  listName?: string;
}>();

const route = useRoute();
const messages = useMessages(workItemMessages);
const { formatCalendarDate, formatDate } = useDates();

const priority = computed(() => props.catalog.get(props.item.priorityId ?? ""));
const details = computed(() => {
  const { typeId = "", assignees = [], dueDate, archivedAt } = props.item;
  const { list } = messages.value;
  const parent = nameParent(props.item);
  return [
    archivedAt && list.archived(formatDate(archivedAt)),
    props.catalog.get(typeId)?.name,
    priority.value && list.priority(priority.value.name),
    assignees.length > 0 && list.assignees(assignees.map(({ name }) => name).join(", ")),
    dueDate && list.due(formatCalendarDate(dueDate)),
    props.listName,
    parent ? list.parent(parent) : props.item.parent && list.hiddenParent,
  ].filter(Boolean);
});
</script>

<template>
  <div class="-mx-2 space-y-1 rounded-md px-2 text-sm" :class="{ 'bg-secondary': isSelected }">
    <p class="flex flex-wrap items-baseline gap-x-3">
      <span class="text-xs text-muted-foreground">{{ item.key }}</span>
      <NuxtLink
        :data-item-id="item.id"
        :to="toOpenWorkItem(route.query, item.key)"
        :replace="Boolean(route.query.item)"
        :aria-current="isSelected || undefined"
        class="block touch-target min-w-0 rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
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
