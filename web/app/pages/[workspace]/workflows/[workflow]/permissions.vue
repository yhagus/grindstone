<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { transitionMessages } from "~/messages/transitions";

/** Which roles may use which transitions of the workflow. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  workflow: Workflow;
  reload: () => Promise<void>;
}>();

const messages = useMessages(transitionMessages);
const common = useMessages(commonMessages);
useHead({ title: () => messages.value.matrix.titleOf(props.workflow.name) });

const { can, isOwner } = useWorkspacePermissions(() => props.workspace);
const canGrant = computed(() => can("workspace.manage_roles"));
const canRead = computed(() => canGrant.value || can("workflow.manage"));
const {
  grants,
  failure,
  reload: reloadGrants,
  change,
} = useTransitionGrants(props.workspace.id, props.workflow.id, canRead);

const hasUnsavedEdits = collectUnsavedEdits();

async function save(changes: TransitionGrantChange[]): Promise<void> {
  try {
    await change(changes);
  } catch (error) {
    if (isRefusal(error, "ROLE_CHANGED")) await reloadGrants();
    // A role or a transition is gone.
    if (isRefusal(error, "VALIDATION_FAILED") || isRefusal(error, "NOT_FOUND")) {
      await Promise.all([reloadGrants(), props.reload()]);
    }
    throw error;
  } finally {
    // The properties of the matrix follow the state only then.
    await nextTick();
  }
}
</script>

<template>
  <div class="space-y-8">
    <PageHeading
      :title="messages.matrix.title"
      :detail="messages.matrix.detail(workflow.name)"
      class="max-w-3xl wrap-anywhere"
    >
      <p v-if="canRead" class="text-sm">
        {{ canGrant ? messages.matrix.limit : messages.matrix.readOnly }}
      </p>
    </PageHeading>

    <p v-if="!canRead">{{ messages.matrix.notPermitted }}</p>
    <LoadFailure v-else-if="failure" :error="failure" @retry="reloadGrants" />
    <p v-else-if="!grants" role="status" class="text-muted-foreground">
      {{ messages.matrix.loading }}
    </p>
    <div v-else-if="workflow.transitions.length === 0" class="space-y-4">
      <p>{{ messages.matrix.noTransitions }}</p>
      <NuxtLink
        :to="`/${workspace.slug}/workflows/${workflow.id}`"
        :class="buttonVariants({ class: 'touch-target' })"
      >
        {{ messages.matrix.openDesigner }}
      </NuxtLink>
    </div>
    <p v-else-if="grants.roles.length === 0">{{ messages.matrix.noRoles }}</p>
    <TransitionMatrix
      v-else
      :workflow="workflow"
      :grants="grants"
      :can-grant="canGrant"
      :is-owner="isOwner"
      :save="save"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
