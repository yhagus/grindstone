<script setup lang="ts">
import { ChevronDown, Plus } from "@lucide/vue";

import { intakeMessages } from "~/messages/intake";

/**
 * The questions of an intake form in the order in which they are asked. One is of the form alone or for a
 * custom field of the list `listId`. Each that the API refused opens and is marked until it is edited.
 */
const props = defineProps<{
  workspaceId: string;
  /** Empty while no list is chosen. */
  listId: string;
  refused?: RefusedForm;
  unaskedIds: readonly string[];
}>();
const questions = defineModel<readonly QuestionDraft[]>({ required: true });

const messages = useMessages(intakeMessages);
const frame = useTemplateRef("frame");
const openIds = shallowRef<ReadonlySet<string>>(new Set());
/** The field for which the next question is, or none for a question of the form alone. */
let chosenField: CustomField | undefined;

const { isFull, add, change, remove, move } = useEditableList(questions, {
  most: MOST_INTAKE_QUESTIONS,
  start() {
    const question = chosenField ? startFieldQuestion(chosenField) : startQuestion();
    openIds.value = new Set([...openIds.value, question.id]);
    return question;
  },
  frame,
  firstField: (id) => `[data-question-id="${id}"] input`,
});

const items = computed(() =>
  questions.value.map((question, index) => ({
    id: question.id,
    label: question.label.trim() || messages.value.questions.unnamed(index + 1),
    question,
    refusedPaths: findQuestionPaths(props.refused, question),
  })),
);
watch(
  () => props.refused,
  () => {
    const refusedIds = items.value
      .filter(({ refusedPaths }) => refusedPaths.length > 0)
      .map(({ id }) => id);
    openIds.value = new Set([...openIds.value, ...refusedIds]);
  },
);
/** Why the API refused the questions as a whole, when none of them says so itself. */
const countError = computed(() => {
  const { refused } = props;
  const isRefused =
    refused?.paths.includes("questions") && isSame(refused.content.questions, questions.value);
  const isExplained = items.value.some(({ refusedPaths }) => refusedPaths.length > 0);
  return isRefused && !isExplained ? messages.value.invalid.questions : undefined;
});
const usedFieldIds = computed(() => questions.value.flatMap(({ fieldId }) => fieldId ?? []));

function addQuestion(field?: CustomField): void {
  chosenField = field;
  void add();
}

function toggle(id: string): void {
  const others = new Set(openIds.value);
  if (!others.delete(id)) others.add(id);
  openIds.value = others;
}

function describe({ type, isRequired, fieldId }: QuestionDraft): string {
  const { types, required, ofField } = messages.value.questions;
  return [types[type], fieldId && ofField, isRequired && required].filter(Boolean).join(" · ");
}
</script>

<template>
  <div ref="frame" class="space-y-4">
    <ArrangeableList
      :title="messages.questions.title"
      :items="items"
      :empty="messages.questions.none"
      :is-fixed="items.length < 2"
      @move="move"
    >
      <template #label="{ item }">
        <span class="block text-sm font-medium">{{ item.label }}</span>
        <span class="block text-sm text-muted-foreground">{{ describe(item.question) }}</span>
      </template>
      <template #default="{ item }">
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="messages.questions.editNamed(item.label)"
          :aria-expanded="openIds.has(item.id)"
          @click="toggle(item.id)"
        >
          {{ messages.questions.edit }}
          <ChevronDown aria-hidden="true" :class="{ 'rotate-180': openIds.has(item.id) }" />
        </Button>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="messages.questions.removeNamed(item.label)"
          @click="remove(item.id)"
        >
          {{ messages.questions.remove }}
        </Button>
      </template>
      <template #below="{ item }">
        <p v-if="unaskedIds.includes(item.id)" class="pb-2 text-sm">
          {{ messages.questions.notAsked }}
        </p>
        <div
          v-if="openIds.has(item.id)"
          role="group"
          :aria-label="item.label"
          :data-question-id="item.id"
          class="max-w-xl py-3"
        >
          <IntakeQuestionEditor
            :question="item.question"
            :refused-paths="item.refusedPaths"
            @change="change(item.id, $event)"
          />
        </div>
      </template>
    </ArrangeableList>
    <p v-if="countError" role="alert" class="text-sm text-destructive">{{ countError }}</p>
    <p v-if="isFull" class="text-sm">{{ messages.questions.full(MOST_INTAKE_QUESTIONS) }}</p>
    <div v-else class="flex flex-wrap items-end gap-3">
      <Button type="button" variant="outline" class="touch-target" @click="addQuestion()">
        <Plus aria-hidden="true" />{{ messages.questions.add }}
      </Button>
      <IntakeFieldChoice
        v-if="listId"
        :workspace-id="workspaceId"
        :list-id="listId"
        :used-field-ids="usedFieldIds"
        @add="addQuestion"
      />
      <p v-else class="text-sm text-muted-foreground">{{ messages.questions.listFirst }}</p>
    </div>
  </div>
</template>
