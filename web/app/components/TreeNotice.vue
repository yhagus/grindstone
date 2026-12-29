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
const { reload } = useWorkspaceTree();

const error = computed(() =>
  problem.value && "error" in problem.value ? problem.value.error : undefined,
);
const {
  name: nameProblem,
  destination: destinationProblem,
  problem: otherProblem,
} = useTreeErrors(
  error,
  () => messages.value.notice.changedMeanwhile,
  () => problem.value?.kind === "not-moved",
);
const explanation = computed(
  () => nameProblem.value ?? destinationProblem.value ?? otherProblem.value,
);

const texts = computed(() => {
  if (!problem.value) return undefined;
  const { notice } = messages.value;
  switch (problem.value.kind) {
    case "favorites-full":
      return { title: notice.favoritesFull, detail: notice.favoritesFullDetail(MOST_FAVORITES) };
    case "pins-refused":
      return { title: notice.pinsRefused, detail: notice.pinsRefusedDetail };
    case "not-sent":
      return {
        title: notice.notSent,
        detail: notice.notSentDetail(problem.value.names.join(", ")),
      };
    case "project-lost":
      return { title: notice.projectLost(problem.value.name), detail: notice.projectLostDetail };
    case "not-refreshed":
      return { title: notice.notRefreshed, detail: notice.notRefreshedDetail };
    case "not-renamed":
      return { title: notice.notRenamed(problem.value.name), detail: explanation.value };
    case "not-moved": {
      const { name, dropped } = problem.value;
      const reason = explanation.value ?? notice.changedMeanwhile;
      const others = dropped.length > 0 ? ` ${notice.droppedMoves(dropped.join(", "))}` : "";
      return { title: notice.notMoved(name), detail: reason + others };
    }
  }
});
</script>

<template>
  <p role="status" class="sr-only">{{ announcement }}</p>
  <Teleport v-if="texts" to="#notices" :disabled="isInline">
    <Alert
      variant="destructive"
      class="pr-14"
      :class="isInline ? 'relative' : 'border-0 shadow-menu'"
    >
      <CircleAlert aria-hidden="true" />
      <AlertTitle class="line-clamp-none wrap-anywhere">{{ texts.title }}</AlertTitle>
      <AlertDescription class="space-y-2">
        <p>{{ texts.detail }}</p>
        <Button
          v-if="problem?.kind === 'not-refreshed'"
          variant="outline"
          size="sm"
          class="touch-target text-foreground"
          @click="reload"
        >
          {{ common.tryAgain }}
        </Button>
      </AlertDescription>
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
  </Teleport>
</template>
