<script setup lang="ts">
import { NodeViewContent, NodeViewWrapper, nodeViewProps } from "@tiptap/vue-3";
import { watchDebounced } from "@vueuse/core";

import { pageContentMessages } from "~/messages/pageContent";

/**
 * A diagram on a page, drawn from its source. Whoever may edit sees the source above the picture. For everybody
 * else it is behind a button, or in the place of a picture that cannot be drawn.
 */
const props = defineProps(nodeViewProps);

const messages = useMessages(pageContentMessages);
const { canEdit } = usePageResources();
const isDark = useIsDark();
const frame = useTemplateRef<HTMLElement>("frame");
const isNear = useNearView(frame);

const source = computed(() => props.node.textContent);
const drawing = shallowRef<DrawnDiagram>();
/** What Mermaid says about the source. It says that in English only. */
const problem = ref<string>();
const isSourceWanted = ref(false);
const isSourceShown = computed(
  () => canEdit.value || isSourceWanted.value || problem.value !== undefined,
);

/** Drawing takes a moment, so it waits until the typing pauses. */
const TYPING_PAUSE_MS = 300;
let lastDrawing = 0;

async function draw(): Promise<void> {
  lastDrawing += 1;
  const own = lastDrawing;
  let next: DrawnDiagram | undefined;
  let refusal: string | undefined;
  if (source.value.trim()) {
    try {
      next = await drawDiagram(source.value, isDark.value);
    } catch (error) {
      refusal = error instanceof Error ? error.message : "";
    }
  }
  // Another source came while this one was on its way.
  if (own !== lastDrawing) return;
  drawing.value = next;
  problem.value = refusal;
}
watch([isNear, isDark], () => {
  if (isNear.value) void draw();
});
watchDebounced(
  source,
  () => {
    if (isNear.value) void draw();
  },
  { debounce: TYPING_PAUSE_MS },
);
</script>

<template>
  <NodeViewWrapper>
    <div ref="frame" class="space-y-2">
      <!-- The editor needs the source in the document also while nobody sees it. -->
      <pre v-show="isSourceShown" spellcheck="false"><NodeViewContent as="code" /></pre>
      <div contenteditable="false" class="space-y-2">
        <img
          v-if="drawing"
          :src="drawing.address"
          :width="drawing.width"
          :height="drawing.height"
          :alt="messages.diagram.picture"
          draggable="false"
          class="mx-auto h-auto max-w-full"
        />
        <template v-else-if="problem !== undefined">
          <p class="text-destructive">{{ messages.diagram.failed }}</p>
          <p
            v-if="problem"
            lang="en"
            class="font-mono text-xs whitespace-pre-wrap text-muted-foreground"
          >
            {{ problem }}
          </p>
        </template>
        <p v-else class="text-muted-foreground">
          {{ source.trim() ? messages.diagram.drawing : messages.diagram.empty }}
        </p>
        <Button
          v-if="!canEdit && problem === undefined"
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-expanded="isSourceWanted"
          @click="isSourceWanted = !isSourceWanted"
        >
          {{ isSourceWanted ? messages.diagram.hideSource : messages.diagram.showSource }}
        </Button>
      </div>
    </div>
  </NodeViewWrapper>
</template>
