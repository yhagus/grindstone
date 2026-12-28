<script setup lang="ts">
import type { components } from "~/generated/api";
import { cycleReportMessages } from "~/messages/cycleReports";

/** The work items of a closed cycle as they were at the closure. Nothing here changes one. */
defineProps<{
  workspaceSlug: string;
  /** The key of the loaded data. */
  name: string;
  load: (page: number) => Promise<components["schemas"]["v1ListCycleResultsResponse"]>;
}>();

const messages = useMessages(cycleReportMessages);
const titleId = useId();
const pages = useTemplateRef("pages");

function describeDetails({ status, estimateLabel, assignees = [] }: CycleResult): string {
  const { results } = messages.value;
  return [
    results.category(status.category),
    estimateLabel && results.estimate(estimateLabel),
    assignees.length > 0 && results.assignees(assignees.map(({ name }) => name).join(", ")),
  ]
    .filter(Boolean)
    .join(" · ");
}

function listMarks(result: CycleResult): string[] {
  const { isAdded, isTransferred, isTrashed } = messages.value.results;
  return [
    ...(result.isAdded ? [isAdded] : []),
    ...(result.isTransferred ? [isTransferred] : []),
    ...(result.isTrashed ? [isTrashed] : []),
  ];
}

defineExpose({
  /** Asks the API again, after a transfer. */
  checkAgain: async () => pages.value?.checkAgain(),
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.results.title }}</h2>
      <p class="max-w-3xl text-sm text-muted-foreground">{{ messages.results.detail }}</p>
    </div>
    <PagedList
      ref="pages"
      :name="name"
      :load="load"
      :empty="messages.results.empty"
      refresh-on-return
    >
      <template #rows="{ items }">
        <ul class="divide-y border-y text-sm">
          <li v-for="result in items" :key="result.id" class="space-y-1 py-3">
            <p class="flex flex-wrap items-baseline gap-x-3">
              <span class="text-xs text-muted-foreground">{{ result.key }}</span>
              <span v-if="result.isTrashed" class="min-w-0 font-medium wrap-anywhere">
                {{ result.title }}
              </span>
              <NuxtLink
                v-else
                :to="toWorkItemPath(workspaceSlug, result.key)"
                class="block touch-target min-w-0 rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
              >
                {{ result.title }}
              </NuxtLink>
            </p>
            <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
              <WorkItemStatus :status="result.status" />
              <span
                v-for="mark in listMarks(result)"
                :key="mark"
                class="rounded-sm bg-secondary px-[6px] py-0.5 text-xs font-medium"
              >
                {{ mark }}
              </span>
              <span class="min-w-0 wrap-anywhere text-muted-foreground">
                {{ describeDetails(result) }}
              </span>
            </div>
          </li>
        </ul>
      </template>
    </PagedList>
  </section>
</template>
