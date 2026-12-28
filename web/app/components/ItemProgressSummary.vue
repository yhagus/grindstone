<script setup lang="ts">
import { estimationMessages } from "~/messages/estimation";
import { statusCategoryMessages } from "~/messages/statusCategories";

/** How far a set of work items is, such as those of a project: their numbers and the sum of their estimates. */
const props = defineProps<{ progress: ItemProgress }>();

const { locale } = useLocale();
const messages = useMessages(estimationMessages);
const categoryTexts = useMessages(statusCategoryMessages);

const counts = computed(() => {
  const { completed, inProgress, notStarted, cancelled } = props.progress;
  return [
    { effect: "completed", count: completed, color: "text-success" },
    { effect: "in_progress", count: inProgress, color: "text-theme-text" },
    { effect: "not_started", count: notStarted, color: "text-muted-foreground" },
    { effect: "cancelled", count: cancelled, color: "text-muted-foreground" },
  ] as const;
});
/** The work that people still count on. The bar shows its parts, and the numbers below say the same. */
const wanted = computed(() => props.progress.total - props.progress.cancelled);

const estimates = computed(() => {
  const { estimates: known } = props.progress;
  if (!known) return undefined;
  const { unit = "none", total, completed, unestimatedCount } = known;
  const texts = messages.value.progress;
  const sum =
    total === undefined || completed === undefined
      ? undefined
      : {
          name: texts.estimated[unit],
          text: texts.completedOf(
            formatAmount(locale.value, completed),
            formatAmount(locale.value, total),
          ),
        };
  return { sum, unestimatedCount };
});

function toShare(count: number): string {
  return `${(count / wanted.value) * 100}%`;
}
</script>

<template>
  <p v-if="progress.total === 0" class="text-sm text-muted-foreground">
    {{ messages.progress.empty }}
  </p>
  <div v-else class="max-w-xl space-y-4 text-sm">
    <div
      v-if="wanted > 0"
      aria-hidden="true"
      class="flex h-2 gap-0.5 overflow-hidden rounded-full bg-pressed"
    >
      <span
        v-if="progress.completed > 0"
        class="bg-success"
        :style="{ width: toShare(progress.completed) }"
      />
      <span
        v-if="progress.inProgress > 0"
        class="bg-theme"
        :style="{ width: toShare(progress.inProgress) }"
      />
    </div>
    <dl class="grid grid-cols-2 gap-x-10 gap-y-3 sm:flex">
      <div v-for="{ effect, count, color } in counts" :key="effect" class="space-y-1">
        <dt class="flex items-center gap-1.5 text-muted-foreground">
          <component
            :is="EFFECT_ICONS[effect]"
            aria-hidden="true"
            class="size-4 shrink-0"
            :class="color"
          />
          {{ categoryTexts.effects[effect] }}
        </dt>
        <dd class="text-base font-semibold tabular-nums">{{ count }}</dd>
      </div>
    </dl>
    <template v-if="estimates">
      <dl class="grid gap-x-6 gap-y-3 border-t pt-4 sm:grid-cols-2">
        <div v-if="estimates.sum" class="space-y-1">
          <dt class="text-muted-foreground">{{ estimates.sum.name }}</dt>
          <dd class="font-semibold tabular-nums">{{ estimates.sum.text }}</dd>
        </div>
        <div class="space-y-1">
          <dt class="text-muted-foreground">{{ messages.progress.unestimated }}</dt>
          <dd class="font-semibold tabular-nums">{{ estimates.unestimatedCount }}</dd>
        </div>
      </dl>
      <p v-if="!estimates.sum" class="text-muted-foreground">{{ messages.progress.withoutSum }}</p>
      <p v-if="progress.cancelled > 0" class="text-muted-foreground">
        {{ messages.progress.withoutCancelled }}
      </p>
    </template>
  </div>
</template>
