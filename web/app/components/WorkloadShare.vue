<script setup lang="ts">
import { cycleReportMessages } from "~/messages/cycleReports";
import { estimationMessages } from "~/messages/estimation";
import { statusCategoryMessages } from "~/messages/statusCategories";

/** The work of one person in a cycle: a bar to compare with those of the others, and the same in words. */
const props = defineProps<{
  name: string;
  progress: ItemProgress;
  /** The number of work items, without cancelled ones, for which the bar has its full length. */
  most: number;
}>();

const { locale } = useLocale();
const messages = useMessages(cycleReportMessages);
const estimationTexts = useMessages(estimationMessages);
const categoryTexts = useMessages(statusCategoryMessages);

const counts = computed(() => countByEffect(props.progress).filter(({ count }) => count > 0));
const barWidth = computed(() => `${(countWantedItems(props.progress) / props.most) * 100}%`);

const estimates = computed(() => {
  const { estimates: known } = props.progress;
  if (!known) return [];
  const { unit = "none", total, completed, unestimatedCount } = known;
  const texts = estimationTexts.value.progress;
  const { estimate } = messages.value;
  // A sum of zero says nothing when there is no estimate to add up.
  const hasSum =
    total !== undefined && completed !== undefined && (Number(total) > 0 || unestimatedCount === 0);
  return [
    ...(hasSum
      ? [
          estimate(
            texts.estimated[unit],
            texts.completedOf(
              formatAmount(locale.value, completed),
              formatAmount(locale.value, total),
            ),
          ),
        ]
      : []),
    ...(unestimatedCount > 0 ? [estimate(texts.unestimated, String(unestimatedCount))] : []),
  ];
});
</script>

<template>
  <div class="space-y-2">
    <p class="flex flex-wrap items-baseline justify-between gap-x-4">
      <span class="min-w-0 font-medium wrap-anywhere">{{ name }}</span>
      <span class="tabular-nums">{{ messages.items(progress.total) }}</span>
    </p>
    <ItemProgressBar v-if="most > 0" :progress="progress" :style="{ width: barWidth }" />
    <ul class="flex flex-wrap gap-x-4 gap-y-1 text-muted-foreground">
      <li v-for="{ effect, count, color } in counts" :key="effect" class="flex items-center gap-1">
        <component
          :is="EFFECT_ICONS[effect]"
          aria-hidden="true"
          class="size-4 shrink-0"
          :class="color"
        />
        {{ messages.effectCount(categoryTexts.effects[effect], count) }}
      </li>
    </ul>
    <p v-if="estimates.length > 0" class="text-muted-foreground">{{ estimates.join(" · ") }}</p>
  </div>
</template>
