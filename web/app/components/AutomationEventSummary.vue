<script setup lang="ts">
/**
 * The event that starts a rule of `place`, in words. When the names in it cannot be loaded, it explains why and
 * says only what kind of event it is.
 */
const props = defineProps<{
  workspaceId: string;
  place: AutomationRulePlace;
  event: AutomationEvent;
}>();

const { describeEvent } = useAutomationTexts(props.workspaceId);
const { failure, reload } = useWorkItemQueryFields(props.workspaceId);
const needsField = computed(() => props.event.kind === "field.changed");
</script>

<template>
  <!-- Only this kind needs the statuses, which take many requests for a whole workspace. -->
  <AutomationStatusEventSummary
    v-if="event.kind === 'status.entered'"
    :workspace-id="workspaceId"
    :place="place"
    :event="event"
  />
  <div v-else class="space-y-2">
    <p class="wrap-anywhere">{{ describeEvent(event) }}</p>
    <LoadFailure v-if="needsField && failure" :error="failure" @retry="reload" />
  </div>
</template>
