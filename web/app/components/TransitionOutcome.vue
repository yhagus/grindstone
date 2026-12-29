<script setup lang="ts">
import { CircleCheck, CircleX, TriangleAlert } from "@lucide/vue";

import { transitionCheckMessages } from "~/messages/transitionChecks";
import { transitionRequirementMessages } from "~/messages/transitionRequirements";

/** Explains the decision about a transition: its outcome and everything that led to it. */
const props = defineProps<{
  workspaceId: string;
  check: TransitionCheck;
  /** Whether the user accepted unfinished sub-items for this decision. */
  isConfirmed: boolean;
  /** The stored work item whose approval counted, and the status that it was checked for. */
  approvalOf?: { itemKey: string; toStatusId: string };
}>();

const OUTCOME_ICONS = {
  allowed: CircleCheck,
  confirmation_required: TriangleAlert,
  refused: CircleX,
} as const satisfies Record<TransitionCheck["outcome"], unknown>;

const messages = useMessages(transitionRequirementMessages);
const checkTexts = useMessages(transitionCheckMessages);
/** Without a stored work item, there is no approval to say anything about. */
const requirements = computed(() =>
  props.approvalOf
    ? props.check.requirements
    : props.check.requirements.map((requirement) => ({ ...requirement, approvalState: undefined })),
);
const requirementsTitleId = useId();
const unfinishedTitleId = useId();
const heading = useTemplateRef("heading");

const isMandatory = computed(() =>
  props.check.requirements.some(({ kind }) => kind === "children_finished"),
);
const childrenEffect = computed(() => {
  if (isMandatory.value) return messages.value.outcome.mandatory;
  const { childrenPolicy } = props.check;
  return childrenPolicy && messages.value.outcome.unfinishedEffects[childrenPolicy];
});
const wasConfirmationUsed = computed(
  () => props.isConfirmed && props.check.outcome === "allowed" && !isMandatory.value,
);

defineExpose({ focus: () => heading.value?.focus() });
</script>

<template>
  <div class="space-y-5 text-sm">
    <h3
      ref="heading"
      tabindex="-1"
      class="flex items-center gap-2 text-lg font-semibold"
      :class="{ 'text-destructive': check.outcome === 'refused' }"
    >
      <component :is="OUTCOME_ICONS[check.outcome]" aria-hidden="true" class="size-5 shrink-0" />
      {{ messages.outcome.titles[check.outcome] }}
    </h3>

    <p v-if="!check.hasTransition">{{ messages.outcome.noTransition }}</p>
    <template v-else>
      <p v-if="!check.isGranted">{{ messages.outcome.notGranted }}</p>
      <section :aria-labelledby="requirementsTitleId" class="space-y-2">
        <h4 :id="requirementsTitleId" class="font-medium">{{ messages.outcome.requirements }}</h4>
        <TransitionRequirementList
          v-if="check.requirements.length > 0"
          v-slot="{ requirement }"
          :workspace-id="workspaceId"
          :requirements="requirements"
        >
          <template v-if="requirement.kind === 'approval'">
            <RequiredApprovalLink
              v-if="approvalOf"
              v-bind="approvalOf"
              :state="requirement.approvalState"
            />
            <p v-else class="basis-full text-muted-foreground">{{ checkTexts.approval.none }}</p>
          </template>
        </TransitionRequirementList>
        <p v-else>{{ messages.none }}</p>
      </section>
    </template>

    <section
      v-if="check.unfinishedChildren.length > 0"
      :aria-labelledby="unfinishedTitleId"
      class="space-y-2"
    >
      <h4 :id="unfinishedTitleId" class="font-medium">{{ messages.outcome.unfinished }}</h4>
      <p>{{ childrenEffect }}</p>
      <p v-if="wasConfirmationUsed">{{ messages.outcome.confirmed }}</p>
      <ul class="list-disc space-y-1 pl-5">
        <li v-for="(title, place) in check.unfinishedChildren" :key="place" class="wrap-anywhere">
          {{ title }}
        </li>
      </ul>
    </section>
  </div>
</template>
