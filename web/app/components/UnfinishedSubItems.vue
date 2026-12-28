<script setup lang="ts">
import { subItemMessages } from "~/messages/subItems";
import { transitionRequirementMessages } from "~/messages/transitionRequirements";

/**
 * The sub-items that stand in the way of completing a work item, as `<TransitionOutcome>` shows them for a
 * check. `effect` says what they cause. Of hidden ones, it shows only the number.
 */
defineProps<{ unfinished: UnfinishedSubItems; effect: string }>();
const emit = defineEmits<{ show: [] }>();

const messages = useMessages(subItemMessages);
const requirementTexts = useMessages(transitionRequirementMessages);
const titleId = useId();
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-2">
    <p :id="titleId" class="font-medium">{{ requirementTexts.outcome.unfinished }}</p>
    <p>{{ effect }}</p>
    <ul class="list-disc space-y-1 pl-5">
      <li v-for="subItem in unfinished.items" :key="subItem.id" class="wrap-anywhere">
        {{ nameWorkItem(subItem) }}
      </li>
      <li v-if="unfinished.total > unfinished.items.length">
        {{ messages.more(unfinished.total - unfinished.items.length) }}
      </li>
      <li v-if="unfinished.hiddenCount > 0">{{ messages.hidden(unfinished.hiddenCount) }}</li>
    </ul>
    <Button type="button" variant="outline" size="sm" class="touch-target" @click="emit('show')">
      {{ messages.show }}
    </Button>
  </section>
</template>
