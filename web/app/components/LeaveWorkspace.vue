<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/** Ends the user's own membership. The owner reads what has to happen first. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  isOwner: boolean;
}>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMemberMessages);
const titleId = useId();
const openFromHere = useNavigationFromHere();

async function leave(): Promise<void> {
  const params = { path: { workspaceId: props.workspace.id } };
  await unwrap($api.POST("/api/v1/workspaces/{workspaceId}/leave", { params }));
  await openFromHere("/");
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.leave.title }}</h2>
      <p class="text-sm text-muted-foreground">
        {{ isOwner ? messages.leave.ownerDetail : messages.leave.detail }}
      </p>
    </div>
    <RowAction
      v-if="!isOwner"
      :label="messages.leave.submit"
      :subject="workspace.name"
      :question="messages.leave.question(workspace.name)"
      :run="leave"
    />
  </section>
</template>
