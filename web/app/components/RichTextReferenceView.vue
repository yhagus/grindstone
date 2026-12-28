<script setup lang="ts">
import { NodeViewWrapper, nodeViewProps } from "@tiptap/vue-3";

/** `<RichTextReference>` inside the editor, where a node of the document says what it refers to. */
const props = defineProps(nodeViewProps);

const isMention = computed(() => props.node.type.name === "mention");
const id = computed(() =>
  String(isMention.value ? props.node.attrs.userId : props.node.attrs.attachmentId),
);
</script>

<template>
  <NodeViewWrapper as="span" :class="{ 'rich-text-selected': selected }">
    <RichTextReference :id="id" :kind="isMention ? 'mention' : 'attachment'" />
  </NodeViewWrapper>
</template>
