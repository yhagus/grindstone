<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { workItemSettingsMessages } from "~/messages/workItemSettings";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  canManage: boolean;
}>();

const messages = useMessages(workItemSettingsMessages);
const common = useMessages(commonMessages);
useHead({ title: () => messages.value.relationships.title });
const hasUnsavedEdits = collectUnsavedEdits();

const catalog = useRelationshipKinds(props.workspace.id);
onScopeDispose(onTabReturn(() => void catalog.reload()));

function explainRefusal(error: unknown): string | undefined {
  return rejectedFields(error).includes("inverseName")
    ? messages.value.relationships.namesInvalid
    : undefined;
}
</script>

<template>
  <div>
    <CatalogSection
      :catalog="catalog"
      :title="messages.relationships.title"
      :detail="messages.relationships.detail"
      :texts="messages.relationships.texts"
      :can-manage="canManage"
      :explain="explainRefusal"
    >
      <template #label="{ entry }">
        <span class="font-medium wrap-anywhere">{{ entry.name }}</span>
        <span class="block text-sm font-normal wrap-anywhere text-muted-foreground">
          {{
            entry.isDirectional
              ? messages.relationships.otherReads(entry.inverseName)
              : messages.relationships.bothRead
          }}
        </span>
      </template>
      <template #fields="{ content, errors, refusal, stored, isExisting, change }">
        <RelationshipKindFields
          :content="content"
          :errors="errors"
          :refusal="refusal"
          :stored="stored"
          :is-existing="isExisting"
          @change="change"
        />
      </template>
    </CatalogSection>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
