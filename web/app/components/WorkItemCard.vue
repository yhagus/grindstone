<script setup lang="ts">
import { CalendarDays, Flag, Users } from "@lucide/vue";

import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * A work item as a card, with those of `properties` that the user may view, in this order, and marks for what
 * people look for on a board. Its link opens it over the page.
 */
const props = defineProps<{
  item: WorkItem;
  isSelected: boolean;
  properties: readonly string[];
}>();

/** The properties of a card that have a mark of their own. */
const CARD_MARKS: readonly string[] = ["status", "priority", "due_date", "assignees", "labels"];

const route = useRoute();
const messages = useMessages(workItemMessages);
const viewTexts = useMessages(workItemViewMessages);
const { catalog, nameProperty, describeProperty } = useWorkItemContext();
const { formatCalendarDate, formatDate } = useDates();

const priority = computed(() => catalog.value.get(props.item.priorityId ?? ""));
const marks = computed(() => props.properties.filter((key) => CARD_MARKS.includes(key)));

/** What stands in the line below the title. */
const line = computed(() => {
  const { archivedAt } = props.item;
  const archived = archivedAt && messages.value.list.archived(formatDate(archivedAt));
  const others = props.properties.filter((key) => !CARD_MARKS.includes(key)).map(describe);
  return [archived, ...others].filter(Boolean).join(" · ");
});

/** The value of a property with what it is, or `undefined` without one. */
function describe(key: string): string | undefined {
  const value = describeProperty(props.item, key);
  if (!value) return undefined;
  const { list } = messages.value;
  switch (key) {
    case "type":
    case "list":
    case "status.effect":
      return value;
    case "parent":
      return nameParent(props.item) ? list.parent(value) : value;
    default:
      return viewTexts.value.properties.value(nameProperty(key), value);
  }
}

function nameAssignees(people: readonly { name: string }[]): string {
  return messages.value.list.assignees(people.map(({ name }) => name).join(", "));
}
</script>

<template>
  <div class="-mx-2 space-y-1 rounded-md px-2 text-sm">
    <p class="flex flex-col flex-wrap items-baseline gap-1">
      <span class="text-xs text-muted-foreground">{{ item.key }}</span>
      <NuxtLink
        :data-item-id="item.id"
        :to="toOpenWorkItem(route.query, item.key)"
        :replace="Boolean(route.query.item)"
        :aria-current="isSelected || undefined"
        class="line-clamp-2 block touch-target min-w-0 rounded-sm leading-5 font-medium wrap-anywhere underline-offset-4 hover:underline"
      >
        {{ item.title }}
      </NuxtLink>
    </p>
    <p v-if="line" class="text-xs wrap-anywhere text-muted-foreground">{{ line }}</p>
    <div
      v-if="marks.length"
      class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground empty:hidden"
    >
      <template v-for="key in marks" :key="key">
        <WorkItemStatus v-if="key === 'status'" :status="item.status" />
        <span
          v-else-if="key === 'priority' && priority"
          class="inline-flex min-w-0 items-center gap-1 rounded-md border px-1.5 py-1 wrap-anywhere"
          ><Flag
            :style="{ color: priority.color }"
            class="size-4 shrink-0 fill-current"
            aria-hidden="true"
          /><span class="sr-only">{{ messages.list.priority("") }}</span>{{ priority.name }}</span
        >
        <span v-else-if="key === 'due_date' && item.dueDate" class="inline-flex items-center gap-1"
          ><CalendarDays class="size-4" aria-hidden="true" />{{
            messages.list.due(formatCalendarDate(item.dueDate))
          }}</span
        >
        <span
          v-else-if="key === 'assignees' && item.assignees?.length"
          class="flex min-w-0 items-center gap-1 wrap-anywhere"
          ><Users class="size-4 shrink-0" aria-hidden="true" />{{
            nameAssignees(item.assignees)
          }}</span
        >
        <WorkItemLabels
          v-else-if="key === 'labels' && item.labelIds?.length"
          :label-ids="item.labelIds"
        />
      </template>
    </div>
  </div>
</template>
