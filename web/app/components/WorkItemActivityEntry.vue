<script setup lang="ts">
import { customFieldMessages } from "~/messages/customFields";
import { subItemMessages } from "~/messages/subItems";
import { workItemMessages } from "~/messages/workItems";

/** One entry in the history of a work item: who changed what, when, with the values before and after. */
const props = defineProps<{
  entry: WorkItemActivity;
  workspaceId: string;
  /** The definitions of the custom fields. One that is deleted since shows its key. */
  customFields: readonly CustomField[];
}>();

/** The key under which the history of a parent names a sub-item that it got or lost. */
const SUB_ITEMS_FIELD = "sub_items";

const messages = useMessages(workItemMessages);
const customTexts = useMessages(customFieldMessages);
const subItemTexts = useMessages(subItemMessages);
const { formatCalendarDate, formatDateTime } = useDates();
const describeFieldValue = useFieldValueTexts(props.workspaceId);

const actor = computed(() => {
  const { details, history } = messages.value;
  // The cleanup of the Trash ends the parent of what stays, in nobody's name.
  const unnamed =
    props.entry.kind === "parent_changed" ? history.userOrCleanup : details.deletedUser;
  return props.entry.actor.name ?? unnamed;
});
const action = computed(() => {
  const kinds: Partial<Record<string, string>> = messages.value.history.kinds;
  // The API can be newer than this build.
  return kinds[props.entry.kind] ?? messages.value.history.kinds.updated;
});
/** The link that this entry is about, if it is about one. */
const relationship = computed(() => {
  if (props.entry.kind !== "linked" && props.entry.kind !== "unlinked") return undefined;
  const [change] = props.entry.changes;
  const link = readActivityRelationship(change?.after ?? change?.before);
  return link && { name: link.name, item: describeParts("relationship", link.item) };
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
  const names = new Map<string, string>([
    ...Object.entries(messages.value.history.places),
    ["status", fields.status],
    ["parent", subItemTexts.value.parent.title],
    [SUB_ITEMS_FIELD, subItemTexts.value.title],
  ]);
  for (const field in WORK_ITEM_FIELD_KEYS) {
    if (isStandardWorkItemField(field)) names.set(WORK_ITEM_FIELD_KEYS[field], fields[field]);
  }
  for (const { key, name } of props.customFields) names.set(key, name);
  return names;
});

function readValue(field: string, raw: unknown): string {
  return describeParts(field, readActivityValue(raw));
}

function describeParts(field: string, parts: readonly ActivityValuePart[]): string {
  const texts = parts.flatMap((part) => {
    if (part.kind === "hidden") return [];
    return part.kind === "name" ? part.name : describePlainValue(field, part.value);
  });
  const hiddenCount = parts.filter(({ kind }) => kind === "hidden").length;
  const { hiddenPlace, hiddenItems } = messages.value.history;
  const isPlace = field === "list" || field === "project";
  if (hiddenCount > 0) texts.push(isPlace ? hiddenPlace : hiddenItems(hiddenCount));
  return texts.join(", ");
}

/** Writes a value that is no reference, in the formats of the user. */
function describePlainValue(key: string, value: string | boolean): string {
  const customField = findCustomField(key);
  if (customField) return describeFieldValue(customField, value) ?? "";
  if (typeof value === "boolean")
    return value ? customTexts.value.value.yes : customTexts.value.value.no;
  return key === "start_date" || key === "due_date" ? formatCalendarDate(value) : value;
}

function findCustomField(key: string): CustomField | undefined {
  return props.customFields.find((field) => field.key === key);
}

function isLongText(key: string): boolean {
  return key === "description" || findCustomField(key)?.type === "long_text";
}

function describeChange(field: string, before: string, after: string): string {
  const { set, replaced, cleared, subItemAdded, subItemRemoved } = messages.value.history;
  if (field === SUB_ITEMS_FIELD) return after ? subItemAdded(after) : subItemRemoved(before);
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
    <p v-if="relationship" class="wrap-anywhere">
      <span class="font-medium">{{ relationship.name }}</span> {{ relationship.item }}
    </p>
    <ul v-else-if="changes.length > 0" class="space-y-1">
      <li v-for="{ field, name, before, after } in changes" :key="field" class="wrap-anywhere">
        <span class="font-medium">{{ name }}</span>
        <details v-if="isLongText(field)">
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
        <template v-else> {{ describeChange(field, before, after) }}</template>
      </li>
    </ul>
  </div>
</template>
