<script setup lang="ts">
import type { components } from "~/generated/api";
import { treeMessages } from "~/messages/tree";

/** Who holds roles in the folder itself, for those who may assign them there. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  folder: ReachedNode;
}>();
/** The user follows a link to another page. */
const emit = defineEmits<{ left: [] }>();

const messages = useMessages(treeMessages);

const scope = computed<MemberScope>(() => ({
  kind: "folder",
  id: props.folder.id,
  ownPermissions: props.folder.permissions,
}));
</script>

<template>
  <p v-if="!canAssignIn(folder)" role="alert" class="text-sm">{{ messages.share.notPermitted }}</p>
  <div v-else class="min-w-0 space-y-8 [&_h2]:text-base">
    <div class="space-y-2 text-sm">
      <p>{{ messages.share.guests }}</p>
      <p>{{ messages.share.others[folder.isRestricted ? "restricted" : "open"] }}</p>
    </div>
    <ScopeMembers
      :workspace="workspace"
      :scope="scope"
      :is-restricted="folder.isRestricted"
      @left="emit('left')"
    />
  </div>
</template>
