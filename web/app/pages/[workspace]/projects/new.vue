<script setup lang="ts">
import type { components } from "~/generated/api";
import { projectMessages } from "~/messages/projects";
import { workspaceMessages } from "~/messages/workspaces";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(projectMessages);
const workspaces = useMessages(workspaceMessages);
useHead({ title: () => messages.value.create.title });
announceBreadcrumbs(() => [{ label: messages.value.create.title, path: route.path }]);

const { can, isLoaded, failure, reload } = useWorkspacePermissions(() => props.workspace);
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.create.title" :detail="messages.create.detail(workspace.name)" />
    <WorkspaceAccessNotice :workspace="workspace" />

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!isLoaded" role="status" class="text-muted-foreground">
      {{ workspaces.permissionsLoading }}
    </p>
    <ProjectForm
      v-else-if="can('project.create')"
      :workspace="workspace"
      :can-assign-roles="can('membership.assign_roles')"
    />
    <p v-else>{{ messages.create.notPermitted }}</p>
  </div>
</template>
