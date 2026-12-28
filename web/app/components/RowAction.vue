<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { accessManagementMessages } from "~/messages/accessManagement";

/**
 * A button that changes one row of a list. With `question`, it asks for confirmation in the page
 * first. Whatever `run` throws is explained beside it, by `explain` when that knows it. `subject` tells its button from the same
 * button in other rows.
 */
const props = defineProps<{
  label: string;
  subject: string;
  question?: string;
  /** Whether nothing can be done now, because another request about the same row is on its way. */
  isLocked?: boolean;
  run: () => Promise<void>;
  explain?: (error: unknown) => string | undefined;
}>();

const messages = useMessages(accessManagementMessages);
const { describeApiError } = useApiErrorMessages();
const questionId = useId();
const trigger = useTemplateRef("trigger");
const confirmation = useTemplateRef("confirmation");

const isAsking = ref(false);
const isRunning = ref(false);
const error = shallowRef<unknown>();

// Another row's change can load the list again while this one asks. The question may then be moot.
watch(
  () => props.question,
  (question) => {
    if (!question && !isRunning.value) isAsking.value = false;
  },
);

async function handleTrigger(): Promise<void> {
  if (props.isLocked) return;
  if (!props.question) return runAction();
  error.value = undefined;
  isAsking.value = true;
  await nextTick();
  confirmation.value?.focus();
}

async function runAction(): Promise<void> {
  if (isRunning.value || props.isLocked) return;
  isRunning.value = true;
  error.value = undefined;
  try {
    await props.run();
  } catch (failure) {
    error.value = failure;
  } finally {
    isRunning.value = false;
  }
  await closeConfirmation();
}

/** A dialog around the row stays open. */
function handleEscape(event: KeyboardEvent): void {
  event.preventDefault();
  void closeConfirmation();
}

async function closeConfirmation(): Promise<void> {
  if (!isAsking.value || isRunning.value) return;
  const hadFocus = confirmation.value?.contains(document.activeElement);
  isAsking.value = false;
  await nextTick();
  if (hadFocus) trigger.value?.focus();
}
</script>

<template>
  <div class="space-y-2">
    <div
      v-if="isAsking"
      ref="confirmation"
      role="group"
      tabindex="-1"
      :aria-labelledby="questionId"
      class="space-y-3 rounded-md border p-3 outline-none"
      @keydown.esc="handleEscape"
    >
      <p :id="questionId" class="text-sm wrap-anywhere">{{ question }}</p>
      <div class="flex flex-wrap gap-2">
        <Button
          variant="destructive"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isRunning || isLocked"
          @click="runAction"
        >
          {{ label }}
        </Button>
        <Button
          variant="outline"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isRunning"
          @click="closeConfirmation"
        >
          {{ messages.cancel }}
        </Button>
      </div>
    </div>
    <button
      v-else
      ref="trigger"
      type="button"
      :aria-label="`${label}: ${subject}`"
      :aria-disabled="isRunning || isLocked"
      :class="
        buttonVariants({
          variant: 'outline',
          size: 'sm',
          class: 'touch-target aria-disabled:opacity-50',
        })
      "
      @click="handleTrigger"
    >
      {{ label }}
    </button>
    <p v-if="error" role="alert" class="text-sm text-destructive">
      {{ explain?.(error) ?? describeApiError(error) }}
    </p>
  </div>
</template>
