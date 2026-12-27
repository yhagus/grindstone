<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/** The custom fields of a list, with controls for those who may change the list. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
  list: ReachedNode;
}>();

const messages = useMessages(workspaceMemberMessages);
const { can } = useWorkspacePermissions(() => props.workspace);

const isAllowed = computed(() => props.list.permissions.includes("list.update"));
const canEdit = computed(() => isPermitted(props.tree, props.list, "list.update"));
const project = computed(() => props.tree.find(props.list.projectId));

/** The tree says so soon after the API refused a change for that reason. The controls are gone then. */
const isPermissionLost = ref(false);
const notice = useTemplateRef("notice");
watch(isAllowed, async (isStillAllowed) => {
  isPermissionLost.value = !isStillAllowed;
  await nextTick();
  notice.value?.focus();
});
</script>

<template>
  <div class="space-y-5">
    <p
      v-if="isPermissionLost"
      ref="notice"
      role="alert"
      tabindex="-1"
      class="text-sm text-destructive outline-none"
    >
      {{ messages.permissionLost }}
    </p>
    <FieldSettings
      :workspace-id="workspace.id"
      :definitions-path="can('field.manage') ? `/${workspace.slug}/custom-fields` : undefined"
      :place="{ kind: 'list', id: list.id }"
      :can-edit="canEdit"
      :project-id="project?.isPathOnly === false ? project.id : undefined"
    />
  </div>
</template>
