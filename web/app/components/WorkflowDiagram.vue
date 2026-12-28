<script setup lang="ts">
import { statusCategoryMessages } from "~/messages/statusCategories";
import { transitionMessages } from "~/messages/transitions";

/**
 * Draws the statuses and transitions of a workflow. With `canDraw`, the user drags from one status to
 * another to add a transition. Everything here is also in the list and the form beside it, so readers of
 * screens skip the drawing. It scrolls within its own frame.
 */
const props = defineProps<{
  statuses: readonly WorkflowStatus[];
  transitions: readonly NamedTransition[];
  selectedId: string | undefined;
  canDraw: boolean;
}>();
const emit = defineEmits<{ select: [transitionId: string]; draw: [ends: TransitionEnds] }>();

/** As much of a name as fits into a box. The whole one is in the tooltip. */
const MOST_NAME_LETTERS = 20;

const messages = useMessages(transitionMessages);
const categoryMessages = useMessages(statusCategoryMessages);
const frame = useTemplateRef("frame");
const drawing = useTemplateRef("drawing");

const layout = computed(() => layOutWorkflow(props.statuses, props.transitions));
const size = computed(() => ({
  width: `${layout.value.width / DIAGRAM_UNITS_PER_REM}rem`,
  height: `${layout.value.height / DIAGRAM_UNITS_PER_REM}rem`,
}));
const selected = computed(() => props.transitions.find(({ id }) => id === props.selectedId));

const { fromId, toId, pointer, startDrag, handleTouchMove } = useTransitionDrag(
  drawing,
  frame,
  (ends) => emit("draw", ends),
);
/** Where the line starts that the user is drawing. */
const lineStart = computed(() => {
  const box = layout.value.boxes.find(({ status }) => status.id === fromId.value);
  return box && { x: box.x + STATUS_BOX.width / 2, y: box.y + STATUS_BOX.height / 2 };
});

function handlePress(event: PointerEvent, statusId: string, isHandle: boolean): void {
  if (props.canDraw) startDrag(event, statusId, isHandle);
}

function isHighlighted(statusId: string): boolean {
  if (fromId.value) return statusId === fromId.value || statusId === toId.value;
  return statusId === selected.value?.from.id || statusId === selected.value?.to.id;
}

function shorten(name: string): string {
  const letters = Array.from(name);
  return letters.length > MOST_NAME_LETTERS
    ? `${letters.slice(0, MOST_NAME_LETTERS - 1).join("")}…`
    : name;
}

watch(
  () => props.selectedId,
  async (transitionId) => {
    if (!transitionId) return;
    await nextTick();
    const arc = drawing.value?.querySelector(`[data-transition="${transitionId}"]`);
    if (frame.value && arc) revealInFrame(frame.value, arc);
  },
);
</script>

<template>
  <!-- Focusable, so that the keyboard can scroll it. -->
  <div
    ref="frame"
    role="region"
    tabindex="0"
    :aria-label="messages.drawing.label"
    class="max-h-[70dvh] w-full overflow-auto rounded-md border"
  >
    <svg
      ref="drawing"
      aria-hidden="true"
      class="mx-auto block max-w-none select-none"
      :style="size"
      :viewBox="`0 0 ${layout.width} ${layout.height}`"
      @touchmove="handleTouchMove"
    >
      <g
        v-for="arc in layout.arcs"
        :key="arc.id"
        :data-transition="arc.id"
        class="cursor-pointer hover:text-foreground"
        :class="arc.id === selectedId ? 'text-theme-text' : 'text-muted-foreground'"
        @click="emit('select', arc.id)"
      >
        <title>{{ arc.name }}</title>
        <!-- Wide enough to hit with a finger. -->
        <path :d="arc.line" fill="none" stroke="transparent" stroke-width="20" />
        <path
          :d="arc.line"
          fill="none"
          stroke="currentColor"
          :stroke-width="arc.id === selectedId ? 4 : 1.5"
        />
        <polygon :points="arc.arrowhead" fill="currentColor" />
      </g>

      <g
        v-for="{ status, x, y } in layout.boxes"
        :key="status.id"
        :data-status="status.id"
        :transform="`translate(${x} ${y})`"
        :class="{ 'cursor-crosshair': canDraw }"
        @pointerdown="handlePress($event, status.id, false)"
      >
        <title>{{ status.name }}</title>
        <rect
          :width="STATUS_BOX.width"
          :height="STATUS_BOX.height"
          rx="6"
          class="fill-card"
          :class="isHighlighted(status.id) ? 'stroke-primary' : 'stroke-input'"
          :stroke-width="isHighlighted(status.id) ? 3 : 1"
        />
        <circle cx="18" cy="21" r="6" :fill="status.color" class="stroke-foreground/30" />
        <text x="32" y="26" font-size="14" font-weight="500" class="fill-foreground">
          {{ shorten(status.name) }}
        </text>
        <text x="32" y="44" font-size="12" class="fill-muted-foreground">
          {{ categoryMessages.effects[status.effect] }}
        </text>
        <!-- A finger that starts here draws instead of scrolling. -->
        <g
          v-if="canDraw"
          class="touch-none"
          :transform="`translate(${STATUS_BOX.width - 44} ${(STATUS_BOX.height - 44) / 2})`"
          @pointerdown.stop="handlePress($event, status.id, true)"
        >
          <rect width="44" height="44" fill="transparent" />
          <circle
            cx="26"
            cy="22"
            r="7"
            class="fill-background stroke-foreground"
            stroke-width="2"
          />
        </g>
      </g>

      <line
        v-if="lineStart"
        :x1="lineStart.x"
        :y1="lineStart.y"
        :x2="pointer.x"
        :y2="pointer.y"
        class="pointer-events-none stroke-primary"
        stroke-width="3"
        stroke-dasharray="6 4"
      />
    </svg>
  </div>
</template>
