<script setup lang="ts">
import { useDebounceFn } from "@vueuse/core";

import type { components } from "~/generated/api";
import { customFieldMessages } from "~/messages/customFields";
import { workItemMessages } from "~/messages/workItems";

/**
 * Edits a custom field of the open work item. One choice is saved at once, several after a moment without
 * a change, and what somebody types on Enter and when the focus leaves.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  listId: string;
  customField: WorkItemCustomField;
}>();
/** The API refused a value that the definition still allowed. */
const emit = defineEmits<{ outdated: [] }>();

const messages = useMessages(workItemMessages);
const fieldTexts = useMessages(customFieldMessages);
const toItemLink = useWorkItemLink(props.workspace.slug);
const describeFieldValue = useFieldValueTexts(props.workspace.id);

const field = computed(() => props.customField.field);
const path = toCustomFieldPath(field.value.key);
const edit = useWorkItemEdit(props.openItem, [path]);
const { stored, error } = edit;
const { explainCustomField } = useWorkItemFieldErrors(error, () => edit.content.value);
const commitSoon = useDebounceFn(edit.commit, SAVING_PAUSE);

const storedValue = computed(() => stored.value[path] ?? null);
const value = computed<CustomFieldValue>({
  get: () => edit.content.value[path] ?? null,
  set: (entered) => {
    edit.change({ [path]: entered });
    if (isSingleChoice(field.value.type)) void edit.commit();
    if (holdsSeveral(field.value.type)) void commitSoon();
  },
});
const explanation = computed(() => explainCustomField(field.value));

const isReference = computed(() => field.value.type === "work_items");
const { findReference, nameReference } = useWorkItemReferences(props.workspace.id, () =>
  isReference.value ? [...listValueIds(storedValue.value), ...listValueIds(value.value)] : [],
);
const references = computed(() =>
  isReference.value ? listValueIds(storedValue.value).flatMap((id) => findReference(id) ?? []) : [],
);
const storedLink = computed(() =>
  field.value.type === "url" && typeof storedValue.value === "string"
    ? storedValue.value
    : undefined,
);

function describe(values: WorkItemEdits): string {
  const described = values[path] ?? null;
  const text = isReference.value
    ? listValueIds(described).map(nameReference).join(", ")
    : describeFieldValue(field.value, described);
  return text || messages.value.none;
}

/** A date is not complete with each part that changes, so it waits until the focus leaves. */
function handleChange(): void {
  const { type } = field.value;
  if (type !== "date" && type !== "date_time") void edit.commit();
}

watch(explanation, (text) => {
  if (text) emit("outdated");
});
</script>

<template>
  <WorkItemProperty
    :edit="edit"
    :name="field.name"
    :can-edit="openItem.canEdit(path)"
    :describe="describe"
    :is-explained="explanation !== undefined"
  >
    <div v-if="!customField.isEnabled" class="space-y-2 text-sm">
      <p class="font-medium">{{ field.name }}</p>
      <p class="wrap-anywhere whitespace-pre-line">{{ describe(stored) }}</p>
      <p class="text-muted-foreground">{{ fieldTexts.value.notUsed }}</p>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="h-auto touch-target min-h-8 wrap-anywhere whitespace-normal"
        @click="
          value = null;
          edit.commit();
        "
      >
        {{ fieldTexts.value.remove(field.name) }}
      </Button>
    </div>
    <WorkItemDisclosure
      v-else-if="holdsSeveral(field.type)"
      :name="field.name"
      :value="describe(edit.content.value)"
      @close="edit.commit()"
    >
      <DescribedFieldInput
        v-model="value"
        :field="field"
        :is-required="customField.isRequired"
        :list-id="listId"
        :error="explanation"
      />
    </WorkItemDisclosure>
    <DescribedFieldInput
      v-else
      v-model="value"
      :field="field"
      :is-required="customField.isRequired"
      :list-id="listId"
      :error="explanation"
      @change="handleChange"
    />
  </WorkItemProperty>
  <ul v-if="references.length > 0" class="space-y-1 text-sm">
    <li v-for="reference in references" :key="reference.id">
      <NuxtLink
        :to="toItemLink(reference.key)"
        class="inline-flex touch-target items-center rounded-sm wrap-anywhere underline underline-offset-4"
      >
        {{ nameWorkItem(reference) }}
      </NuxtLink>
    </li>
  </ul>
  <a
    v-if="storedLink"
    :href="storedLink"
    target="_blank"
    rel="noopener noreferrer"
    class="inline-flex touch-target items-center rounded-sm text-sm font-medium wrap-anywhere underline underline-offset-4"
  >
    {{ fieldTexts.value.openLink(field.name) }}
  </a>
</template>
