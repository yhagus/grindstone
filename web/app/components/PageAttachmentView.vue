<script setup lang="ts">
import { FileX, Paperclip } from "@lucide/vue";
import { NodeViewWrapper, nodeViewProps } from "@tiptap/vue-3";

import { pageContentMessages } from "~/messages/pageContent";

/** An image, a video or another file in the text of a page, as far as the reader may see it. */
const props = defineProps(nodeViewProps);

const messages = useMessages(pageContentMessages);
const { findReference, download } = usePageResources();
const { formatSize } = useFileSizes();

const id = computed(() => String(props.node.attrs.attachmentId));
const file = computed(() => findReference({ kind: "attachment", id: id.value }));
const medium = computed(() => {
  const { name } = props.node.type;
  return name === "image" || name === "video" ? name : undefined;
});
const alternative = computed(() => {
  const { alt } = props.node.attrs;
  return typeof alt === "string" ? alt : undefined;
});
const width = computed(() => {
  const { width: pixels } = props.node.attrs;
  return typeof pixels === "number" ? pixels : undefined;
});

const hasFailed = ref(false);
async function handleDownload(): Promise<void> {
  hasFailed.value = false;
  try {
    await download(id.value);
  } catch {
    hasFailed.value = true;
  }
}
</script>

<template>
  <NodeViewWrapper data-drag-handle>
    <p v-if="!file" class="page-file text-muted-foreground">{{ messages.files.loading }}</p>
    <p v-else-if="!file.available" class="page-file text-muted-foreground">
      <FileX aria-hidden="true" class="size-4 shrink-0" />{{ messages.files.unavailable }}
    </p>
    <PageMedium
      v-else-if="medium"
      :key="id"
      :medium="medium"
      :attachment-id="id"
      :label="alternative ?? file.name ?? messages.files[medium]"
      :width="width"
    />
    <template v-else>
      <button type="button" class="page-file touch-target hover:bg-accent" @click="handleDownload">
        <Paperclip aria-hidden="true" class="size-4 shrink-0" />
        <span class="min-w-0 font-medium wrap-anywhere underline underline-offset-2">{{
          file.name
        }}</span>
        <span v-if="file.sizeBytes !== undefined" class="shrink-0 text-muted-foreground">{{
          formatSize(file.sizeBytes)
        }}</span>
      </button>
      <p v-if="hasFailed" role="alert" class="text-destructive">
        {{ messages.files.downloadFailed }}
      </p>
    </template>
  </NodeViewWrapper>
</template>
