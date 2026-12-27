<script setup lang="ts">
import type { components } from "~/generated/api";
import { projectMessages } from "~/messages/projects";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: Project;
}>();

const messages = useMessages(projectMessages);
useHead({ title: () => messages.value.members.titleOf(props.project.name) });

const { reload } = useProjectAddress(props.workspace.id);
const scope = computed<MemberScope>(() => ({
  kind: "project",
  id: props.project.id,
  ownPermissions: props.project.permissions,
}));
const canAssign = computed(() => props.project.permissions.includes("membership.assign_roles"));
</script>

<template>
  <div class="space-y-8">
    <PageHeading
      :title="messages.members.title"
      :detail="messages.members.detail(project.name)"
      class="wrap-anywhere"
    >
      <p class="max-w-3xl text-sm">{{ messages.members.replacement }}</p>
      <p class="max-w-3xl text-sm">{{ messages.members.others[project.visibility] }}</p>
    </PageHeading>
    <ProjectAccessNotice :workspace-id="workspace.id" :project="project" />

    <ScopeMembers
      v-if="canAssign"
      :workspace="workspace"
      :scope="scope"
      :is-restricted="project.visibility === 'private'"
      :reload-permissions="reload"
    />
    <p v-else>{{ messages.members.notPermitted }}</p>
  </div>
</template>
