<script setup lang="ts">
import type { components } from "~/generated/api";
import { transitionCheckMessages } from "~/messages/transitionChecks";
import { workflowMessages } from "~/messages/workflows";

/** The workflow that counts in a list, with its statuses, where it comes from and what the user may do. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  list: ReachedNode;
}>();

const messages = useMessages(workflowMessages);
const checkMessages = useMessages(transitionCheckMessages);
const titleId = useId();
const { effective, failure, reload } = useListWorkflow(props.workspace.id, () => props.list);
const { entries: categories } = useStatusCategories(props.workspace.id);
const { canRead: canReadWorkflows } = useWorkflowReading(() => props.workspace);
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-2xl space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.ofList.title }}</h2>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!effective" role="status" class="text-sm text-muted-foreground">
      {{ messages.ofList.loading }}
    </p>
    <template v-else>
      <div class="space-y-1">
        <template v-if="effective.workflow">
          <NuxtLink
            v-if="canReadWorkflows"
            :to="`/${workspace.slug}/workflows/${effective.workflow.id}`"
            class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline underline-offset-4"
          >
            {{ effective.workflow.name }}
          </NuxtLink>
          <p v-else class="font-medium wrap-anywhere">{{ effective.workflow.name }}</p>
        </template>
        <p class="text-sm text-muted-foreground">{{ messages.ofList.sources[effective.source] }}</p>
      </div>
      <template v-if="effective.workflow">
        <WorkflowStatusList :statuses="effective.workflow.statuses" :categories="categories" />
        <ListTransitions :workflow="effective.workflow" />
        <NuxtLink
          v-if="effective.workflow.transitions.length > 0"
          :to="{
            path: `/${workspace.slug}/workflows/${effective.workflow.id}/check`,
            query: { list: list.id },
          }"
          class="inline-flex touch-target items-center rounded-sm text-sm font-medium underline underline-offset-4"
        >
          {{ checkMessages.openInList }}
        </NuxtLink>
      </template>
    </template>
  </section>
</template>
