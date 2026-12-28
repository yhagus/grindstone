<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { cycleMessages } from "~/messages/cycles";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();
definePageMeta({ isOpenToPart: true });

const messages = useMessages(cycleMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();
useHead({
  title: () =>
    props.project.name ? messages.value.titleOf(props.project.name) : messages.value.title,
});

const { cycles, failure, reload, create } = useCycles(props.workspace.id, props.project.id);
onScopeDispose(onTabReturn(() => void reload()));

/** Whether the user reaches only a part of the project. */
const isLimited = computed(() => props.project.identifier === undefined);

function isPermitted(permission: WorkspacePermission): boolean {
  return !props.project.archivedAt && props.project.permissions.includes(permission);
}
const canManage = computed(() => isPermitted("cycle.manage"));
const canUpdate = computed(() => isPermitted("project.update"));
</script>

<template>
  <div class="space-y-10">
    <PageHeading :title="messages.title" :detail="messages.detail">
      <p v-if="isLimited" class="max-w-3xl text-sm text-muted-foreground">{{ messages.limited }}</p>
    </PageHeading>
    <ProjectAccessNotice :workspace-id="workspace.id" :project="project" />

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!cycles" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
    <p v-else-if="cycles.length === 0" class="text-muted-foreground">
      {{ isLimited ? messages.emptyLimited : messages.empty }}
    </p>
    <CycleList v-else :workspace-slug="workspace.slug" :project="project" :cycles="cycles" />

    <CycleCreation
      v-if="canManage"
      :workspace-id="workspace.id"
      :create="create"
      @created="reload"
    />
    <ParallelCycles
      v-if="canUpdate"
      :workspace-id="workspace.id"
      :project="project"
      :is-secondary="canManage"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
