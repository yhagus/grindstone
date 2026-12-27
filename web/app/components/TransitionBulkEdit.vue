<script setup lang="ts">
import { transitionMessages } from "~/messages/transitions";

/**
 * Gives everything that the filters leave in the matrix of grants the same conditions. Shows nothing while
 * they leave nothing, and then keeps the choice.
 */
const props = defineProps<{
  /** How many permissions the filters leave. */
  count: number;
  /** How many of them the last use changed, until something else is edited or shown. */
  changedCount?: number;
}>();
/** `choice` is a value of `toConditionChoice()`. */
const emit = defineEmits<{ set: [choice: string] }>();

const messages = useMessages(transitionMessages);
const titleId = useId();
const hintId = useId();
const conditionsId = useId();

const choice = ref(toConditionChoice(["ALL"]));
const result = computed(() => {
  if (props.changedCount === undefined) return "";
  const { done, same } = messages.value.matrix.bulk;
  return props.changedCount > 0 ? done(props.changedCount) : same;
});
</script>

<template>
  <div
    v-if="count > 0"
    role="group"
    :aria-labelledby="titleId"
    :aria-describedby="hintId"
    class="max-w-3xl space-y-3"
  >
    <div class="space-y-1">
      <h2 :id="titleId" class="font-semibold">{{ messages.matrix.bulk.title }}</h2>
      <p :id="hintId" class="text-sm text-muted-foreground">{{ messages.matrix.bulk.hint }}</p>
    </div>
    <div class="flex flex-wrap items-end gap-3">
      <div class="grid max-w-full gap-2">
        <Label :for="conditionsId">{{ messages.matrix.bulk.conditions }}</Label>
        <TransitionConditionSelect
          :id="conditionsId"
          v-model="choice"
          can-be-none
          class="max-w-full"
        />
      </div>
      <Button type="button" variant="outline" class="touch-target" @click="emit('set', choice)">
        {{ messages.matrix.bulk.submit(count) }}
      </Button>
    </div>
    <p role="status" :class="result ? 'text-sm' : 'sr-only'">{{ result }}</p>
  </div>
</template>
