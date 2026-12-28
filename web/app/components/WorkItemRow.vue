<script setup lang="ts">
import { CalendarDays, Flag, Users } from "@lucide/vue";

import { workItemMessages } from "~/messages/workItems";

/** A work item in a list of them, with what the user may view of it. Its link opens it over the page. */
const props = defineProps<{
  item: WorkItem;
  board?: boolean;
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
    !props.board && priority.value && list.priority(priority.value.name),
    !props.board &&
      assignees.length > 0 &&
      list.assignees(assignees.map(({ name }) => name).join(", ")),
    !props.board && dueDate && list.due(formatCalendarDate(dueDate)),
    props.listName,
    parent ? list.parent(parent) : props.item.parent && list.hiddenParent,
  ].filter(Boolean);
});
</script>

<template>
  <div
    class="-mx-2 space-y-1 rounded-md px-2 text-sm"
    :class="{ 'bg-secondary': isSelected && !board }"
  >
    <p class="flex flex-wrap items-baseline gap-x-3" :class="{ 'flex-col gap-1': board }">
      <span class="text-xs text-muted-foreground">{{ item.key }}</span>
      <NuxtLink
        :data-item-id="item.id"
        :to="toOpenWorkItem(route.query, item.key)"
        :replace="Boolean(route.query.item)"
        :aria-current="isSelected || undefined"
        class="block touch-target min-w-0 rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
        :class="{ 'line-clamp-2 leading-5': board }"
      >
        {{ item.title }}
      </NuxtLink>
    </p>
    <p
      v-if="!board || details.length"
      class="flex flex-wrap gap-x-3 text-muted-foreground"
      :class="{ 'text-xs': board }"
    >
      <WorkItemStatus v-if="!board" :status="item.status" class="text-foreground" />
      <span class="min-w-0 wrap-anywhere">{{ details.join(" · ") }}</span>
    </p>
    <div v-if="board" class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
      <span
        v-if="priority"
        class="inline-flex min-w-0 items-center gap-1 rounded-md border px-1.5 py-1 wrap-anywhere"
        ><Flag
          :style="{ color: priority.color }"
          class="size-4 shrink-0 fill-current"
          aria-hidden="true"
        /><span class="sr-only">{{ messages.list.priority("") }}</span>{{ priority.name }}</span
      >
      <span v-if="item.dueDate" class="inline-flex items-center gap-1"
        ><CalendarDays class="size-4" aria-hidden="true" />{{
          messages.list.due(formatCalendarDate(item.dueDate))
        }}</span
      >
      <span v-if="item.assignees?.length" class="flex min-w-0 items-center gap-1 wrap-anywhere"
        ><Users class="size-4 shrink-0" aria-hidden="true" />{{
          messages.list.assignees(item.assignees.map((person) => person.name).join(", "))
        }}</span
      >
    </div>
  </div>
</template>
