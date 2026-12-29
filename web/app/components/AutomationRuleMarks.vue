<script setup lang="ts">
import { Ban, CircleCheck, CirclePause, TriangleAlert } from "@lucide/vue";

import { automationMessages } from "~/messages/automations";

/** Says with icons and words whether a rule is enabled, left out in the open place, or needs a repair. */
const props = defineProps<{ rule: AutomationRule }>();

const messages = useMessages(automationMessages);

interface Mark extends StateLook {
  text: string;
}

const marks = computed<Mark[]>(() => {
  const { enabled, disabled, excluded, broken } = messages.value.list.marks;
  const shown: Mark[] = [
    props.rule.enabled
      ? { icon: CircleCheck, text: enabled, colors: STATE_COLORS.active }
      : { icon: CirclePause, text: disabled, colors: STATE_COLORS.neutral },
  ];
  if (props.rule.isExcluded)
    shown.push({ icon: Ban, text: excluded, colors: STATE_COLORS.neutral });
  if (props.rule.problems.length > 0) {
    shown.push({ icon: TriangleAlert, text: broken, colors: STATE_COLORS.problem });
  }
  return shown;
});
</script>

<template>
  <span class="inline-flex flex-wrap gap-1">
    <StateMark v-for="mark in marks" :key="mark.text" v-bind="mark" class="shrink-0" />
  </span>
</template>
