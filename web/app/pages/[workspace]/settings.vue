<script setup lang="ts">
import type { components } from "~/generated/api";
import { dashboardMessages } from "~/messages/dashboards";
import { workspaceMessages } from "~/messages/workspaces";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workspaceMessages);
const dashboards = useMessages(dashboardMessages);
useHead({ title: () => messages.value.settings.title });

const { replaceWorkspace } = useWorkspaceAddress();
const { data: profile, error, refresh } = useProfile();
const isOwner = computed(() => profile.value?.id === props.workspace.ownerId);
</script>

<template>
  <div class="space-y-8">
    <PageHeading
      :title="messages.settings.title"
      :detail="messages.settings.purpose(workspace.name)"
    />
    <OwnershipNotice :workspace-id="workspace.id" :is-owner="isOwner" />

    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <p v-else-if="!profile" role="status" class="text-muted-foreground">
      {{ dashboards.profile.loading }}
    </p>
    <WorkspaceSettingsForm v-else-if="isOwner" :workspace="workspace" @changed="replaceWorkspace" />
    <p v-else>{{ messages.settings.ownerOnly }}</p>
  </div>
</template>
