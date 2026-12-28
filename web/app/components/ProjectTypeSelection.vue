<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemSettingsMessages } from "~/messages/workItemSettings";

/** Chooses which `types` of the workspace a project offers. `selection` is from `useTypeSelection()`. */
const props = defineProps<{ types: readonly WorkItemType[]; selection: TypeSelection }>();

const messages = useMessages(workItemSettingsMessages);
const { describeApiError } = useApiErrorMessages();
const idPrefix = useId();
const { offer, isSelected, setSelected, isEdited, isSaved, isContested, isEmpty, save, discard } =
  props.selection;
const { isSubmitting, error, submit } = useFormSubmission(save);

const problem = computed(() => {
  const { changedMeanwhile, typeGone } = messages.value.project.types;
  if (isTypeGone(error.value)) return typeGone;
  if (isRefusal(error.value, "PROJECT_CHANGED")) return changedMeanwhile;
  if (error.value) return describeApiError(error.value);
  return isContested.value ? changedMeanwhile : undefined;
});

function handleDiscard(): void {
  discard();
  error.value = undefined;
}
</script>

<template>
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <p v-if="types.length === 0" class="text-sm text-muted-foreground">
      {{ messages.project.types.noTypes }}
    </p>
    <ChoiceGroup
      v-model="offer"
      :name="messages.project.types.offer"
      :options="messages.project.types.offers"
      :hint="messages.project.types.offerHint"
    />
    <fieldset
      v-if="offer === 'selected'"
      class="space-y-1"
      :aria-describedby="isEmpty ? `${idPrefix}-empty` : undefined"
    >
      <legend class="mb-2 text-sm font-medium">{{ messages.project.types.selection }}</legend>
      <div v-for="type in types" :key="type.id" class="flex items-start gap-3 py-1">
        <Checkbox
          :id="`${idPrefix}-${type.id}`"
          class="mt-0.5"
          :model-value="isSelected(type.id)"
          @update:model-value="setSelected(type.id, $event)"
        />
        <Label :for="`${idPrefix}-${type.id}`" class="touch-target font-normal">
          <CatalogLabel :entry="type" icon-kind="work_item_type" />
        </Label>
      </div>
      <p v-if="isEmpty" :id="`${idPrefix}-empty`" role="status" class="text-sm text-destructive">
        {{ messages.project.types.empty }}
      </p>
    </fieldset>
    <EditControls
      :texts="messages.project.types"
      :is-edited="isEdited"
      :was-saved="isSaved"
      :is-submitting="isSubmitting"
      :is-blocked="isEmpty"
      @discard="handleDiscard"
    />
  </form>
</template>
