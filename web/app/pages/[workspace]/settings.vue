<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMessages } from "~/messages/workspaces";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workspaceMessages);
useHead({ title: () => messages.value.settings.title });

const { replaceWorkspace } = useWorkspaceAddress();
const { can, isLoaded, failure, reload } = useWorkspacePermissions(() => props.workspace);
</script>

<template>
  <div class="space-y-8">
    <PageHeading
      :title="messages.settings.title"
      :detail="messages.settings.purpose(workspace.name)"
    />
    <WorkspaceAccessNotice :workspace="workspace" />

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!isLoaded" role="status" class="text-muted-foreground">
      {{ messages.permissionsLoading }}
    </p>
    <WorkspaceSettingsForm
      v-else-if="can('workspace.update')"
      :workspace="workspace"
      @changed="replaceWorkspace"
    />
    <p v-else>{{ messages.settings.notPermitted }}</p>
  </div>
</template>
