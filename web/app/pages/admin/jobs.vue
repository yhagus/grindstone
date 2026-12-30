<script setup lang="ts">
import {
  Ban,
  CircleAlert,
  CircleCheck,
  CircleDashed,
  Clock,
  ClockAlert,
  Loader,
  RefreshCw,
  RotateCcw,
} from "@lucide/vue";

import type { components } from "~/generated/api";
import { jobMessages } from "~/messages/jobs";

definePageMeta({ layout: "administrator", dashboard: "administrator" });
type Job = components["schemas"]["v1JobView"];
type State = Job["state"];
const states: State[] = [
  "failed",
  "processing",
  "pending",
  "scheduled",
  "completed",
  "cancelled",
  "expired",
];
const icons = {
  failed: CircleAlert,
  processing: Loader,
  pending: CircleDashed,
  scheduled: Clock,
  completed: CircleCheck,
  cancelled: Ban,
  expired: ClockAlert,
};
const messages = useMessages(jobMessages);
useHead({ title: () => messages.value.title });
const { $api } = useNuxtApp();
const { formatDateTime } = useDates();
const { describeApiError } = useApiErrorMessages();
const profile = useLoadedProfile();
const canChange = computed(() => profile.value?.permissions.includes("settings:update"));
const page = ref(1);
const state = ref<State>();
const {
  answer: jobs,
  failure,
  reload,
} = useSharedAnswer(
  () => `jobs-${page.value}-${state.value}`,
  () =>
    unwrap(
      $api.GET("/api/v1/jobs", { params: { query: { page: page.value, state: state.value } } }),
    ),
);
useReadOnReturn(reload);

const toCancel = ref<Job>();
const busy = ref(false);
const error = shallowRef<unknown>();
const success = ref<"retried" | "cancelled">();
function filter(next?: State) {
  state.value = next;
  page.value = 1;
  success.value = undefined;
  error.value = undefined;
}
function jobKind(kind: string) {
  const labels = messages.value.maintenance;
  return Object.hasOwn(labels, kind) ? `${labels[kind as keyof typeof labels]} (${kind})` : kind;
}

function outcome(code: string) {
  const labels = messages.value.result;
  return Object.hasOwn(labels, code) ? labels[code as keyof typeof labels] : labels.unknown;
}

async function change(job: Job, action: "cancel" | "retry") {
  if (busy.value) return;
  busy.value = true;
  error.value = undefined;
  success.value = undefined;
  try {
    await unwrap(
      $api.POST("/api/v1/jobs/{id}", { params: { path: { id: job.id } }, body: { action } }),
    );
    success.value = action === "retry" ? "retried" : "cancelled";
  } catch (reason) {
    error.value = reason;
  } finally {
    toCancel.value = undefined;
    await reload();
    busy.value = false;
  }
}
</script>

