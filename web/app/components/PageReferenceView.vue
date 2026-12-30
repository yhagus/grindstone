<script setup lang="ts">
import { FileText, SquareCheck } from "@lucide/vue";
import { NodeViewWrapper, nodeViewProps } from "@tiptap/vue-3";

import { NuxtLink } from "#components";
import { pageContentMessages } from "~/messages/pageContent";

/** A person, page or work item in the text of a page. Its name comes from the API, for this reader and now. */
const props = defineProps(nodeViewProps);

const messages = useMessages(pageContentMessages);
const { findReference, workspaceSlug } = usePageResources();

const reference = computed((): (Partial<PageReference> & { id: string }) | undefined => {
  const named = readReference(props.node);
  return named && (findReference(named) ?? named);
});
const label = computed(() => describePageReference(reference.value, messages.value.references));
/** Where the name leads. A person has no page. */
const path = computed(() => {
  if (!workspaceSlug || !reference.value?.available) return undefined;
  const { kind, id, key } = reference.value;
  if (kind === "page") return toNodePath(workspaceSlug, "page", id);
  return kind === "work_item" && key ? toWorkItemPath(workspaceSlug, key) : undefined;
});
const icon = computed(() => {
  if (reference.value?.kind === "page") return FileText;
  return reference.value?.kind === "work_item" ? SquareCheck : undefined;
});
</script>

<template>
  <NodeViewWrapper as="span" :class="{ 'rich-text-selected': selected }">
    <component
      :is="path ? NuxtLink : 'span'"
      :to="path"
      class="rich-text-reference"
      :data-unknown="!reference?.available || undefined"
    >
      <component
        :is="icon"
        v-if="icon"
        aria-hidden="true"
        class="mr-0.5 inline size-3.5 align-[-0.125em]"
      />{{ label }}
    </component>
  </NodeViewWrapper>
</template>
