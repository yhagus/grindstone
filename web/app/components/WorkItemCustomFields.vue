<script setup lang="ts">
import type { components } from "~/generated/api";
import { customFieldMessages } from "~/messages/customFields";

/** The custom fields of the open work item. One that the user may not view does not appear. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const messages = useMessages(customFieldMessages);
const { fields, failure, reload } = useWorkItemCustomFields(props.workspace.id, () => props.item);
</script>

<template>
  <template v-if="fields">
    <WorkItemCustomFieldProperty
      v-for="customField in fields"
      :key="customField.field.id"
      :workspace="workspace"
      :open-item="openItem"
      :list-id="item.listId"
      :custom-field="customField"
      @outdated="reload"
    />
  </template>
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-sm text-muted-foreground">{{ messages.value.loading }}</p>
</template>
