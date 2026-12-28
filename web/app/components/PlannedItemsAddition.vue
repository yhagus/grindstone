<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { plannedItemMessages } from "~/messages/plannedItems";

/** Chooses several work items of a project and adds them to a plan at once, for `<PlannedItems>`. */
const props = defineProps<{
  workspaceId: string;
  projectId: string;
  planName: string;
  canAdd: boolean;
  isOffered: (item: WorkItem) => boolean;
  add: (itemIds: readonly string[]) => Promise<void>;
  explain: (error: unknown) => string;
}>();
defineSlots<{ refusal?(props: { error: unknown }): unknown }>();

const messages = useMessages(plannedItemMessages);
const formId = useId();
const isOpen = ref(false);
const chosenIds = shallowRef<readonly string[]>([]);
/** Whether the user sent the form without a choice. */
const isMissing = ref(false);
/** Another number starts the search afresh. */
const searchNumber = ref(0);

const hasInput = computed(() => chosenIds.value.length > 0);
reportUnsavedEdits(hasInput);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const sentIds = chosenIds.value;
  await props.add(sentIds);
  // The user may have gone on while the request was on its way.
  if (chosenIds.value === sentIds) clear();
});
watch(chosenIds, () => {
  error.value = undefined;
  isMissing.value = false;
});

const isInputLost = computed(() => !props.canAdd && hasInput.value && !isSubmitting.value);
const { nameReference } = useWorkItemReferences(props.workspaceId, () =>
  isInputLost.value ? chosenIds.value : [],
);

function clear(): void {
  chosenIds.value = [];
  searchNumber.value += 1;
}

async function handleSubmit(event: Event): Promise<void> {
  if (hasInput.value) return submit(event);
  const form = event.currentTarget;
  isMissing.value = true;
  await nextTick();
  if (form instanceof HTMLFormElement) focusFirstInvalidField(form);
}
</script>

<template>
  <LostInput
    v-if="isInputLost"
    :detail="messages.add.permissionLost"
    :input="chosenIds.map(nameReference).join('\n')"
    :discard-label="messages.add.discard"
    @discard="clear"
  />
  <div v-else-if="canAdd" class="space-y-4">
    <Button
      type="button"
      variant="outline"
      class="touch-target"
      :aria-expanded="isOpen"
      :aria-controls="formId"
      @click="isOpen = !isOpen"
    >
      {{ isOpen ? messages.add.close : messages.add.open }}
    </Button>
    <form
      v-show="isOpen"
      :id="formId"
      class="max-w-xl space-y-4 rounded-md border p-3"
      novalidate
      @submit.prevent="handleSubmit"
    >
      <p class="text-sm text-muted-foreground">{{ messages.add.hint }}</p>
      <WorkItemPicker
        :key="searchNumber"
        v-model="chosenIds"
        :workspace-id="workspaceId"
        :project-id="projectId"
        :label="messages.add.choose(planName)"
        :most="MOST_ADDED_ITEMS"
        :is-offered="isOffered"
        :error="isMissing ? messages.add.missing : undefined"
      />
      <Alert v-if="error" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>
          <p>{{ explain(error) }}</p>
          <slot name="refusal" :error="error" />
        </AlertDescription>
      </Alert>
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.add.submitting : messages.add.submit }}
      </Button>
    </form>
  </div>
</template>
