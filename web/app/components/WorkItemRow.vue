<script setup lang="ts">
import { CalendarDays, Flag, Users } from "@lucide/vue";

import { statusCategoryMessages } from "~/messages/statusCategories";
import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * A work item in a list of them, with those of `properties` that the user may view, in this order. Its link
 * opens it over the page. As a card, it has the marks that people look for on a board.
 */
const props = defineProps<{
  item: WorkItem;
  isCard?: boolean;
  isSelected: boolean;
  properties: readonly string[];
}>();

/** The properties of a card that have a mark of their own. */
const CARD_MARKS: readonly string[] = ["status", "priority", "due_date", "assignees", "labels"];

const route = useRoute();
const messages = useMessages(workItemMessages);
const statusTexts = useMessages(statusCategoryMessages);
const viewTexts = useMessages(workItemViewMessages);
const { catalog, findPlaceName } = useWorkItemContext();
const { nameField } = useWorkItemFieldNames();
const { formatCalendarDate, formatDate, formatDateTime } = useDates();

const priority = computed(() => catalog.value.get(props.item.priorityId ?? ""));
const marks = computed(() =>
  props.isCard ? props.properties.filter((key) => CARD_MARKS.includes(key)) : [],
);

/** What stands in the line below the title: elements of their own, and the texts between them in one. */
const line = computed(() => {
  const { archivedAt } = props.item;
  const parts: { key: string; text?: string }[] = [];
  if (archivedAt)
    parts.push({ key: "", text: messages.value.list.archived(formatDate(archivedAt)) });
  for (const key of props.properties) {
    if (marks.value.includes(key)) continue;
    if (key === "status" || (key === "labels" && props.item.labelIds?.length)) {
      parts.push({ key });
      continue;
    }
    const text = isListedProperty(key) ? describe(key) : undefined;
    if (!text) continue;
    const last = parts.at(-1);
    if (last?.text) last.text += ` · ${text}`;
    else parts.push({ key, text });
  }
  return parts;
});

function withName(name: string | undefined, value: string | undefined): string | undefined {
  return value && name && viewTexts.value.properties.value(name, value);
}

/** The value of a property as a text, or `undefined` without one. */
function describe(key: ListedProperty): string | undefined {
  const { item } = props;
  const { list, details } = messages.value;
  switch (key) {
    case "type":
      return catalog.value.get(item.typeId ?? "")?.name;
    case "priority":
      return priority.value && list.priority(priority.value.name);
    case "assignees":
      return item.assignees?.length ? nameAssignees(item.assignees) : undefined;
    case "due_date":
      return item.dueDate && list.due(formatCalendarDate(item.dueDate));
    case "parent": {
      const parent = nameParent(item);
      return parent ? list.parent(parent) : item.parent && list.hiddenParent;
    }
    case "list":
      return findPlaceName(item.listId);
    case "project":
      return withName(nameField(key), findPlaceName(item.projectId));
    case "status.effect":
      return statusTexts.value.effects[item.status.effect];
    case "primary_assignee":
      return withName(nameField(key), item.assignees?.find(({ isPrimary }) => isPrimary)?.name);
    case "start_date":
      return withName(nameField(key), item.startDate && formatCalendarDate(item.startDate));
    case "review_link":
      return withName(nameField(key), item.reviewLink);
    case "created_by":
      return withName(details.createdBy, item.createdBy?.name);
    case "created_at":
      return withName(details.createdAt, formatDate(item.createdAt));
    case "updated_at":
      return withName(details.updatedAt, formatDateTime(item.updatedAt));
    case "status":
    case "labels":
      return undefined;
  }
}

function nameAssignees(people: readonly { name: string }[]): string {
  return messages.value.list.assignees(people.map(({ name }) => name).join(", "));
}
</script>

<template>
  <div
    class="-mx-2 space-y-1 rounded-md px-2 text-sm"
    :class="{ 'bg-secondary': isSelected && !isCard }"
  >
    <p class="flex flex-wrap items-baseline gap-x-3" :class="{ 'flex-col gap-1': isCard }">
      <span class="text-xs text-muted-foreground">{{ item.key }}</span>
      <NuxtLink
        :data-item-id="item.id"
        :to="toOpenWorkItem(route.query, item.key)"
        :replace="Boolean(route.query.item)"
        :aria-current="isSelected || undefined"
        class="block touch-target min-w-0 rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
        :class="{ 'line-clamp-2 leading-5': isCard }"
      >
        {{ item.title }}
      </NuxtLink>
    </p>
    <div
      v-if="line.length"
      class="flex flex-wrap items-center gap-x-3 gap-y-1 text-muted-foreground"
      :class="{ 'text-xs': isCard }"
    >
      <template v-for="{ key, text } in line" :key="key">
        <span v-if="text" class="min-w-0 wrap-anywhere">{{ text }}</span>
        <WorkItemStatus
          v-else-if="key === 'status'"
          :status="item.status"
          class="text-foreground"
        />
        <WorkItemLabels v-else :label-ids="item.labelIds ?? []" />
      </template>
    </div>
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
