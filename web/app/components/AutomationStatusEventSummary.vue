<script setup lang="ts">
/** The part of `<AutomationEventSummary>` for an event that has statuses, with their names. */
const props = defineProps<{
  workspaceId: string;
  place: AutomationRulePlace;
  event: AutomationEvent;
}>();

const { describeEvent } = useAutomationTexts(props.workspaceId);
const { statuses, failure, reload } = useAutomationStatuses(props.workspaceId, props.place);
</script>

<template>
  <div class="space-y-2">
    <p class="wrap-anywhere">{{ describeEvent(event, statuses) }}</p>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  </div>
</template>
