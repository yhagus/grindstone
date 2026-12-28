<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemMessages } from "~/messages/workItems";

/**
 * A part of the open work item that saves itself: its controls in the slot, or the saved value for whoever
 * may not edit it. The edit is saved once the focus leaves. Until it is, this says why and lets the user
 * decide.
 */
const props = defineProps<{
  edit: WorkItemEdit;
  name: string;
  canEdit: boolean;
  /** Writes values for reading. It can receive only some of the fields. */
  describe: (values: WorkItemEdits) => string;
  /** Whether the controls themselves explain the refusal. */
  isExplained: boolean;
}>();
defineSlots<{
  default(): unknown;
  /** Replaces the name and the saved value for whoever may not edit. */
  reading?(): unknown;
  /** Shows values that `describe` cannot write as text. */
  value?(values: { values: WorkItemEdits }): unknown;
}>();

const messages = useMessages(workItemMessages);
const { describeApiError } = useApiErrorMessages();
const revealSection = useSectionReveal();
const frame = useTemplateRef("frame");
const { content, stored, isEdited, contested, isContested, isSaving, error, commit } = props.edit;

const isConflict = computed(() => isContested.value || isRefusal(error.value, "WORK_ITEM_CHANGED"));
/** Why the edit is not saved. Absent while nothing went wrong. */
const problem = computed(() => {
  if (!isEdited.value) return undefined;
  const { permissionLost, changedMeanwhile, invalid } = messages.value.details.edit;
  if (!props.canEdit) return permissionLost(props.name);
  if (isConflict.value) return changedMeanwhile(props.name);
  if (!error.value) return undefined;
  return props.isExplained ? invalid : describeApiError(error.value);
});
/** Why the API refused to save an edit over the change of somebody else, which `problem` does not say. */
const refusal = computed(() => {
  const isOther = error.value && !isRefusal(error.value, "WORK_ITEM_CHANGED") && !props.isExplained;
  return isConflict.value && props.canEdit && isOther ? describeApiError(error.value) : undefined;
});
/** Whether to send the same again. Without a change, the API would refuse invalid input once more. */
const canSaveAnyway = computed(() => props.canEdit && (isConflict.value || !props.isExplained));

function handleFocusOut({ relatedTarget }: FocusEvent): void {
  if (relatedTarget instanceof Node && frame.value?.contains(relatedTarget)) return;
  void commit();
}

// Nobody should miss that an edit is not saved.
watch(problem, (text) => {
  if (text) void revealSection();
});

// A folded section and a disclosure hide the controls until they are open.
props.edit.registerControls(async (field) => {
  await revealSection();
  const disclosure = frame.value?.querySelector("details");
  if (disclosure) disclosure.open = true;
  const control =
    frame.value?.querySelector<HTMLElement>(`[name="${field}"]`) ??
    frame.value?.querySelector<HTMLElement>("summary, input, select, textarea, button");
  control?.focus();
});

/** Runs what a button of the notice does. The notice, and the focus in it, can be gone afterwards. */
async function decide(run: () => unknown): Promise<void> {
  if (isSaving.value) return;
  await run();
  await nextTick();
  if (!problem.value) frame.value?.focus();
}
</script>

<template>
  <div
    ref="frame"
    role="group"
    :aria-label="name"
    tabindex="-1"
    class="space-y-3 outline-none"
    @focusout="handleFocusOut"
  >
    <slot v-if="canEdit" />
    <slot v-else name="reading">
      <div class="space-y-1 text-sm">
        <p class="font-medium">{{ name }}</p>
        <p class="wrap-anywhere whitespace-pre-line">{{ describe(stored) }}</p>
      </div>
    </slot>
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>
        <p>{{ problem }}</p>
        <p v-if="refusal">{{ refusal }}</p>
        <template v-if="isContested && canEdit">
          <template v-if="$slots.value">
            <p>{{ messages.details.edit.storedNow("") }}</p>
            <slot name="value" :values="contested" />
          </template>
          <p v-else class="wrap-anywhere whitespace-pre-line">
            {{ messages.details.edit.storedNow(describe(contested)) }}
          </p>
        </template>
        <template v-if="!canEdit">
          <p>{{ messages.details.edit.yourInput }}</p>
          <slot name="value" :values="content">
            <p class="wrap-anywhere whitespace-pre-line text-foreground">{{ describe(content) }}</p>
          </slot>
        </template>
        <div class="mt-2 flex flex-wrap gap-2">
          <Button
            v-if="canSaveAnyway"
            type="button"
            variant="outline"
            size="sm"
            class="touch-target text-foreground aria-disabled:opacity-50"
            :aria-disabled="isSaving"
            @click="decide(edit.saveAnyway)"
          >
            {{ messages.details.edit.save }}
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target text-foreground aria-disabled:opacity-50"
            :aria-disabled="isSaving"
            @click="decide(edit.discard)"
          >
            {{ messages.details.edit.discard }}
          </Button>
        </div>
      </AlertDescription>
    </Alert>
  </div>
</template>
