<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemSettingsMessages } from "~/messages/workItemSettings";

/** The templates of a project, or of the whole workspace without one, for those who manage them. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  /** With what it offers its work items. */
  project?: { id: string; settings: ProjectWorkItemSettings };
}>();

const settingsTexts = useMessages(workItemSettingsMessages);
const messages = computed(() => settingsTexts.value.templates);
const place = computed(() => (props.project ? messages.value.project : messages.value.workspace));

const catalog = useWorkItemTemplates(props.workspace.id, props.project?.id);
onScopeDispose(onTabReturn(() => void catalog.reload()));

function explainRefusal(error: unknown): string | undefined {
  return rejectedFields(error).some((field) => field.startsWith("values"))
    ? messages.value.valuesRefused
    : undefined;
}
</script>

<template>
  <CatalogSection
    :catalog="catalog"
    :title="messages.title"
    :detail="place.detail"
    :texts="place.texts"
    can-manage
    :explain="explainRefusal"
  >
    <template #label="{ entry }">
      <WorkItemTemplateLabel :template="entry" :workspace-id="workspace.id" />
    </template>
    <template #fields="{ content, errors, refusal, stored, change }">
      <WorkItemTemplateFields
        :content="content"
        :errors="errors"
        :refusal="refusal"
        :stored="stored"
        :workspace="workspace"
        :project="project"
        @change="change"
      />
    </template>
  </CatalogSection>
</template>
