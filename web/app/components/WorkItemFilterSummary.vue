<script setup lang="ts">
import { automationMessages } from "~/messages/automations";

/** Shows a filter in words, with its groups inside each other, to somebody who cannot change it. */
const props = defineProps<{ workspaceId: string; place: QueryPlace; filter: FilterGroup }>();

const messages = useMessages(automationMessages);
const { fields } = useWorkItemQueryFields(props.workspaceId);
</script>

<template>
  <div class="space-y-1">
    <p>{{ filter.match === "any" ? messages.summary.any : messages.summary.all }}</p>
    <ul class="list-disc space-y-1 ps-5">
      <li v-for="node in filter.nodes" :key="node.id" class="wrap-anywhere">
        <WorkItemFilterSummary
          v-if="isFilterGroup(node)"
          :workspace-id="workspaceId"
          :place="place"
          :filter="node"
        />
        <WorkItemConditionSummary
          v-else-if="fields"
          :workspace-id="workspaceId"
          :place="place"
          :condition="node"
          :field="fields.find(({ key }) => key === node.field)"
        />
      </li>
    </ul>
  </div>
</template>
