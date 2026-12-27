<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** One entry in the history of a work item: who changed what, when, with the values before and after. */
const props = defineProps<{ entry: WorkItemActivity }>();

const messages = useMessages(workItemMessages);
const { formatCalendarDate, formatDateTime } = useDates();

const actor = computed(() => props.entry.actor.name ?? messages.value.details.deletedUser);
const action = computed(() => {
  const kinds: Partial<Record<string, string>> = messages.value.history.kinds;
  // The API can be newer than this build.
  return kinds[props.entry.kind] ?? messages.value.history.kinds.updated;
});
const changes = computed(() =>
  props.entry.changes.map(({ field, before, after }) => ({
    field,
    name: fieldNames.value.get(field) ?? field,
    before: readValue(field, before),
    after: readValue(field, after),
  })),
);

/** The names of the fields under the keys that the history uses. */
const fieldNames = computed(() => {
  const { fields } = messages.value;
  const names = new Map<string, string>([["status", fields.status]]);
  for (const field in WORK_ITEM_FIELD_KEYS) {
    if (isWorkItemField(field)) names.set(WORK_ITEM_FIELD_KEYS[field], fields[field]);
  }
  return names;
});

function readValue(field: string, raw: unknown): string {
  const texts = readActivityValue(raw);
  const isDate = field === "start_date" || field === "due_date";
  return texts.map((text) => (isDate ? formatCalendarDate(text) : text)).join(", ");
}

function describeChange(before: string, after: string): string {
  const { set, replaced, cleared } = messages.value.history;
  if (!before) return set(after);
  return after ? replaced(before, after) : cleared(before);
}
</script>

<template>
  <div class="space-y-2 text-sm">
    <p class="wrap-anywhere">
      <span class="font-medium">{{ actor }}</span> {{ action }}
      <time :datetime="entry.at" class="block text-muted-foreground">
        {{ formatDateTime(entry.at) }}
      </time>
    </p>
    <ul v-if="changes.length > 0" class="space-y-1">
      <li v-for="{ field, name, before, after } in changes" :key="field" class="wrap-anywhere">
        <span class="font-medium">{{ name }}</span>
        <details v-if="field === 'description'">
          <summary class="touch-target cursor-pointer rounded-sm">
            {{ messages.history.showText }}
          </summary>
          <dl class="space-y-2 border-l pl-3">
            <template v-if="before">
              <dt class="text-muted-foreground">{{ messages.history.before }}</dt>
              <dd class="whitespace-pre-line">{{ before }}</dd>
            </template>
            <dt class="text-muted-foreground">{{ messages.history.after }}</dt>
            <dd class="whitespace-pre-line">{{ after || messages.none }}</dd>
          </dl>
        </details>
        <template v-else> {{ describeChange(before, after) }}</template>
      </li>
    </ul>
  </div>
</template>
