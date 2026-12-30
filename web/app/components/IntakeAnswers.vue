<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";

/** What the author of an intake request answered, with the questions as they were then. */
const props = defineProps<{ workspaceId: string; answers: readonly IntakeAnswer[] }>();

const messages = useMessages(intakeMessages);
const describeValue = useFieldValueTexts(props.workspaceId);

const items = computed(() =>
  props.answers.map((answer) => {
    const field = toQuestionField(answer, answer.questionId);
    return {
      id: answer.questionId,
      label: answer.label,
      text: describeValue(field, readFieldValue(answer.value)),
    };
  }),
);
</script>

<template>
  <p v-if="items.length === 0" class="text-sm text-muted-foreground">
    {{ messages.request.noQuestions }}
  </p>
  <dl v-else class="max-w-3xl space-y-4 text-sm">
    <div v-for="{ id, label, text } in items" :key="id" class="space-y-1">
      <dt class="font-medium wrap-anywhere">{{ label }}</dt>
      <dd v-if="text" class="leading-normal wrap-anywhere whitespace-pre-line">{{ text }}</dd>
      <dd v-else class="text-muted-foreground">{{ messages.request.noAnswer }}</dd>
    </div>
  </dl>
</template>
