<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";

/**
 * The questions of an intake form for somebody who answers them. `refused` is what the API refused last. Each
 * question is marked until its answer is another one.
 */
const props = defineProps<{ questions: readonly IntakeQuestion[]; refused?: RefusedAnswers }>();
const answers = defineModel<IntakeAnswers>({ required: true });

const messages = useMessages(intakeMessages);
const { describeInvalidValue } = useCustomFieldTexts();

const items = computed(() =>
  props.questions.map((question) => {
    const field = toQuestionField(question, question.id);
    const answer = answers.value[question.id] ?? null;
    return { id: question.id, field, answer, isRequired: question.isRequired };
  }),
);

function explain({ id, field, answer }: (typeof items.value)[number]): string | undefined {
  const { refused } = props;
  if (!refused?.questionIds.includes(id) || !isSame(refused.answers[id] ?? null, answer)) {
    return undefined;
  }
  return answer === null ? messages.value.submission.answerMissing : describeInvalidValue(field);
}
</script>

<template>
  <div class="space-y-5">
    <DescribedFieldInput
      v-for="item in items"
      :key="item.id"
      :model-value="item.answer"
      :field="item.field"
      :is-required="item.isRequired"
      :error="explain(item)"
      @update:model-value="answers = { ...answers, [item.id]: $event }"
    />
  </div>
</template>
