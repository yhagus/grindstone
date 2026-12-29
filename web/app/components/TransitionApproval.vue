<script setup lang="ts">
import { approvalMessages } from "~/messages/approvals";

/** The approval that a transition requires, for reading: its steps with their reviewers, and what ends it. */
const props = defineProps<{ policy: ApprovalPolicy }>();

const messages = useMessages(approvalMessages);
const { nameFields } = useApprovalTexts();
const material = computed(() => nameFields(props.policy.materialFields));
</script>

<template>
  <div class="space-y-3 text-sm">
    <ol class="space-y-3">
      <li v-for="(step, index) in policy.steps" :key="index" class="space-y-1 border-l pl-3">
        <p class="font-medium">{{ messages.step.title(index + 1) }}</p>
        <ApprovalStepReviewers :reviewers="step.reviewers" :roles="step.roles" />
        <p>
          <span class="text-muted-foreground">{{ messages.edit.threshold }}:</span>
          {{ step.threshold }}
        </p>
      </li>
    </ol>
    <p class="wrap-anywhere">
      {{ material ? messages.request.endsWith(material) : messages.policy.noFields }}
    </p>
  </div>
</template>
