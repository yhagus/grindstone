<script setup lang="ts">
import type { components } from "~/generated/api";
import { pageVersionMessages } from "~/messages/pageVersions";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(pageVersionMessages);

/** What the address asks for. It can come from anywhere, so it may name nothing. */
const compared = computed((): ComparedVersions | undefined => {
  const { from, to } = route.query;
  if (typeof from !== "string" || from === "") return undefined;
  return typeof to === "string" && to !== "" ? { from, to } : { from };
});
</script>

<template>
  <PageVersionFrame
    v-slot="{ page, canEdit, versionsPath }"
    :workspace="workspace"
    :label="messages.comparison.title"
    path="/compare"
  >
    <PageVersionComparison
      v-if="compared"
      :key="`${compared.from}:${compared.to}`"
      :workspace-id="workspace.id"
      :workspace-slug="workspace.slug"
      :page-id="page.id"
      :compared="compared"
      :versions-path="versionsPath"
      :can-edit="canEdit"
    />
    <p v-else>{{ messages.comparison.incomplete }}</p>
  </PageVersionFrame>
</template>
