<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { workflowMessages } from "~/messages/workflows";

/**
 * The designer of one workflow. Each section is a component of its own, which reads `workflow` and changes
 * it through `change`, so that a new section needs nothing from the others.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  workflow: Workflow;
  change: ChangeWorkflow;
  reload: () => Promise<void>;
}>();

const messages = useMessages(workflowMessages);
const common = useMessages(commonMessages);
const detailsTitleId = useId();
useHead({ title: () => props.workflow.name });

const { can } = useWorkspacePermissions(() => props.workspace);
const canManage = computed(() => can("workflow.manage"));
const {
  entries: categories,
  failure: categoriesFailure,
  reload: reloadCategories,
} = useStatusCategories(props.workspace.id);
onScopeDispose(onTabReturn(() => void reloadCategories()));

const hasUnsavedEdits = collectUnsavedEdits();
const isRemoved = ref(false);
</script>

<template>
  <div class="space-y-10">
    <PageHeading
      :title="workflow.name"
      :detail="messages.workflow.detail(workspace.name)"
      class="wrap-anywhere"
    >
      <template v-if="!canManage">
        <p v-if="workflow.description" class="whitespace-pre-line">{{ workflow.description }}</p>
        <p class="text-sm">{{ messages.workflow.readOnly }}</p>
      </template>
    </PageHeading>

    <LoadFailure v-if="categoriesFailure" :error="categoriesFailure" @retry="reloadCategories" />
    <p v-else-if="!categories" role="status" class="text-muted-foreground">
      {{ messages.workflow.loading }}
    </p>
    <template v-else>
      <section v-if="canManage" :aria-labelledby="detailsTitleId" class="space-y-4">
        <h2 :id="detailsTitleId" class="text-xl font-semibold">{{ messages.workflow.details }}</h2>
        <WorkflowDetailsForm :workspace-id="workspace.id" :workflow="workflow" :change="change" />
      </section>
      <WorkflowStatuses
        :workspace="workspace"
        :workflow="workflow"
        :categories="categories"
        :can-manage="canManage"
        :change="change"
        :reload="reload"
      />
      <WorkflowChildrenPolicy
        :workspace-id="workspace.id"
        :workflow="workflow"
        :can-manage="canManage"
        :change="change"
      />
      <WorkflowTransitions
        :workspace="workspace"
        :workflow="workflow"
        :can-manage="canManage"
        :can-grant="can('workspace.manage_roles')"
        :change="change"
      />
      <WorkflowRemoval
        v-if="canManage"
        :workspace="workspace"
        :workflow="workflow"
        @removed="isRemoved = true"
      />
    </template>
    <LeaveConfirmation :is-edited="hasUnsavedEdits && !isRemoved" :detail="common.leave.unsaved" />
  </div>
</template>
