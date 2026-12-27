<script setup lang="ts">
import { workflowMessages } from "~/messages/workflows";

/**
 * The name and description of a workflow. `stored` holds what the API has now for a field that somebody
 * else changed too.
 */
const props = defineProps<{
  nameError?: string;
  descriptionError?: string;
  stored?: Partial<WorkflowDetails>;
}>();
const details = defineModel<WorkflowDetails>({ required: true });

const messages = useMessages(workflowMessages);
const descriptionId = useId();
const descriptionNoteId = useId();

const nameHint = computed(() => describeStored(props.stored?.name));
const descriptionNote = computed(
  () => props.descriptionError ?? describeStored(props.stored?.description),
);

function describeStored(value: string | undefined): string | undefined {
  return value === undefined ? undefined : messages.value.storedNow(value);
}

function change(edits: Partial<WorkflowDetails>): void {
  details.value = { ...details.value, ...edits };
}
</script>

<template>
  <div class="space-y-5">
    <TextField
      :model-value="details.name"
      :label="messages.fields.name"
      name="workflow-name"
      autocomplete="off"
      :hint="nameHint"
      :error="nameError"
      @update:model-value="change({ name: $event })"
    />
    <div class="space-y-2">
      <Label :for="descriptionId">{{ messages.fields.description }}</Label>
      <Textarea
        :id="descriptionId"
        :model-value="details.description"
        name="workflow-description"
        :aria-invalid="Boolean(descriptionError)"
        :aria-describedby="descriptionNote ? descriptionNoteId : undefined"
        @update:model-value="change({ description: String($event) })"
      />
      <p
        v-if="descriptionNote"
        :id="descriptionNoteId"
        class="text-sm wrap-anywhere"
        :class="descriptionError ? 'text-destructive' : 'text-muted-foreground'"
      >
        {{ descriptionNote }}
      </p>
    </div>
  </div>
</template>
