<script setup lang="ts">
import { CircleAlert, X } from "@lucide/vue";

import { commonMessages } from "~/messages/common";
import { treeMessages } from "~/messages/tree";

/**
 * Says how the last change of the tree ended when no form is open for that. A failure floats over the
 * page. The drawer covers that, so it holds a notice of its own with `isInline`.
 */
const { isInline = false } = defineProps<{ isInline?: boolean }>();

const common = useMessages(commonMessages);
const messages = useMessages(treeMessages);
const { announcement, problem, clearNotice } = useTreeNotice();

// The session has left the dashboard. The next user learns nothing of it.
onScopeDispose(() => {
  if (!isInline) clearNotice();
});

const error = computed(() =>
  problem.value && "error" in problem.value ? problem.value.error : undefined,
);
const {
  name: nameProblem,
  destination: destinationProblem,
  problem: otherProblem,
} = useTreeErrors(error, () => messages.value.notice.changedMeanwhile);

const texts = computed(() => {
  if (!problem.value) return undefined;
  const { notice } = messages.value;
  switch (problem.value.kind) {
    case "favorites-full":
      return { title: notice.favoritesFull, detail: notice.favoritesFullDetail(MOST_FAVORITES) };
    case "project-lost":
      return { title: notice.projectLost(problem.value.name), detail: notice.projectLostDetail };
    default: {
      const { kind, name } = problem.value;
      const title = kind === "not-moved" ? notice.notMoved(name) : notice.notRenamed(name);
      const detail = nameProblem.value ?? destinationProblem.value ?? otherProblem.value;
      return { title, detail };
    }
  }
});
</script>

<template>
  <p role="status" class="sr-only">{{ announcement }}</p>
  <Alert
    v-if="texts"
    variant="destructive"
    class="pr-14"
    :class="
      isInline ? 'relative' : 'fixed top-16 right-4 z-40 w-[calc(100%-2rem)] max-w-sm shadow-md'
    "
  >
    <CircleAlert aria-hidden="true" />
    <AlertTitle class="line-clamp-none wrap-anywhere">{{ texts.title }}</AlertTitle>
    <AlertDescription>{{ texts.detail }}</AlertDescription>
    <Button
      variant="ghost"
      size="icon-sm"
      class="absolute top-2 right-2 touch-target text-foreground"
      :aria-label="common.close"
      @click="clearNotice"
    >
      <X aria-hidden="true" />
    </Button>
  </Alert>
</template>
