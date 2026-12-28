<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { estimationMessages } from "~/messages/estimation";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  canManage: boolean;
}>();

const messages = useMessages(estimationMessages);
const common = useMessages(commonMessages);
useHead({ title: () => messages.value.title });
const hasUnsavedEdits = collectUnsavedEdits();
const { describeScale } = useEstimationTexts();

const catalog = useEstimationScales(props.workspace.id);
onScopeDispose(onTabReturn(() => void catalog.reload()));

function explainRefusal(error: unknown): string | undefined {
  if (isRefusal(error, "ESTIMATION_VALUE_IN_USE")) return messages.value.values.inUse;
  // The form says beside the values what is wrong.
  const isAboutValues = rejectedFields(error).some((field) => field.startsWith("values"));
  return isAboutValues ? messages.value.values.refused : undefined;
}
</script>

<template>
  <div>
    <CatalogSection
      :catalog="catalog"
      :title="messages.title"
      :detail="messages.detail"
      :texts="messages.texts"
      :can-manage="canManage"
      :explain="explainRefusal"
    >
      <template #label="{ entry }">
        <span class="font-medium wrap-anywhere">{{ entry.name }}</span>
        <span class="block text-sm font-normal wrap-anywhere text-muted-foreground">
          {{ describeScale(entry) }}
        </span>
      </template>
      <template #fields="{ content, errors, refusal, stored, isExisting, change }">
        <EstimationScaleFields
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
