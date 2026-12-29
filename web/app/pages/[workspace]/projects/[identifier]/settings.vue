<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { projectMessages } from "~/messages/projects";
import { workItemSettingsMessages } from "~/messages/workItemSettings";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: Project;
}>();

const messages = useMessages(projectMessages);
const common = useMessages(commonMessages);
const workItemTexts = useMessages(workItemSettingsMessages);
useHead({ title: () => messages.value.settings.titleOf(props.project.name) });
const hasUnsavedEdits = collectUnsavedEdits();

const { replaceProject } = useProjectAddress(props.workspace.id);
const { can } = useWorkspacePermissions(() => props.workspace);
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

const {
  settings: workItemSettings,
  failure: workItemSettingsFailure,
  reload: reloadWorkItemSettings,
} = useProjectWorkItemSettings(props.workspace.id, props.project.id);
useReadOnReturn(reloadWorkItemSettings, 2);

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

    <template v-if="canUpdate && !project.archivedAt">
      <LoadFailure
        v-if="workItemSettingsFailure"
        :error="workItemSettingsFailure"
        @retry="reloadWorkItemSettings"
      />
      <p v-else-if="!workItemSettings" role="status" class="text-muted-foreground">
        {{ workItemTexts.project.loading }}
      </p>
      <ProjectWorkItemSettings
        v-else
        :workspace-id="workspace.id"
        :project="project"
        :settings="workItemSettings"
      />
      <WorkItemTemplateSettings
        v-if="workItemSettings"
        :key="`templates:${project.id}`"
        :workspace="workspace"
        :project="{ id: project.id, settings: workItemSettings }"
      />
      <PageTemplateSettings
        :key="`page-templates:${project.id}`"
        :workspace-id="workspace.id"
        :project-id="project.id"
      />
      <FieldSettings
        :key="project.id"
        :workspace-id="workspace.id"
        :definitions-path="can('field.manage') ? `/${workspace.slug}/custom-fields` : undefined"
        :place="{ kind: 'project', id: project.id }"
        can-edit
      />
    </template>
    <ProjectLifecycle v-if="treeEntry" :project="treeEntry" />
    <LeaveConfirmation
      :is-edited="hasUnsavedEdits"
      :detail="common.leave.unsaved"
      :is-still-shown="
        (to, from) => isSamePlace(to, from) || to.params.identifier === project.identifier
      "
    />
  </div>
</template>
