<script setup lang="ts">
/** Tells everybody who has the page open whether others can read it, and leads to the dialog about that. */
const props = defineProps<{ workspaceId: string; pageId: string }>();

const { state } = usePagePublication(props.workspaceId, props.pageId);
const { openTreeDialog } = useTreeDialog();
</script>

<template>
  <PublicationBadge :state="state" @open="openTreeDialog('publish', pageId)" />
</template>
