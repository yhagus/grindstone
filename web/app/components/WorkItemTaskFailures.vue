<script setup lang="ts">
import { workItemTaskMessages } from "~/messages/workItemTasks";

/** Says for which work items a task did not happen, and why. With `isSingle`, it is about the open one. */
const props = defineProps<{ failures: readonly TaskFailure[]; isSingle: boolean }>();

const messages = useMessages(workItemTaskMessages);
const { describeApiError } = useApiErrorMessages();

const reasons = computed(() =>
  props.failures.map(({ item, error }) => ({ id: item.id, key: item.key, text: explain(error) })),
);

function explain(error: unknown): string {
  if (isRefusal(error, "WORK_ITEM_CHANGED")) return messages.value.changedMeanwhile;
  if (isRefusal(error, "AUTH_FORBIDDEN")) return messages.value.forbidden;
  return describeApiError(error);
}
</script>

<template>
  <div v-if="reasons.length > 0" role="alert" class="space-y-2 text-sm text-destructive">
    <template v-if="isSingle">
      <p v-for="{ id, text } in reasons" :key="id">{{ text }}</p>
    </template>
    <template v-else>
      <p>{{ messages.failed(reasons.length) }}</p>
      <ul class="list-disc space-y-1 pl-5">
        <li v-for="{ id, key, text } in reasons" :key="id" class="wrap-anywhere">
          <span class="font-medium">{{ key }}</span>: {{ text }}
        </li>
      </ul>
      <p>{{ messages.stillChosen }}</p>
    </template>
  </div>
</template>