<template>
  <div class="max-w-5xl space-y-5">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <PageHeading :title="messages.title" :detail="messages.detail" />
      <Button variant="outline" class="touch-target" @click="reload"
        ><RefreshCw aria-hidden="true" />{{ messages.refresh }}</Button
      >
    </div>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!jobs" role="status">{{ messages.loading }}</p>
    <template v-else>
      <div class="flex flex-wrap gap-1">
        <Button
          variant="ghost"
          size="sm"
          :aria-pressed="!state"
          class="touch-target rounded-full aria-pressed:bg-theme-subtle aria-pressed:text-theme-text"
          @click="filter()"
          >{{ messages.all }}</Button
        >
        <Button
          v-for="value in states"
          :key="value"
          variant="ghost"
          size="sm"
          :aria-pressed="state === value"
          class="touch-target rounded-full aria-pressed:bg-theme-subtle aria-pressed:text-theme-text"
          @click="filter(value)"
          >{{ messages.states[value] }}
          <span class="tabular-nums">{{ jobs.counts[value] ?? 0 }}</span></Button
        >
      </div>
      <ActionFeedback
        :error="
          error
            ? isRefusal(error, 'JOB_CHANGED')
              ? messages.changed
              : describeApiError(error)
            : undefined
        "
        :success="success ? messages[success] : undefined"
      />
      <p v-if="!jobs.items.length" class="text-muted-foreground">{{ messages.empty }}</p>
      <div v-else class="divide-y border-y">
        <article v-for="job in jobs.items" :key="job.id" class="space-y-2 py-3 text-sm">
          <div class="flex flex-wrap items-center gap-2">
            <span
              class="inline-flex items-center gap-1 font-medium"
              :class="{
                'text-destructive': job.state === 'failed',
                'text-success': job.state === 'completed',
              }"
              ><component :is="icons[job.state]" class="size-4" aria-hidden="true" />{{
                messages.states[job.state]
              }}</span
            >
            <span class="font-medium wrap-anywhere">{{ jobKind(job.kind) }}</span>
            <code class="text-xs wrap-anywhere text-muted-foreground">{{ job.id }}</code>
            <Button
              v-if="canChange && job.canCancel"
              class="ml-auto touch-target"
              variant="outline"
              size="sm"
              :disabled="busy"
              @click="toCancel = job"
              >{{ messages.cancel }}</Button
            >
            <Button
              v-if="canChange && job.canRetry"
              class="ml-auto touch-target"
              variant="outline"
              size="sm"
              :disabled="busy"
              @click="change(job, 'retry')"
              ><RotateCcw aria-hidden="true" />{{ messages.retry }}</Button
            >
          </div>
          <div class="flex flex-wrap gap-x-5 gap-y-1 text-xs text-muted-foreground">
            <span>{{ messages.created }} {{ formatDateTime(job.createdAt) }}</span>
            <span>{{ messages.updated }} {{ formatDateTime(job.updatedAt) }}</span>
            <span v-if="job.state === 'scheduled'"
              >{{ messages.scheduled }} {{ formatDateTime(job.availableAt) }}</span
            >
            <span v-if="job.outcome">{{ outcome(job.outcome) }}</span>
          </div>
          <details v-if="job.previousAttempts || job.attempts.length">
            <summary class="touch-target w-fit cursor-pointer text-xs font-medium">
              {{ messages.attempts }} ({{ job.previousAttempts + job.attempts.length }})
            </summary>
            <p v-if="job.previousAttempts" class="mt-1 text-xs text-muted-foreground">
              {{ messages.unavailable }} ({{ job.previousAttempts }})
            </p>
            <ol
              v-if="job.attempts.length"
              class="mt-1 divide-y rounded-md bg-secondary px-3 text-xs tabular-nums"
            >
              <li
                v-for="(attempt, index) in job.attempts"
                :key="index"
                class="flex flex-wrap items-center gap-x-4 gap-y-1 py-2"
              >
                <span>{{ job.previousAttempts + index + 1 }}</span>
                <time :datetime="attempt.startedAt" :title="attempt.startedAt">{{
                  formatDateTime(attempt.startedAt)
                }}</time>
                <span>{{ outcome(attempt.result) }}</span>
                <span v-if="attempt.manual" class="font-medium text-theme-text">{{
                  messages.manual
                }}</span>
                <span class="ml-auto">{{ attempt.durationMs }} ms</span>
              </li>
            </ol>
          </details>
        </article>
      </div>
      <div v-if="page > 1 || jobs.hasMore" class="flex items-center gap-3">
        <Button variant="outline" :disabled="page === 1" @click="page--">{{
          messages.previous
        }}</Button>
        <span>{{ page }}</span>
        <Button variant="outline" :disabled="!jobs.hasMore" @click="page++">{{
          messages.next
        }}</Button>
      </div>
    </template>
    <Dialog :open="!!toCancel" @update:open="toCancel = undefined">
      <DialogContent v-if="toCancel">
        <DialogTitle>{{ messages.confirm }}</DialogTitle>
        <DialogDescription>{{ messages.effect }}</DialogDescription>
        <code class="text-xs wrap-anywhere">{{ toCancel.id }}</code>
        <div class="flex flex-wrap gap-2">
          <Button variant="outline" @click="toCancel = undefined">{{ messages.keep }}</Button>
          <Button variant="destructive" :disabled="busy" @click="change(toCancel, 'cancel')">{{
            messages.cancel
          }}</Button>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
