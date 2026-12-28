<script setup lang="ts">
import { workItemSettingsMessages } from "~/messages/workItemSettings";

/** What people can choose for a work item, without controls. */
const props = defineProps<{
  types: readonly WorkItemType[];
  priorities: readonly WorkItemPriority[];
  labels: readonly ProjectLabel[];
}>();

const messages = useMessages(workItemSettingsMessages);
const idPrefix = useId();

const groups = computed<
  {
    id: string;
    title: string;
    iconKind?: IconKind;
    entries: readonly (CatalogEntry & CatalogContent)[];
  }[]
>(() => [
  {
    id: "types",
    title: messages.value.types.title,
    iconKind: "work_item_type",
    entries: props.types,
  },
  {
    id: "priorities",
    title: messages.value.project.preview.priorities,
    iconKind: "work_item_priority",
    entries: props.priorities,
  },
  { id: "labels", title: messages.value.labels.title, entries: props.labels },
]);
</script>

<template>
  <div class="grid gap-6 rounded-md border p-4 sm:grid-cols-3">
    <section
      v-for="{ id, title, iconKind, entries } in groups"
      :key="id"
      :aria-labelledby="`${idPrefix}-${id}`"
      class="min-w-0 space-y-2"
    >
      <h3 :id="`${idPrefix}-${id}`" class="text-sm font-semibold">{{ title }}</h3>
      <ol
        v-if="entries.length > 0"
        :aria-labelledby="`${idPrefix}-${id}`"
        tabindex="0"
        class="max-h-80 space-y-2 overflow-y-auto text-sm"
      >
        <li v-for="entry in entries" :key="entry.id">
          <CatalogLabel :entry="entry" :icon-kind="iconKind" />
        </li>
      </ol>
      <p v-else class="text-sm text-muted-foreground">{{ messages.project.preview.none }}</p>
    </section>
  </div>
</template>
