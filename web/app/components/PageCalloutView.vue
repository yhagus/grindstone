<script setup lang="ts">
import { CircleAlert, CircleCheck, Info, TriangleAlert } from "@lucide/vue";
import { NodeViewContent, NodeViewWrapper, nodeViewProps } from "@tiptap/vue-3";
import type { Component } from "vue";

import { pageContentMessages } from "~/messages/pageContent";

/** Blocks that stand out from the text of a page. Its kind shows as a word and an icon, not only as a color. */
const props = defineProps(nodeViewProps);

const ICONS: Record<CalloutKind, Component> = {
  info: Info,
  success: CircleCheck,
  warning: TriangleAlert,
  danger: CircleAlert,
};

const messages = useMessages(pageContentMessages);
const kind = computed(() =>
  isCalloutKind(props.node.attrs.kind) ? props.node.attrs.kind : "info",
);
</script>

<template>
  <NodeViewWrapper role="note" :aria-label="messages.callouts[kind]" :data-callout="kind">
    <p contenteditable="false" class="page-callout-kind">
      <component :is="ICONS[kind]" aria-hidden="true" />{{ messages.callouts[kind] }}
    </p>
    <NodeViewContent class="page-callout-text" />
  </NodeViewWrapper>
</template>
