<script setup lang="ts">
/**
 * Chooses the conditions under which a role has a transition. The model is a value of
 * `toConditionChoice()`. With `canBeNone`, not giving the transition is a choice too. Label it with
 * `aria-label` or a `<Label>`.
 */
const props = defineProps<{ canBeNone?: boolean }>();
const model = defineModel<string>({ required: true });

const { describeConditions } = useTransitionTexts();

const options = computed(() => {
  const choices = props.canBeNone ? ["", ...CONDITION_CHOICES] : [...CONDITION_CHOICES];
  // The API also takes combinations that nobody needs, such as "ALL" with another condition.
  if (!choices.includes(model.value)) choices.push(model.value);
  return choices.map((choice) => ({
    choice,
    text: describeConditions(readConditionChoice(choice)),
  }));
});
</script>

<template>
  <NativeSelect v-model="model">
    <option v-for="{ choice, text } in options" :key="choice" :value="choice">{{ text }}</option>
  </NativeSelect>
</template>
