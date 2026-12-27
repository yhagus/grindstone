<script setup lang="ts">
import type { components } from "~/generated/api";
import { projectMessages } from "~/messages/projects";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: Project;
}>();

const messages = useMessages(projectMessages);
useHead({ title: () => messages.value.settings.titleOf(props.project.name) });

const { replaceProject } = useProjectAddress(props.workspace.id);
const canUpdate = computed(() => props.project.permissions.includes("project.update"));
const {
  data: members,
  error: membersError,
  refresh: refreshMembers,
} = useWorkspaceMembers(props.workspace.id);
const {
  workflows,
  failure: workflowsFailure,
  reload: reloadWorkflows,
} = useWorkflowList(props.workspace.id, canUpdate);
const failure = computed(() => membersError.value?.cause ?? workflowsFailure.value);

const { tree } = useWorkspaceTree();
const treeEntry = computed(() => {
  const entry = tree.value?.find(props.project.id);
  return entry?.isPathOnly === false ? entry : undefined;
});

async function retry(): Promise<void> {
  await Promise.all([refreshMembers(), reloadWorkflows()]);
}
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
    <LoadFailure v-else-if="failure" :error="failure" @retry="retry" />
    <p v-else-if="!members || !workflows" role="status" class="text-muted-foreground">
      {{ messages.settings.loading }}
    </p>
    <ProjectSettingsForm
      v-else
      :workspace-id="workspace.id"
      :project="project"
      :members="members"
      :workflows="workflows"
      :reload-workflows="reloadWorkflows"
      @changed="replaceProject"
    />
    <ProjectLifecycle v-if="treeEntry" :project="treeEntry" />
  </div>
</template>
