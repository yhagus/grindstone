<script setup lang="ts">
import { ChevronsLeft, ChevronsRight } from "@lucide/vue";

import { navigationMessages } from "~/messages/navigation";

/**
 * The saved width includes the rail and gap. Drag the edge with a mouse or finger, or use the
 * arrow keys. The buttons at the bottom do the same with single presses.
 */
const props = defineProps<{ id: string; width: number }>();
const emit = defineEmits<{ resize: [width: number] }>();
defineSlots<{ default(): unknown }>();

const messages = useMessages(navigationMessages);
const { least, most, step } = SIDEBAR_WIDTH;

/** Where the pointer and the edge were when the drag began. */
const drag = shallowRef<{ pointerX: number; width: number }>();

function startDrag(event: PointerEvent): void {
  if (event.button !== 0 || !(event.currentTarget instanceof Element)) return;
  // The edge keeps receiving the pointer when it moves faster than the sidebar follows.
  event.currentTarget.setPointerCapture(event.pointerId);
  drag.value = { pointerX: event.clientX, width: props.width };
}

function continueDrag({ clientX }: PointerEvent): void {
  if (drag.value) emit("resize", drag.value.width + clientX - drag.value.pointerX);
}

function endDrag(): void {
  drag.value = undefined;
}

function handleKey(event: KeyboardEvent): void {
  const widths: Partial<Record<string, number>> = {
    ArrowLeft: props.width - step,
    ArrowRight: props.width + step,
    Home: least,
    End: most,
  };
  const width = widths[event.key];
  if (width === undefined) return;
  event.preventDefault();
  emit("resize", width);
}
</script>

<template>
  <div
    :id="id"
    class="sticky top-(--bar-height) hidden h-[calc(100dvh-var(--bar-height)-6px)] shrink-0 flex-col rounded-l-xl border-r bg-sidebar md:flex"
    :style="{ width: `calc(${width}px - 60px)` }"
  >
    <div class="min-h-0 flex-1 overflow-y-auto p-2"><slot /></div>

    <div class="flex gap-1 border-t p-2">
      <Button
        variant="ghost"
        size="icon-sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-label="messages.narrower"
        :aria-disabled="width <= least"
        @click="emit('resize', width - step)"
      >
        <ChevronsLeft aria-hidden="true" />
      </Button>
      <Button
        variant="ghost"
        size="icon-sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-label="messages.wider"
        :aria-disabled="width >= most"
        @click="emit('resize', width + step)"
      >
        <ChevronsRight aria-hidden="true" />
      </Button>
    </div>

    <div
      role="separator"
      tabindex="0"
      aria-orientation="vertical"
      :aria-label="messages.width"
      :aria-controls="id"
      :aria-valuenow="width"
      :aria-valuemin="least"
      :aria-valuemax="most"
      class="absolute inset-y-0 -right-1.5 z-10 w-3 cursor-col-resize touch-none select-none after:absolute after:inset-y-0 after:left-1/2 after:w-0.5 after:-translate-x-1/2 hover:after:bg-primary pointer-coarse:-right-3 pointer-coarse:w-6"
      :class="{ 'after:bg-primary': drag }"
      @pointerdown="startDrag"
      @pointermove="continueDrag"
      @pointerup="endDrag"
      @pointercancel="endDrag"
      @keydown="handleKey"
    />
  </div>
</template>
