<script setup lang="ts">
import { workflowMessages } from "~/messages/workflows";

/** The statuses of the open workflow. With `canManage`, they can be added, edited, moved and removed. */
defineProps<{
  workspace: { id: string; slug: string };
  workflow: Workflow;
  categories: readonly StatusCategory[];
  canManage: boolean;
  change: ChangeWorkflow;
  reload: () => Promise<void>;
}>();

const messages = useMessages(workflowMessages);
const titleId = useId();
const createTitleId = useId();
const retirement = useTemplateRef("retirement");
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-6">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.status.title }}</h2>
    <WorkflowStatusList v-if="!canManage" :statuses="workflow.statuses" :categories="categories" />
    <template v-else>
      <WorkflowStatusArrangement
        :workspace-id="workspace.id"
        :workflow="workflow"
        :categories="categories"
        :change="change"
        @retire="retirement?.open($event)"
      />
      <WorkflowStatusRetirement
        ref="retirement"
        :workspace-id="workspace.id"
        :workflow="workflow"
        :change="change"
        :reload="reload"
      />
      <section :aria-labelledby="createTitleId" class="space-y-4">
        <div class="space-y-1">
          <h3 :id="createTitleId" class="font-semibold">{{ messages.status.create }}</h3>
          <p class="text-sm text-muted-foreground">{{ messages.status.createHint }}</p>
        </div>
        <StatusCategoriesMissing v-if="categories.length === 0" :workspace-slug="workspace.slug" />
        <WorkflowStatusCreation
          v-else
          :workspace-id="workspace.id"
          :workflow="workflow"
          :categories="categories"
          :change="change"
        />
      </section>
    </template>
  </section>
</template>
