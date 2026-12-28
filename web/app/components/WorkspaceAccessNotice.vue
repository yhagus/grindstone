<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/**
 * Says that the user lost the ownership or a permission, once the API refuses something for that reason.
 * Both can change in another tab while a page still offers the controls for them. Every page with such
 * controls holds this. It loads the workspace and the permissions again, which takes the controls away.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workspaceMemberMessages);
const { reload: reloadWorkspace } = useWorkspaceAddress();
const {
  can,
  permissions,
  isOwner,
  userId,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);

/** What the user had until the API refused something. */
const before = shallowRef<{ isOwner: boolean; permissions: WorkspacePermission[] }>();
const notice = useTemplateRef("notice");

// Somebody who gets back what they lost does not need to read about the refusal any longer.
const text = computed(() => {
  if (!before.value) return undefined;
  if (before.value.isOwner && !isOwner.value) return messages.value.ownershipLost;
  const isMissing = before.value.permissions.some((permission) => !can(permission));
  return isMissing ? messages.value.permissionLost : undefined;
});

useRefusedAccess(props.workspace.id, userId, async () => {
  const previous = { isOwner: isOwner.value, permissions: permissions.value };
  await Promise.all([reloadWorkspace(), reloadPermissions()]);
  // Another refusal can come after the one that is explained. By then the user has less than before that.
  const explained = text.value ? before.value : undefined;
  before.value = {
    isOwner: previous.isOwner || (explained?.isOwner ?? false),
    permissions: [...previous.permissions, ...(explained?.permissions ?? [])],
  };
  // The control that had the focus is gone.
  await nextTick();
  notice.value?.focus();
});
</script>

<template>
  <p
    v-if="text"
    ref="notice"
    role="alert"
    tabindex="-1"
    class="text-sm text-destructive outline-none"
  >
    {{ text }}
  </p>
</template>
