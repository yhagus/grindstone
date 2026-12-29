<script setup lang="ts">
import { timesheetMessages } from "~/messages/timesheets";

/** Writes the timesheet that `query` describes to a file, and lists the files of the user. */
const props = defineProps<{ workspaceId: string; query: TimesheetQuery }>();

const messages = useMessages(timesheetMessages);
const { describeApiError } = useApiErrorMessages();
const { explainExport } = useTimesheetRefusals();
const { formatCalendarDate, formatDateTime } = useDates();
const { nameProject, namePerson } = useTimesheetNames(props.workspaceId);
const { exports, failure, reload, create, download } = useTimesheetExports(props.workspaceId);
const titleId = useId();
const listTitleId = useId();
const frame = useTemplateRef("frame");

const format = ref<TimesheetExport["format"]>("xlsx");
/** The files that the API refuses to hand out since the access of the user changed. */
const outdatedIds = ref<string[]>([]);

type Outcome = { kind: "created" | "started" | "ready" | "failed"; name: string };
const { outcome, problem, announce, runForButton } = useSectionOutcome<Outcome>(
  frame,
  explainExport,
);
const notice = computed(() =>
  outcome.value ? messages.value.exports.outcome[outcome.value.kind](outcome.value.name) : "",
);

const rows = computed(() =>
  exports.value?.map((file) => {
    const isOutdated = outdatedIds.value.includes(file.id);
    const state: TimesheetExport["state"] | "outdated" = isOutdated ? "outdated" : file.state;
    return {
      file,
      state,
      name: nameFile(file),
      filters: [
        file.projectId && nameProject(file.projectId),
        file.personId && namePerson(file.personId),
      ].filter(Boolean),
      // The same request would be too large again.
      canRepeat: state === "outdated" || (state === "failed" && file.failure !== "TOO_LARGE"),
    };
  }),
);

function nameFile({
  format: fileFormat,
  from,
  to,
}: Pick<TimesheetExport, "format" | "from" | "to">): string {
  const { name, formats } = messages.value.exports;
  return name(formats[fileFormat], `${formatCalendarDate(from)} – ${formatCalendarDate(to)}`);
}

async function request(wanted: TimesheetExportRequest): Promise<Outcome> {
  await create(wanted);
  return { kind: "created", name: nameFile(wanted) };
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  announce(undefined);
  announce(await request({ ...props.query, format: format.value }));
});

function repeat({
  format: fileFormat,
  from,
  to,
  projectId,
  personId,
}: TimesheetExport): Promise<void> {
  error.value = undefined;
  return runForButton(
    () => request({ format: fileFormat, from, to, projectId, personId }),
    () => true,
  );
}

async function startDownloading(file: TimesheetExport): Promise<Outcome> {
  try {
    await download(file.id);
    return { kind: "started", name: nameFile(file) };
  } catch (refusal) {
    if (isRefusal(refusal, "TIMESHEET_EXPORT_OUTDATED")) outdatedIds.value.push(file.id);
    else if (isVerdict(refusal)) await reload();
    throw refusal;
  }
}

function handleDownload(file: TimesheetExport): Promise<void> {
  error.value = undefined;
  return runForButton(
    () => startDownloading(file),
    () => Boolean(rows.value?.some((row) => row.file.id === file.id && row.state === "ready")),
  );
}

// A file gets ready while the user does something else.
watch(exports, (current, previous) => {
  const waiting = new Set(previous?.filter(({ state }) => state === "pending").map(({ id }) => id));
  const done = current?.find(({ id, state }) => waiting.has(id) && state !== "pending");
  if (!done || done.state === "pending" || problem.value) return;
  announce({ kind: done.state, name: nameFile(done) });
});
</script>

<template>
  <section
    ref="frame"
    :aria-labelledby="titleId"
    tabindex="-1"
    class="max-w-3xl space-y-4 text-sm outline-none"
  >
    <div class="space-y-1">
      <h3 :id="titleId" class="text-base font-semibold">{{ messages.exports.title }}</h3>
      <p class="text-muted-foreground">{{ messages.exports.detail }}</p>
    </div>
    <form class="space-y-3" novalidate @submit.prevent="submit">
      <ChoiceGroup
        v-model="format"
        :name="messages.exports.format"
        :options="messages.exports.formats"
      />
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ messages.exports.submit }}
      </Button>
      <p v-if="error" role="alert" class="text-destructive">
        {{ explainExport(error) ?? describeApiError(error) }}
      </p>
    </form>
    <p role="status" :class="notice ? 'wrap-anywhere' : 'sr-only'">{{ notice }}</p>
    <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>

    <h4 :id="listTitleId" class="font-medium">{{ messages.exports.recent }}</h4>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!rows" role="status" class="text-muted-foreground">
      {{ messages.exports.loading }}
    </p>
    <p v-else-if="rows.length === 0" class="text-muted-foreground">{{ messages.exports.none }}</p>
    <ul v-else :aria-labelledby="listTitleId" class="divide-y border-y">
      <li
        v-for="{ file, state, name, filters, canRepeat } in rows"
        :key="file.id"
        class="flex flex-wrap items-start justify-between gap-x-4 gap-y-2 py-3"
      >
        <div class="min-w-0 flex-1 basis-64 space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <p class="font-medium">{{ name }}</p>
            <TimesheetExportMark :state="state" />
          </div>
          <p v-if="filters.length > 0" class="wrap-anywhere">{{ filters.join(", ") }}</p>
          <p class="text-muted-foreground">
            {{ messages.exports.requestedAt }}
            <time :datetime="file.createdAt">{{ formatDateTime(file.createdAt) }}</time>
          </p>
          <p v-if="file.generatedAt" class="text-muted-foreground">
            {{ messages.exports.dataFrom }}
            <time :datetime="file.generatedAt">{{ formatDateTime(file.generatedAt) }}</time>
          </p>
          <p v-if="state === 'ready'" class="text-muted-foreground">
            {{ messages.exports.availableUntil }}
            <time :datetime="file.expiresAt">{{ formatDateTime(file.expiresAt) }}</time>
          </p>
          <p v-if="file.failure">{{ messages.exports.failures[file.failure] }}</p>
        </div>
        <RowAction
          v-if="state === 'ready'"
          key="download"
          :label="messages.exports.download"
          :subject="`${name}, ${formatDateTime(file.createdAt)}`"
          :run="() => handleDownload(file)"
          :explain="explainExport"
        />
        <RowAction
          v-else-if="canRepeat"
          key="repeat"
          :label="messages.exports.again"
          :subject="`${name}, ${formatDateTime(file.createdAt)}`"
          :run="() => repeat(file)"
          :explain="explainExport"
        />
      </li>
    </ul>
  </section>
</template>
