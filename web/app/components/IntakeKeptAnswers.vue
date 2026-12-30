<script setup lang="ts">
import { triageMessages } from "~/messages/triage";

/**
 * Names the answers that the work item does not get, and why. The user has to leave out those for a custom field, so
 * that no answer gets lost unseen. The model has the keys of the fields for which they did.
 */
defineProps<{
  answers: readonly UnplacedAnswer[];
  /** The fields for which the API needs the choice. */
  undecidedKeys: readonly string[];
}>();
const leftOutKeys = defineModel<readonly string[]>({ required: true });

const messages = useMessages(triageMessages);
const id = useId();

function choose(key: string, isLeftOut: boolean): void {
  const others = leftOutKeys.value.filter((other) => other !== key);
  leftOutKeys.value = isLeftOut ? [...others, key] : others;
}
</script>

<template>
  <section :aria-labelledby="id" class="space-y-3 rounded-md border p-3 text-sm">
    <h4 :id="id" class="font-semibold">{{ messages.acceptance.kept.title }}</h4>
    <p>{{ messages.acceptance.kept.detail }}</p>
    <ul class="space-y-3">
      <li
        v-for="{ answer, fieldKey, keptReason } in answers"
        :key="answer.questionId"
        class="space-y-1"
      >
        <p class="font-medium wrap-anywhere">{{ answer.label }}</p>
        <p v-if="keptReason" class="text-muted-foreground">
          {{ messages.acceptance.kept.reasons[keptReason] }}
        </p>
        <template v-if="fieldKey">
          <div class="flex items-center gap-2">
            <Checkbox
              :id="`${id}-${fieldKey}`"
              :model-value="leftOutKeys.includes(fieldKey)"
              :aria-invalid="undecidedKeys.includes(fieldKey) ? true : undefined"
              :aria-describedby="
                undecidedKeys.includes(fieldKey) ? `${id}-${fieldKey}-error` : undefined
              "
              @update:model-value="choose(fieldKey, $event)"
            />
            <Label
              :for="`${id}-${fieldKey}`"
              class="touch-target min-w-0 font-normal wrap-anywhere"
            >
              {{ messages.acceptance.kept.leaveOut(answer.label) }}
            </Label>
          </div>
          <p
            v-if="undecidedKeys.includes(fieldKey)"
            :id="`${id}-${fieldKey}-error`"
            class="text-destructive"
          >
            {{ messages.acceptance.kept.undecided }}
          </p>
        </template>
      </li>
    </ul>
  </section>
</template>
