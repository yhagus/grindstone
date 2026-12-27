<script setup lang="ts">
import type { components } from "~/generated/api";
import { projectMessages } from "~/messages/projects";
import { workflowMessages } from "~/messages/workflows";
import { workspaceMessages } from "~/messages/workspaces";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(projectMessages);
const workspaces = useMessages(workspaceMessages);
const workflowTexts = useMessages(workflowMessages);
useHead({ title: () => messages.value.create.title });
announceBreadcrumbs(() => [{ label: messages.value.create.title, path: route.path }]);

const {
  can,
  isLoaded,
  failure: permissionsFailure,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const canCreate = computed(() => can("project.create"));
const {
  workflows,
  failure: workflowsFailure,
  reload: reloadWorkflows,
} = useWorkflowList(props.workspace.id, canCreate);
const failure = computed(
  () => permissionsFailure.value ?? (canCreate.value ? workflowsFailure.value : undefined),
);

async function retry(): Promise<void> {
  await reloadPermissions();
  if (canCreate.value) await reloadWorkflows();
}
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.create.title" :detail="messages.create.detail(workspace.name)" />
    <WorkspaceAccessNotice :workspace="workspace" />

    <LoadFailure v-if="failure" :error="failure" @retry="retry" />
    <p v-else-if="!isLoaded" role="status" class="text-muted-foreground">
      {{ workspaces.permissionsLoading }}
    </p>
    <p v-else-if="!canCreate">{{ messages.create.notPermitted }}</p>
    <p v-else-if="!workflows" role="status" class="text-muted-foreground">
      {{ workflowTexts.list.loading }}
    </p>
    <ProjectForm
      v-else
      :workspace="workspace"
      :can-assign-roles="can('membership.assign_roles')"
      :workflows="workflows"
      :reload-workflows="reloadWorkflows"
    />
  </div>
</template>
