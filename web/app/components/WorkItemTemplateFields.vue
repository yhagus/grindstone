<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemSettingsMessages } from "~/messages/workItemSettings";

/**
 * A template: its name, its description and the values that it fills in, with the inputs of the form for a
 * new work item. An input without a choice leaves its field out of the template. `stored` holds what the
 * API has now for each edited part that somebody else changed too, and `refusal` is why it refused the
 * form last.
 */
const props = defineProps<{
  content: WorkItemTemplateContent;
  errors: Partial<Record<string, string>>;
  refusal: unknown;
  stored?: Partial<WorkItemTemplateContent>;
  workspace: components["schemas"]["v1WorkspaceView"];
  project?: { id: string; settings: ProjectWorkItemSettings };
}>();
const emit = defineEmits<{ change: [edits: Partial<WorkItemTemplateContent>] }>();

const settingsTexts = useMessages(workItemSettingsMessages);
const messages = computed(() => settingsTexts.value.templates);
</script>

<template>
  <div class="space-y-5">
    <CatalogFields
      :content="{ name: content.name, description: content.description }"
      :texts="messages.workspace.texts"
      :errors="errors"
      :stored="stored"
      @change="emit('change', $event)"
    />
    <WorkItemValueFields
      :values="content.values"
      :texts="messages"
      :refusal="refusal"
      :workspace="workspace"
      :project="project"
      @change="emit('change', { values: $event })"
    />
  </div>
</template>
