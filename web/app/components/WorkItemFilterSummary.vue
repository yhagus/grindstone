<script setup lang="ts">
import { workItemFilterMessages } from "~/messages/workItemFilters";

/** Shows a filter in words, with its groups inside each other, to somebody who cannot change it. */
const props = defineProps<{ workspaceId: string; place: QueryPlace; filter: FilterGroup }>();

const messages = useMessages(workItemFilterMessages);
const { fields, failure, reload } = useWorkItemQueryFields(props.workspaceId);
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!fields" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
  <div v-else class="space-y-1">
    <p>{{ filter.match === "any" ? messages.holding.any : messages.holding.all }}</p>
    <ul class="list-disc space-y-1 ps-5">
      <li v-for="node in filter.nodes" :key="node.id" class="wrap-anywhere">
        <WorkItemFilterSummary
          v-if="isFilterGroup(node)"
          :workspace-id="workspaceId"
          :place="place"
          :filter="node"
        />
        <WorkItemConditionSummary
          v-else
          :workspace-id="workspaceId"
          :place="place"
          :condition="node"
          :field="fields.find(({ key }) => key === node.field)"
        />
      </li>
    </ul>
  </div>
</template>
