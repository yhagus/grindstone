<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { workspaceMessages } from "~/messages/workspaces";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workspaceMessages);
const common = useMessages(commonMessages);
useHead({ title: () => messages.value.settings.title });

const hasUnsavedEdits = collectUnsavedEdits();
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
    <template v-else-if="can('workspace.update')">
      <WorkspaceSettingsForm :workspace="workspace" @changed="replaceWorkspace" />
      <PageTemplateSettings :workspace-id="workspace.id" />
    </template>
    <p v-else>{{ messages.settings.notPermitted }}</p>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
