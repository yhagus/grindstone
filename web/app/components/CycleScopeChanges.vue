<script setup lang="ts">
import { cycleReportMessages } from "~/messages/cycleReports";
import { estimationMessages } from "~/messages/estimation";

/** Says which work items came to a cycle and left it after its start. */
const props = defineProps<{
  scope: CycleScope;
  /** What the estimates are in. Absent when there are none to show. */
  unit: NonNullable<ItemProgress["estimates"]>["unit"];
  workspaceSlug: string;
  /** Whether this shows how it was at the closure. */
  isRecorded: boolean;
}>();

const { locale } = useLocale();
const messages = useMessages(cycleReportMessages);
const estimationTexts = useMessages(estimationMessages);
const id = useId();

function describeEstimate(sum: string | undefined): string | undefined {
  if (sum === undefined) return undefined;
  const unit = estimationTexts.value.progress.estimated[props.unit ?? "none"];
  return messages.value.estimate(unit, formatAmount(locale.value, sum));
}

const sums = computed(() => {
  const { initialCount, initialEstimate, added, removed } = props.scope;
  const texts = messages.value.scope;
  return [
    { name: texts.initial, count: initialCount, estimate: describeEstimate(initialEstimate) },
    { name: texts.added, count: added.count, estimate: describeEstimate(added.estimate) },
    { name: texts.removed, count: removed.count, estimate: describeEstimate(removed.estimate) },
  ];
});
const changes = computed(() => {
  const { added, removed } = props.scope;
  const texts = messages.value.scope;
  return [
    { key: "added", name: texts.added, none: texts.noneAdded, ...added },
    { key: "removed", name: texts.removed, none: texts.noneRemoved, ...removed },
  ];
});
</script>

<template>
  <section :aria-labelledby="id" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="id" class="text-xl font-semibold">{{ messages.scope.title }}</h2>
      <p class="max-w-3xl text-sm text-muted-foreground">
        {{ isRecorded ? messages.scope.recordedDetail : messages.scope.detail }}
        {{ messages.scope.both }}
        <template v-if="scope.initialEstimate !== undefined">
          {{ messages.scope.withCancelled }}
        </template>
      </p>
    </div>
    <dl class="flex flex-wrap gap-x-10 gap-y-3 text-sm">
      <div v-for="{ name, count, estimate } in sums" :key="name" class="space-y-1">
        <dt class="text-muted-foreground">{{ name }}</dt>
        <dd class="text-base font-semibold tabular-nums">{{ messages.items(count) }}</dd>
        <dd v-if="estimate" class="text-muted-foreground tabular-nums">{{ estimate }}</dd>
      </div>
    </dl>
    <div class="grid max-w-3xl gap-x-10 gap-y-5 text-sm sm:grid-cols-2">
      <div v-for="{ key, name, none, count, items } in changes" :key="key" class="space-y-2">
        <h3 :id="`${id}-${key}`" class="font-medium">{{ name }}</h3>
        <p v-if="count === 0" class="text-muted-foreground">{{ none }}</p>
        <ul v-else :aria-labelledby="`${id}-${key}`" class="space-y-2">
          <li v-for="item in items" :key="item.id">
            <!-- Nobody can open a work item in the Trash. -->
            <template v-if="item.isTrashed">
              <span class="wrap-anywhere">{{ nameWorkItem(item) }}</span>
              <span class="text-muted-foreground"> · {{ messages.results.isTrashed }}</span>
            </template>
            <NuxtLink
              v-else
              :to="toWorkItemPath(workspaceSlug, item.key)"
              class="inline-flex touch-target items-center rounded-sm wrap-anywhere underline-offset-4 hover:underline"
            >
              {{ nameWorkItem(item) }}
            </NuxtLink>
          </li>
          <li v-if="count > items.length" class="text-muted-foreground">
            {{ messages.scope.more(count - items.length) }}
          </li>
        </ul>
      </div>
    </div>
  </section>
</template>
