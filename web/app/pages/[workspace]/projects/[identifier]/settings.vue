<script setup lang="ts">
import type { components } from "~/generated/api";
import { projectMessages } from "~/messages/projects";
import { scopeMemberMessages } from "~/messages/scopeMembers";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: Project;
}>();

const messages = useMessages(projectMessages);
const memberMessages = useMessages(scopeMemberMessages);
useHead({ title: () => messages.value.settings.titleOf(props.project.name) });

const { replaceProject } = useProjectAddress(props.workspace.id);
const { data: members, error, refresh } = useWorkspaceMembers(props.workspace.id);
const canUpdate = computed(() => props.project.permissions.includes("project.update"));

const { tree } = useWorkspaceTree();
const treeEntry = computed(() => {
  const entry = tree.value?.find(props.project.id);
  return entry?.isPathOnly === false ? entry : undefined;
});
</script>

<template>
  <div class="space-y-8">
    <PageHeading
      :title="messages.settings.title"
      :detail="messages.settings.detail(project.name)"
      class="wrap-anywhere"
    />
    <ProjectAccessNotice :workspace-id="workspace.id" :project="project" />

    <p v-if="!canUpdate">{{ messages.settings.notPermitted }}</p>
    <p v-else-if="project.archivedAt">{{ messages.settings.archived }}</p>
    <LoadFailure v-else-if="error" :error="error.cause" @retry="refresh()" />
    <p v-else-if="!members" role="status" class="text-muted-foreground">
      {{ memberMessages.loading }}
    </p>
    <ProjectSettingsForm
      v-else
      :workspace-id="workspace.id"
      :project="project"
      :members="members"
      @changed="replaceProject"
    />
    <ProjectLifecycle v-if="treeEntry" :project="treeEntry" />
  </div>
</template>
