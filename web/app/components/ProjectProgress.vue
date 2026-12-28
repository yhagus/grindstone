<script setup lang="ts">
import { estimationMessages } from "~/messages/estimation";

/** A section that says how far the work items of a project are. */
const props = defineProps<{ workspaceId: string; projectId: string }>();

const messages = useMessages(estimationMessages);
const titleId = useId();
const { progress, failure, reload } = useProjectProgress(props.workspaceId, props.projectId);

onScopeDispose(onTabReturn(() => void reload()));
// The dialog for a new work item opens over this page too.
watch(useCreatedWorkItem(), (item) => {
  if (item?.projectId === props.projectId) void reload();
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.progress.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.progress.detail }}</p>
    </div>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!progress" role="status" class="text-sm text-muted-foreground">
      {{ messages.progress.loading }}
    </p>
    <ItemProgressSummary v-else :progress="progress" />
  </section>
</template>
