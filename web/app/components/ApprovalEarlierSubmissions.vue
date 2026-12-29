<script setup lang="ts">
import { approvalMessages } from "~/messages/approvals";

/** The former submissions of a request with all their decisions. */
const props = defineProps<{ workspaceId: string; itemId: string; request: ApprovalRequest }>();

const messages = useMessages(approvalMessages);
const { describeSubmission, namePerson } = useApprovalTexts();
const { formatDateTime } = useDates();
const { submissions, failure, hasEarlier, loadEarlier, reload } = useApprovalSubmissions(
  props.workspaceId,
  props.itemId,
  () => props.request,
);
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!submissions" role="status" class="text-muted-foreground">
    {{ messages.submissions.loading }}
  </p>
  <div v-else class="space-y-4">
    <ol reversed class="space-y-4">
      <li v-for="submission in submissions" :key="submission.number" class="space-y-2">
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
          <h4 class="font-medium">{{ messages.submissions.title(submission.number) }}</h4>
          <AutomationMark v-bind="describeSubmission(submission.state)" />
        </div>
        <p class="wrap-anywhere text-muted-foreground">
          {{ messages.submissions.submittedBy(namePerson(submission.submittedBy)) }} ·
          <time :datetime="submission.submittedAt">
            {{ formatDateTime(submission.submittedAt) }}
          </time>
        </p>
        <ApprovalEnding :submission="submission" />
        <ApprovalSteps :steps="submission.steps" />
      </li>
    </ol>
    <LoadMoreButton v-if="hasEarlier" :label="messages.submissions.earlier" :load="loadEarlier" />
  </div>
</template>
