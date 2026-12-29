<script setup lang="ts">
import { CircleAlert, TriangleAlert } from "@lucide/vue";

import { pageExportMessages } from "~/messages/pageExport";

/** Downloads `page` in the format that the user chooses. The download stops when this form goes away. */
const props = defineProps<{ workspaceId: string; page: ReachedNode }>();
const emit = defineEmits<{ exported: [file: string] }>();

const messages = useMessages(pageExportMessages);
const { describeApiError } = useApiErrorMessages();
const { formatShare } = useFileSizes();
const { state, isRunning, lacksEdits, start, stop } = usePageExport(props.workspaceId, props.page);

const format = ref<PageExportFormat>("markdown");
const submitButton = useTemplateRef("submitButton");
const stopButton = useTemplateRef("stopButton");

const step = computed(() => {
  const { steps } = messages.value;
  const current = state.value.step;
  return current in steps ? steps[current as keyof typeof steps] : "";
});
/** In whole percent. `undefined` while the size is unknown. */
const percent = computed(() =>
  state.value.step === "receiving" && state.value.share !== undefined
    ? Math.floor(state.value.share * 100)
    : undefined,
);
const problem = computed(() => {
  if (state.value.step !== "failed") return undefined;
  const { error, retryAfter, format: failedFormat } = state.value;
  const { failed } = messages.value;
  if (isRefusal(error, "PAGE_EXPORT_BUSY")) {
    return retryAfter === undefined ? failed.busy : failed.busyFor(Math.ceil(retryAfter / 1000));
  }
  if (isRefusal(error, "PAGE_EXPORT_TOO_LARGE")) return failed.tooLarge[failedFormat];
  if (isUnavailableAddress(error) || isRefusal(error, "AUTH_FORBIDDEN")) return failed.gone;
  return describeApiError(error);
});

async function handleSubmit(): Promise<void> {
  const file = await start(format.value);
  if (file) emit("exported", file);
}

// This runs before the button to stop goes away, and the focus with it.
watch(isRunning, (isStillRunning) => {
  if (!isStillRunning && stopButton.value?.contains(document.activeElement)) {
    submitButton.value?.querySelector("button")?.focus();
  }
});
</script>

<template>
  <form class="space-y-5" @submit.prevent="handleSubmit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <Alert v-if="lacksEdits" variant="warning">
      <TriangleAlert aria-hidden="true" />
      <AlertDescription>{{ messages.unsaved }}</AlertDescription>
    </Alert>

    <ChoiceGroup v-model="format" :name="messages.format" :options="messages.formats" />
    <div class="space-y-1 text-sm">
      <p class="font-medium">{{ messages.omissions.title }}</p>
      <ul class="list-disc space-y-1 pl-5 text-muted-foreground">
        <li>{{ messages.omissions[format] }}</li>
        <li>{{ messages.omissions.references }}</li>
      </ul>
    </div>

    <div class="space-y-2">
      <div class="flex flex-wrap items-center gap-2">
        <span ref="submitButton" class="inline-flex">
          <Button
            type="submit"
            class="touch-target aria-disabled:opacity-50"
            :aria-disabled="isRunning"
          >
            {{ lacksEdits ? messages.submitWithoutEdits : messages.submit }}
          </Button>
        </span>
        <span v-if="isRunning" ref="stopButton" class="inline-flex">
          <Button type="button" variant="outline" class="touch-target" @click="stop">
            {{ messages.stop }}
          </Button>
        </span>
        <p role="status" class="text-sm text-muted-foreground">{{ step }}</p>
        <p v-if="percent !== undefined" aria-hidden="true" class="text-sm tabular-nums">
          {{ formatShare(percent / 100) }}
        </p>
      </div>
      <div
        v-if="percent !== undefined"
        role="progressbar"
        :aria-label="messages.progress"
        aria-valuemin="0"
        aria-valuemax="100"
        :aria-valuenow="percent"
        class="h-1 overflow-hidden rounded-full bg-secondary"
      >
        <div
          class="h-full bg-primary transition-[width] motion-reduce:transition-none"
          :style="{ width: `${percent}%` }"
        />
      </div>
    </div>
  </form>
</template>
