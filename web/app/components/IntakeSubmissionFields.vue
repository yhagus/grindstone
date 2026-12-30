<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";

/**
 * The title and the questions of an intake form, for members and for people without an account. The slot is for more
 * fields that are locked with them.
 */
defineProps<{
  formName: string;
  questions: readonly IntakeQuestion[];
  refused: RefusedAnswers | undefined;
  isTitleRefused: boolean;
  isLocked: boolean;
}>();
const title = defineModel<string>("title", { required: true });
const answers = defineModel<IntakeAnswers>("answers", { required: true });
defineSlots<{ default?(): unknown }>();

const messages = useMessages(intakeMessages);
const titleField = useTemplateRef("titleField");

defineExpose({
  focusTitle(): void {
    titleField.value?.querySelector("input")?.focus();
  },
});
</script>

<template>
  <fieldset :disabled="isLocked" class="space-y-5 disabled:opacity-60">
    <legend class="sr-only">{{ formName }}</legend>
    <div ref="titleField">
      <TextField
        v-model="title"
        :label="messages.submission.title"
        name="request-title"
        autocomplete="off"
        :hint="messages.submission.titleHint"
        :error="isTitleRefused ? messages.submission.titleInvalid : undefined"
      />
    </div>
    <IntakeQuestionInputs v-model="answers" :questions="questions" :refused="refused" />
    <slot />
  </fieldset>
</template>
