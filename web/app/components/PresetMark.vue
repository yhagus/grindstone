<script setup lang="ts">
import { workspaceRoleMessages } from "~/messages/workspaceRoles";

/** Says which preset the role is, whatever its name is now. Nothing for a role that is none. */
defineProps<{ preset: WorkspaceRole["preset"] }>();

const messages = useMessages(workspaceRoleMessages);
</script>

<template>
  <p v-if="preset" class="w-fit rounded-md bg-secondary px-2 py-1 text-xs font-medium">
    {{ messages.preset[preset] }}
  </p>
</template>
