<script setup lang="ts">
import type { components } from "~/generated/api";
import { pageVersionMessages } from "~/messages/pageVersions";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(pageVersionMessages);
</script>

<template>
  <PageVersionFrame
    v-slot="{ page, canEdit, canDelete, versionsPath }"
    :workspace="workspace"
    :label="messages.title"
  >
    <PageVersions
      :workspace="workspace"
      :page-id="page.id"
      :versions-path="versionsPath"
      :can-edit="canEdit"
      :can-delete="canDelete"
    />
  </PageVersionFrame>
</template>
