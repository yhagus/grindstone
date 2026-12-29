<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/**
 * What each work item of a schedule starts with in the list, as far as the list takes it. Give it another
 * key for another list. `refusal` is why the API refused the form last.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  listId: string;
  values: Partial<NewWorkItem>;
  refusal: unknown;
}>();
const emit = defineEmits<{ change: [values: Partial<NewWorkItem>] }>();

const messages = useMessages(recurringWorkItemMessages);
const nameNewFields = useNewWorkItemFieldNames(props.workspace.id);
const frame = useTemplateRef("frame");
const { form, failure, reload } = useWorkItemForm(props.workspace.id, props.listId);

// What the list offers or requires can have changed since the form was loaded.
watch(
  () => props.refusal,
  (refusal) => {
    if (refusesValues(refusal)) void reload();
  },
);

const fit = computed(() => form.value && fitToList(form.value, props.values));
/** What was chosen for another list, or is no longer possible. Nothing goes without the word of the user. */
const unfitting = computed(() => {
  if (!fit.value) return "";
  const { fitting } = fit.value;
  return nameNewFields(listFields(findDifferences(fitting, props.values)));
});

/** Whether the list requires a custom field that has no input here. */
const lacksHiddenField = computed(() =>
  rejectedFields(props.refusal).some((path) => {
    const [, field, key] = path.split(".");
    if (field !== "customFields") return false;
    const offered = form.value?.fields.find((each) => each.field.key === key)?.field;
    const isEntered = key !== undefined && toCustomFieldPath(key) in props.values;
    return !isEntered && (!offered || offered.type === "work_items" || !canFillIn(offered.key));
  }),
);

function canFillIn(key: string): boolean {
  return form.value !== undefined && canSetInForm(form.value, toCustomFieldPath(key));
}

async function leaveOutUnfitting(): Promise<void> {
  if (!fit.value) return;
  emit("change", fit.value.fitting);
  await nextTick();
  // The button goes with the explanation. The values that are left follow it.
  if (document.activeElement === document.body) frame.value?.querySelector("fieldset")?.focus();
}
</script>

<template>
  <div v-if="form" ref="frame" class="space-y-5">
    <Alert v-if="unfitting">
      <CircleAlert aria-hidden="true" />
      <AlertDescription class="space-y-3">
        <p class="wrap-anywhere">{{ messages.values.unfitting(unfitting) }}</p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target text-foreground"
          @click="leaveOutUnfitting"
        >
          {{ messages.values.leaveOutUnfitting }}
        </Button>
      </AlertDescription>
    </Alert>
    <p v-if="lacksHiddenField" role="alert" class="text-sm text-destructive">
      {{ messages.refused.hiddenValues }}
    </p>
    <WorkItemValueFields
      :values="values"
      :texts="messages.values"
      :refusal="refusal"
      :workspace="workspace"
      :list="{ id: listId, form }"
      tabindex="-1"
      class="outline-none"
      @change="emit('change', $event)"
    />
  </div>
  <ListWithoutWorkflow v-else-if="isRefusal(failure, 'LIST_WITHOUT_WORKFLOW')" :list-id="listId" />
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-sm text-muted-foreground">{{ messages.values.loading }}</p>
</template>
