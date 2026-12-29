<script setup lang="ts">
import { approvalMessages } from "~/messages/approvals";

/** Why a submission counts no longer although its reviewers did not end it, or when its approval was used. */
const props = defineProps<{ submission: ApprovalSubmission }>();

const messages = useMessages(approvalMessages);
const { nameFields } = useApprovalTexts();
const { formatDateTime } = useDates();

const reason = computed(() => {
  const { invalidation } = props.submission;
  return (
    invalidation && (messages.value.ending[invalidation.reason] ?? messages.value.ending.unknown)
  );
});
const changedFields = computed(() => {
  const { fields = [], hiddenFieldCount } = props.submission.invalidation ?? {};
  return nameFields(fields, hiddenFieldCount);
});
</script>

<template>
  <div v-if="reason" class="space-y-1 border-l-2 border-destructive pl-3 wrap-anywhere">
    <p>{{ reason }}</p>
    <p v-if="changedFields">
      <span class="font-medium">{{ messages.ending.changed }}</span> {{ changedFields }}
    </p>
  </div>
  <p v-else-if="submission.usedAt">
    {{ messages.ending.used(formatDateTime(submission.usedAt)) }}
  </p>
</template>
