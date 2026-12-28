<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { RefusedReschedule } from "~/composables/useWorkItemReschedule";
import { workItemMessages } from "~/messages/workItems";
import { workItemScheduleMessages } from "~/messages/workItemSchedule";

/**
 * Says what came of the last changes of dates: every one that was refused, with the reason and what the user
 * wanted, and for screen readers the one that was saved. It stays in sight while the user scrolls. The element
 * of a refused work item names `toRefusalId()` in `aria-describedby`.
 */
const props = defineProps<{
  refusals: ReadonlyMap<string, RefusedReschedule>;
  saved: WorkItem | undefined;
}>();
const emit = defineEmits<{
  retry: [refused: RefusedReschedule];
  dismiss: [refused: RefusedReschedule];
}>();

const messages = useMessages(workItemScheduleMessages);
const itemTexts = useMessages(workItemMessages);
const { describeApiError } = useApiErrorMessages();
const describeDates = useItemDateTexts();

const savedText = computed(() => {
  if (!props.saved) return "";
  const { key } = props.saved;
  const dates = describeDates(props.saved);
  return dates ? messages.value.saved(key, dates) : messages.value.cleared(key);
});

function explain({ error }: RefusedReschedule): string {
  const { reasons } = messages.value;
  if (isRefusal(error, "WORK_ITEM_CHANGED")) return reasons.changed;
  if (isRefusal(error, "AUTH_FORBIDDEN")) return reasons.forbidden;
  if (isRefusal(error, "VALIDATION_FAILED")) return itemTexts.value.dateOrder;
  return describeApiError(error);
}

function describeWanted({ item, dates }: RefusedReschedule): string {
  return messages.value.wanted(
    describeDates({ ...readDates(item), ...dates }) ?? itemTexts.value.none,
  );
}
</script>

<template>
  <div class="contents">
    <p role="status" class="sr-only">{{ savedText }}</p>
    <div v-if="refusals.size > 0" class="sticky bottom-2 z-20 space-y-2 max-md:bottom-16">
      <Alert
        v-for="[itemId, refused] in refusals"
        :id="toRefusalId(itemId)"
        :key="itemId"
        variant="destructive"
        class="shadow-menu"
      >
        <CircleAlert aria-hidden="true" />
        <AlertDescription>
          <p class="font-medium wrap-anywhere">{{ messages.refused(refused.item.key) }}</p>
          <p>{{ explain(refused) }}</p>
          <p class="text-foreground">{{ describeWanted(refused) }}</p>
          <div class="mt-2 flex flex-wrap gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="touch-target text-foreground"
              @click="emit('retry', refused)"
            >
              {{ messages.tryAgain }}
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="touch-target text-foreground"
              @click="emit('dismiss', refused)"
            >
              {{ messages.dismiss }}
            </Button>
          </div>
        </AlertDescription>
      </Alert>
    </div>
  </div>
</template>
