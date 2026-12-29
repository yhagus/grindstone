<script setup lang="ts">
import { CircleCheck, CircleX } from "@lucide/vue";

import { transitionRequirementMessages } from "~/messages/transitionRequirements";

/**
 * What a transition requires, in words. With `isMet`, each line also says whether a work item has it. That
 * works for a check and, with `readUnmetRequirements()`, for a refused change of a real work item. The slot
 * holds the controls of a line.
 */
const props = defineProps<{
  workspaceId: string;
  requirements: readonly (DescribedRequirement & Partial<JudgedRequirement>)[];
}>();
defineSlots<{
  default?(props: { requirement: DescribedRequirement & Partial<JudgedRequirement> }): unknown;
}>();

const messages = useMessages(transitionRequirementMessages);
const { describeRequirement } = useRequirementTexts(props.workspaceId);
const { entries: relationshipKinds, reload: reloadRelationshipKinds } = useRelationshipKinds(
  props.workspaceId,
);

// Somebody can have added a kind since they were loaded.
const hasUnknownRelationship = computed(() => {
  if (!relationshipKinds.value) return false;
  const known = new Set(listReadings(relationshipKinds.value).map(({ key }) => key));
  return listAskedRelationships(props.requirements).some((key) => !known.has(key));
});
watch(
  hasUnknownRelationship,
  (isUnknown) => {
    if (isUnknown) void reloadRelationshipKinds();
  },
  { immediate: true },
);

/** Several hidden requirements look the same, so only their places tell them apart. */
function toLineKey(requirement: DescribedRequirement, place: number): string | number {
  return requirement.isHidden ? place : toRequirementSubject(requirement);
}
</script>

<template>
  <ul class="divide-y border-y text-sm">
    <li
      v-for="(requirement, place) in requirements"
      :key="toLineKey(requirement, place)"
      class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 py-2"
    >
      <span class="min-w-0">
        <span class="wrap-anywhere">{{ describeRequirement(requirement) }}</span>
        <span
          v-if="requirement.isHidden && requirement.isMet === false"
          class="block text-muted-foreground"
        >
          {{ messages.outcome.hiddenUnmet }}
        </span>
        <span v-if="requirement.approvalState" class="block text-muted-foreground">
          {{ messages.outcome.approvalStates[requirement.approvalState] }}
        </span>
      </span>
      <span
        v-if="requirement.isMet !== undefined"
        class="inline-flex items-center gap-1.5 font-medium"
        :class="{ 'text-destructive': !requirement.isMet }"
      >
        <component
          :is="requirement.isMet ? CircleCheck : CircleX"
          aria-hidden="true"
          class="size-4"
        />
        {{ requirement.isMet ? messages.outcome.met : messages.outcome.unmet }}
      </span>
      <slot :requirement="requirement" />
    </li>
  </ul>
</template>
