<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { accessManagementMessages } from "~/messages/accessManagement";
import { workspaceRoleMessages } from "~/messages/workspaceRoles";

/** A button that asks for a name and copies the role under it. The copy opens. */
const props = defineProps<{ workspace: { id: string; slug: string }; role: WorkspaceRole }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceRoleMessages);
const common = useMessages(accessManagementMessages);
const trigger = useTemplateRef("trigger");
const panel = useTemplateRef("panel");
const { isOpen, open, close } = useInlinePanel(panel, trigger, (opened) =>
  opened.querySelector("input")?.select(),
);

function duplicate(name: string): Promise<WorkspaceRole> {
  const params = { path: { workspaceId: props.workspace.id, roleId: props.role.id } };
  return unwrap(
    $api.POST("/api/v1/workspaces/{workspaceId}/roles/{roleId}/duplicate", {
      params,
      body: { name },
    }),
  );
}
</script>

<template>
  <div
    v-if="isOpen"
    ref="panel"
    role="group"
    :aria-label="messages.duplicate.title(role.name)"
    class="w-full max-w-sm rounded-md border p-3"
  >
    <RoleNameForm
      :workspace="workspace"
      :label="messages.duplicate.name"
      :suggestion="messages.duplicate.suggestion(role.name)"
      :submit-label="messages.duplicate.submit"
      :submitting-label="messages.duplicate.submitting"
      :create="duplicate"
    >
      <Button type="button" variant="outline" class="touch-target" @click="close">{{
        common.cancel
      }}</Button>
    </RoleNameForm>
  </div>
  <button
    v-else
    ref="trigger"
    type="button"
    :aria-label="`${messages.duplicate.open}: ${role.name}`"
    :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
    @click="open"
  >
    {{ messages.duplicate.open }}
  </button>
</template>
