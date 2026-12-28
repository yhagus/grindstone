<script setup lang="ts">
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/**
 * Says that the user lost a permission in the project, once the API refuses something for that reason, as
 * `<WorkspaceAccessNotice>` does for the workspace. Every page of a project with controls holds this. It
 * loads the project again, which takes the controls away.
 */
const props = defineProps<{ workspaceId: string; project: Pick<Project, "permissions"> }>();

const messages = useMessages(workspaceMemberMessages);
const profile = useLoadedProfile();
const { reload } = useProjectAddress(props.workspaceId);

/** What the user had until the API refused something. */
const before = shallowRef<WorkspacePermission[]>([]);
const notice = useTemplateRef("notice");
// Somebody who gets back what they lost does not need to read about the refusal any longer.
const isLost = computed(() =>
  before.value.some((permission) => !props.project.permissions.includes(permission)),
);

useRefusedAccess(
  props.workspaceId,
  computed(() => profile.value?.id),
  async () => {
    const previous = props.project.permissions;
    await reload();
    before.value = previous;
    // The control that had the focus is gone.
    await nextTick();
    notice.value?.focus();
  },
);
</script>

<template>
  <p
    v-if="isLost"
    ref="notice"
    role="alert"
    tabindex="-1"
    class="text-sm text-destructive outline-none"
  >
    {{ messages.permissionLost }}
  </p>
</template>
