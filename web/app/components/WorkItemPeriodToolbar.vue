<script setup lang="ts" generic="Scale extends string">
import { ChevronLeft, ChevronRight } from "@lucide/vue";

/** Says which days a layout over time is about, and leads to others. */
defineProps<{
  /** Names the days, such as "March 2026". */
  title: string;
  texts: {
    today: string;
    previous: Record<Scale, string>;
    next: Record<Scale, string>;
    scale: { label: string; options: Record<Scale, string> };
  };
}>();
const scale = defineModel<Scale>("scale", { required: true });
const emit = defineEmits<{ step: [step: -1 | 1]; today: [] }>();
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <Button type="button" variant="outline" class="touch-target" @click="emit('today')">
      {{ texts.today }}
    </Button>
    <div class="flex">
      <Button
        type="button"
        variant="ghost"
        size="icon"
        class="touch-target"
        :aria-label="texts.previous[scale]"
        :title="texts.previous[scale]"
        @click="emit('step', -1)"
      >
        <ChevronLeft aria-hidden="true" />
      </Button>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        class="touch-target"
        :aria-label="texts.next[scale]"
        :title="texts.next[scale]"
        @click="emit('step', 1)"
      >
        <ChevronRight aria-hidden="true" />
      </Button>
    </div>
    <h3 aria-live="polite" class="mr-auto text-base font-semibold">{{ title }}</h3>
    <ChoiceGroup v-model="scale" compact :name="texts.scale.label" :options="texts.scale.options" />
  </div>
</template>
