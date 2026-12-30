<script setup lang="ts">
import { analyticsMessages } from "~/messages/analytics";

/** The buttons below each graphic double as its keyboard-accessible legend. */
const props = defineProps<{
  points: { name: string; value: number; display: string }[];
  presentation: ReportPresentation;
  selected: number;
}>();
const emit = defineEmits<{ select: [index: number] }>();
const messages = useMessages(analyticsMessages);
const maximum = computed(() => props.points.reduce((highest, p) => Math.max(highest, p.value), 1));
const coordinates = computed(() =>
  props.points.map(({ value }, index) => ({
    x: props.points.length === 1 ? 160 : 8 + (304 * index) / (props.points.length - 1),
    y: 112 - (104 * value) / maximum.value,
  })),
);
const path = computed(() => coordinates.value.map(({ x, y }) => `${x},${y}`).join(" "));
const colors = [
  "var(--theme-text)",
  "var(--success-text)",
  "var(--warning-text)",
  "var(--foreground)",
  "var(--muted-foreground)",
];
function color(index: number): string | undefined {
  return colors[index % colors.length];
}

const slices = computed(() => {
  const total = props.points.reduce((sum, p) => sum + p.value, 0);
  let offset = 0;
  return props.points.map(({ value }) => {
    const size = total ? (100 * value) / total : 0;
    const slice = { size, offset };
    offset += size;
    return slice;
  });
});
</script>
<template>
  <div v-if="presentation === 'table'" class="max-h-80 overflow-auto">
    <table class="w-full text-left text-sm">
      <thead class="sticky top-0 bg-background text-muted-foreground">
        <tr>
          <th scope="col" class="px-2 py-2 font-medium">{{ messages.group }}</th>
          <th class="px-2 py-2 text-right font-medium" scope="col">{{ messages.result }}</th>
        </tr>
      </thead>
      <tbody class="divide-y">
        <tr
          v-for="(entry, index) in points"
          :key="index"
          :class="{ 'bg-muted': selected === index }"
        >
          <td>
            <button
              type="button"
              class="touch-target w-full rounded-md px-2 py-2 text-left wrap-anywhere hover:underline focus-visible:outline-2"
              :aria-pressed="selected === index"
              @click="emit('select', index)"
            >
              {{ entry.name }}
            </button>
          </td>
          <td class="px-2 text-right font-medium tabular-nums">{{ entry.display }}</td>
        </tr>
      </tbody>
    </table>
  </div>
  <template v-else>
    <svg
      v-if="presentation === 'line' && points.length"
      role="img"
      :aria-label="messages.formats.line"
      viewBox="0 0 320 120"
      class="max-h-44 w-full text-theme-text"
    >
      <path d="M8 8H312 M8 60H312 M8 112H312" fill="none" stroke="var(--border)" />
      <polyline
        :points="path"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linejoin="round"
      />
      <circle
        v-for="(p, i) in coordinates"
        :key="i"
        :cx="p.x"
        :cy="p.y"
        :r="selected === i ? 4 : 2"
        fill="currentColor"
        stroke="var(--background)"
      >
        <title>{{ points[i]?.name }} · {{ points[i]?.display }}</title>
      </circle>
    </svg>
    <svg
      v-if="presentation === 'pie' && points.length"
      role="img"
      :aria-label="messages.formats.pie"
      viewBox="0 0 100 100"
      class="mx-auto size-36"
    >
      <circle cx="50" cy="50" r="50" fill="var(--muted)" />
      <circle
        v-for="(slice, index) in slices"
        :key="index"
        cx="50"
        cy="50"
        r="25"
        pathLength="100"
        fill="none"
        :stroke="color(index)"
        stroke-width="50"
        :stroke-dasharray="`${slice.size} ${100 - slice.size}`"
        :stroke-dashoffset="-slice.offset"
        transform="rotate(-90 50 50)"
      >
        <title>{{ points[index]?.name }} · {{ points[index]?.display }}</title>
      </circle>
    </svg>
    <div class="max-h-80 space-y-1 overflow-auto p-1">
      <button
        v-for="(entry, index) in points"
        :key="index"
        type="button"
        class="grid touch-target w-full items-center gap-3 rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted focus-visible:outline-2 aria-pressed:bg-muted"
        :class="
          presentation === 'bar'
            ? 'grid-cols-[minmax(0,2fr)_minmax(0,3fr)_auto]'
            : 'grid-cols-[minmax(0,1fr)_auto]'
        "
        :aria-pressed="selected === index"
        @click="emit('select', index)"
      >
        <span class="flex items-center gap-2 wrap-anywhere">
          <span
            v-if="presentation === 'pie'"
            aria-hidden="true"
            class="size-2.5 shrink-0 rounded-full"
            :style="{ background: color(index) }"
          />
          <span
            v-else-if="presentation === 'line'"
            aria-hidden="true"
            class="text-xs text-muted-foreground tabular-nums"
            >{{ index + 1 }}</span
          >
          {{ entry.name }}
        </span>
        <span v-if="presentation === 'bar'" aria-hidden="true" class="h-2 rounded-full bg-muted">
          <span
            class="block h-full rounded-full bg-foreground"
            :style="{ width: `${(100 * entry.value) / maximum}%` }"
          />
        </span>
        <span class="font-medium tabular-nums">{{ entry.display }}</span>
      </button>
    </div>
  </template>
</template>
