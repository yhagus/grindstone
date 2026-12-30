<script setup lang="ts">
import { useTimeoutFn } from "@vueuse/core";

import type { components } from "~/generated/api";
import { fileExportMessages } from "~/messages/fileExports";
import { timesheetMessages } from "~/messages/timesheets";

type FileExport = components["schemas"]["v1FileExportView"];
const props = defineProps<{ source: "audit" | { workspaceId: string; query: WorkItemQuery } }>();

const messages = useMessages(fileExportMessages);
const common = useMessages(timesheetMessages);
const { formatDateTime } = useDates();
const { describeApiError } = useApiErrorMessages();
const { $api } = useNuxtApp();
const format = ref<FileExport["format"]>("csv");
const formats = { csv: "CSV", xlsx: "XLSX", json: "JSON" };
const titleId = useId();
const from = ref("");
const to = ref("");
const options = computed(() => (props.source === "audit" ? { csv: "CSV", json: "JSON" } : formats));
const {
  state: files,
  failure,
  load,
  change,
} = usePagedReading<FileExport[]>({
  read(_shown, noteRequests) {
    noteRequests(1);
    if (props.source === "audit") return unwrap($api.GET("/api/v1/audit-exports"));
    const path = { workspaceId: props.source.workspaceId };
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/work-item-exports", { params: { path } }),
    );
  },
});
const reading = createLiveReading(load, () => 1);
onScopeDispose(onTabReturn(reading.request));
const { start: waitForFile } = useTimeoutFn(() => reading.request(), 2000, { immediate: false });
watch(files, (list) => {
  if (list?.some((file) => file.state === "pending")) waitForFile();
});
void load();

function explain(problem: unknown): string | undefined {
  const { refused } = common.value;
  if (props.source === "audit" && isRefusal(problem, "VALIDATION_FAILED"))
    return messages.value.invalid;
  if (isRefusal(problem, "EXPORT_LIMIT")) return messages.value.limit;
  if (isRefusal(problem, "EXPORT_OUTDATED")) return refused.outdated;
  if (isRefusal(problem, "EXPORT_NOT_READY")) return refused.notReady;
  if (isRefusal(problem, "NOT_FOUND")) return refused.gone;
  if (isRefusal(problem, "SERVICE_UNAVAILABLE")) return refused.storageUnavailable;
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const created =
    props.source === "audit"
      ? await unwrap(
          $api.POST("/api/v1/audit-exports", {
            body: {
              format: format.value === "json" ? "json" : "csv",
              from: from.value || undefined,
              to: to.value || undefined,
            },
          }),
        )
      : await unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-item-exports", {
            params: { path: { workspaceId: props.source.workspaceId } },
            body: { ...props.source.query, format: format.value },
          }),
        );
  if (files.value) change((shown) => [created, ...shown].slice(0, 20));
  else await load();
});

async function download(exportId: string): Promise<void> {
  try {
    const { url } =
      props.source === "audit"
        ? await unwrap(
            $api.POST("/api/v1/audit-exports/{exportId}/download-link", {
              params: { path: { exportId } },
            }),
          )
        : await unwrap(
            $api.POST(
              "/api/v1/workspaces/{workspaceId}/work-item-exports/{exportId}/download-link",
              {
                params: { path: { workspaceId: props.source.workspaceId, exportId } },
              },
            ),
          );
    startDownload(url);
  } catch (problem) {
    if (isVerdict(problem)) void load();
    throw problem;
  }
}
</script>

<template>
  <section class="max-w-3xl space-y-4 text-sm" :aria-labelledby="titleId">
    <form class="flex flex-wrap items-end gap-3" @submit.prevent="submit">
      <fieldset v-if="source === 'audit'" class="flex w-full flex-wrap gap-3">
        <legend class="mb-2 text-muted-foreground">{{ messages.dates }}</legend>
        <TextField v-model="from" type="date" :label="common.period.from" />
        <TextField v-model="to" type="date" :label="common.period.to" />
      </fieldset>
      <ChoiceGroup v-model="format" :name="common.exports.format" :options="options" />
      <Button type="submit" class="touch-target" :disabled="isSubmitting">{{
        common.exports.submit
      }}</Button>
    </form>
    <p v-if="error" class="text-destructive" role="alert">
      {{ explain(error) ?? describeApiError(error) }}
    </p>
    <h2 :id="titleId" class="font-medium">{{ common.exports.recent }}</h2>
    <LoadFailure v-if="failure" :error="failure" @retry="load()" />
    <p v-else-if="!files" class="text-muted-foreground" role="status">
      {{ common.exports.loading }}
    </p>
    <p v-else-if="!files.length" class="text-muted-foreground">{{ common.exports.none }}</p>
    <ul v-else :aria-labelledby="titleId" class="divide-y border-y" aria-live="polite">
      <li
        v-for="file in files"
        :key="file.id"
        class="flex flex-wrap items-start justify-between gap-2 py-3"
      >
        <div class="min-w-0 flex-1 basis-56 space-y-1">
          <div class="flex items-center gap-2">
            <span class="font-medium">{{ formats[file.format] }}</span>
            <TimesheetExportMark :state="file.state" />
          </div>
          <p class="text-muted-foreground">
            {{ common.exports.requestedAt }}
            <time :datetime="file.createdAt">{{ formatDateTime(file.createdAt) }}</time>
          </p>
          <p v-if="file.state === 'ready'" class="text-muted-foreground">
            {{ common.exports.availableUntil }}
            <time :datetime="file.expiresAt">{{ formatDateTime(file.expiresAt) }}</time>
          </p>
          <p v-if="file.failure">{{ messages.failures[file.failure] }}</p>
        </div>
        <RowAction
          v-if="file.state === 'ready'"
          :label="common.exports.download"
          :subject="`${formats[file.format]}, ${formatDateTime(file.createdAt)}`"
          :run="() => download(file.id)"
          :explain="explain"
        />
      </li>
    </ul>
  </section>
</template>
