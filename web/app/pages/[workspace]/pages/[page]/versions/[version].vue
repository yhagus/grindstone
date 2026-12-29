<script setup lang="ts">
import type { components } from "~/generated/api";
import { pageVersionMessages } from "~/messages/pageVersions";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(pageVersionMessages);
const versionId = computed(() => String(route.params.version));
</script>

<template>
  <PageVersionFrame
    v-slot="{ page, canEdit, versionsPath }"
    :workspace="workspace"
    :label="messages.reading.title"
    :path="`/${versionId}`"
  >
    <PageVersionReading
      :key="versionId"
      :workspace-id="workspace.id"
      :workspace-slug="workspace.slug"
      :page-id="page.id"
      :version-id="versionId"
      :versions-path="versionsPath"
      :can-edit="canEdit"
    />
  </PageVersionFrame>
</template>
