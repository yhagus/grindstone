<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** The comment, page or intake request that the work item came from, as far as the user may see it now. */
const props = defineProps<{ workspaceSlug: string; item: WorkItem }>();

const messages = useMessages(workItemMessages);
const toItemLink = useWorkItemLink(props.workspaceSlug);

const origin = computed(() => {
  const { sourceComment, sourcePage, sourceRequest } = props.item;
  const { fromComment, fromPageComment, fromPage, fromRequest } = messages.value.details;
  if (sourceComment) {
    const { id, itemKey: key, itemTitle: title } = sourceComment;
    return { label: fromComment, name: nameWorkItem({ key, title }), to: toItemLink(key, id) };
  }
  if (sourceRequest) {
    const to = toIntakeRequestPath(props.workspaceSlug, sourceRequest);
    return { label: fromRequest, name: sourceRequest.title, to };
  }
  if (!sourcePage) return undefined;
  const { id, title, comment, passage } = sourcePage;
  return {
    label: comment ? fromPageComment : fromPage,
    name: title,
    quote: passage?.quote,
    to: {
      path: toNodePath(props.workspaceSlug, "page", id),
      query: { comment: comment?.id, passage: passage?.id },
    },
  };
});
</script>

<template>
  <div v-if="origin" class="space-y-1 text-sm wrap-anywhere text-muted-foreground">
    <p>
      {{ origin.label }}
      <NuxtLink
        :to="origin.to"
        class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
      >
        {{ origin.name }}
      </NuxtLink>
    </p>
    <blockquote v-if="origin.quote" class="line-clamp-3 border-l-2 pl-3">
      {{ origin.quote }}
    </blockquote>
  </div>
</template>
