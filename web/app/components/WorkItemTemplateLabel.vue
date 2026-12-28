<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";
import { workItemSettingsMessages } from "~/messages/workItemSettings";

/** The name of a template and what it fills in. */
const props = defineProps<{ template: WorkItemTemplate; workspaceId: string }>();

const itemTexts = useMessages(workItemMessages);
const settingsTexts = useMessages(workItemSettingsMessages);
const { entries: customFields } = useCustomFields(props.workspaceId);

const filledIn = computed(() => {
  const values = readSavedValues(props.template.values);
  const standard = Object.values(keepFields(itemTexts.value.fields, (field) => field in values));
  const custom = (customFields.value ?? []).filter(({ key }) => toCustomFieldPath(key) in values);
  return [...standard, ...custom.map(({ name }) => name)].join(", ");
});
</script>

<template>
  <span class="block font-medium wrap-anywhere">{{ template.name }}</span>
  <span
    v-if="template.description"
    class="block text-sm font-normal wrap-anywhere whitespace-pre-line text-muted-foreground"
  >
    {{ template.description }}
  </span>
  <span class="block text-sm font-normal wrap-anywhere text-muted-foreground">
    {{
      filledIn ? settingsTexts.templates.fillsIn(filledIn) : settingsTexts.templates.fillsInNothing
    }}
  </span>
</template>
