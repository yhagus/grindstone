<script setup lang="ts">
import type { components } from "~/generated/api";
import { timeTrackingMessages } from "~/messages/timeTracking";

/** The time that is recorded on the open work item, as far as the user may view it, and their timer there. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const messages = useMessages(timeTrackingMessages);
const { describeApiError } = useApiErrorMessages();
const { formatDuration } = useDurations();
const profile = useLoadedProfile();
const frame = useTemplateRef("frame");
const addFrame = useTemplateRef("addFrame");
const list = useTemplateRef("list");
const moreFrame = useTemplateRef("moreFrame");

const { time, failure, reload, loadMore, create, correct, stop, remove } = useWorkItemTime(
  props.workspace.id,
  props.item.id,
);
// What the user may view can change without another revision, so each answer of the API counts.
watch(
  () => props.item,
  () => void reload(),
);

const { timers, hasFailed } = useOpenTimers(props.workspace.id);
const ownTimer = computed(() => timers.value?.find(({ item }) => item.id === props.item.id));
// It changes in the frame of the page too, which adds to the recorded time.
watch(
  () => ownTimer.value && [ownTimer.value.entry.id, ownTimer.value.entry.updatedAt].join(" "),
  (_, before) => {
    if (before !== undefined) void reload();
  },
);

const outcome = useTimeOutcome(frame);
const { notice, problem, announce, runForButton } = outcome;

/** The timer of the user is no part of the list, so a refusal there loads this again, for example the switch. */
const timerOutcome: TimeOutcomeControl = {
  ...outcome,
  runForButton: (change, isButtonThere) =>
    runForButton(async () => {
      try {
        return await change();
      } catch (refusal) {
        if (isVerdict(refusal)) await reload();
        await nextTick();
        throw refusal;
      }
    }, isButtonThere),
};

const canTrack = computed(() => Boolean(time.value?.canTrack && !props.openItem.isReadOnly.value));
const isAdding = ref(false);
const addingBlocked = computed(() => {
  if (canTrack.value) return undefined;
  const { blocked, blockedDisabled } = messages.value.form;
  return time.value?.isTracking === false ? blockedDisabled : blocked;
});

async function closeAdding(): Promise<void> {
  isAdding.value = false;
  await nextTick();
  if (document.activeElement !== document.body) return;
  (addFrame.value?.querySelector("button") ?? frame.value)?.focus();
}

async function add({ description = "", intervals = [] }: TimeEntryCorrection): Promise<void> {
  announce(undefined);
  const { elapsedSeconds } = await create(description, intervals);
  announce({ kind: "added", seconds: elapsedSeconds });
}

/** The entries whose form is open, as they were then, by their ID. */
const corrected = shallowRef<ReadonlyMap<string, TimeEntry>>(new Map());

function openCorrection(entry: TimeEntry): void {
  announce(undefined);
  corrected.value = new Map([...corrected.value, [entry.id, entry]]);
}

function closeCorrection(entryId: string): void {
  corrected.value = new Map([...corrected.value].filter(([id]) => id !== entryId));
  if (hasEntry(entryId, () => true)) return;
  // The row went with its form.
  void nextTick(() => {
    if (document.activeElement === document.body) frame.value?.focus();
  });
}

/** `<WorkItemTimer>` shows it, from an answer that can be newer than the list. */
function isShownAsTimer({ state, person }: TimeEntry): boolean {
  return state !== "recorded" && person?.id === profile.value?.id && !hasFailed.value;
}

interface EntryRow {
  entry: TimeEntry;
  isGone: boolean;
}

/** What is listed, and each entry that left the list while its form is open, so that the input stays. */
const rows = computed((): EntryRow[] => {
  const { items = [], nextCursor } = time.value ?? {};
  const oldest = items.at(-1);
  const listed = new Set(items.map(({ id }) => id));
  const left = [...corrected.value.values()].filter(({ id }) => !listed.has(id));
  /** An entry that is older than the list can still be on a page that is not loaded. */
  const isOlder = ({ createdAt }: TimeEntry): boolean =>
    nextCursor !== undefined && oldest !== undefined && createdAt <= oldest.createdAt;
  return [
    ...left.filter((entry) => !isOlder(entry)).map((entry) => ({ entry, isGone: true })),
    ...items
      .filter((entry) => !isShownAsTimer(entry) || corrected.value.has(entry.id))
      .map((entry) => ({ entry, isGone: false })),
    ...left.filter(isOlder).map((entry) => ({ entry, isGone: false })),
  ];
});

const {
  isSubmitting: isLoadingMore,
  error: moreError,
  submit: showMore,
} = useFormSubmission(
  useShowMore(moreFrame, {
    load: loadMore,
    readItems: () => rows.value.map(({ entry }) => entry),
    focusItem: ({ id }) => list.value?.querySelector<HTMLElement>(`[data-entry="${id}"]`)?.focus(),
  }),
);

function hasEntry(entryId: string, isAllowed: (entry: TimeEntry) => boolean): boolean {
  return Boolean(time.value?.items.some((entry) => entry.id === entryId && isAllowed(entry)));
}

async function handleCorrect(entry: TimeEntry, correction: TimeEntryCorrection): Promise<void> {
  announce(undefined);
  await correct(entry, correction);
  announce({ kind: "corrected" });
}

function handleStop(entry: TimeEntry): Promise<void> {
  return runForButton(
    async () => {
      const { elapsedSeconds } = await stop(entry);
      return { kind: "stopped", seconds: elapsedSeconds };
    },
    () => hasEntry(entry.id, ({ canStop, state }) => canStop && state !== "recorded"),
  );
}

function handleRemove(entry: TimeEntry): Promise<void> {
  return runForButton(
    async () => {
      await remove(entry);
      return { kind: "deleted" };
    },
    () => hasEntry(entry.id, ({ canEdit }) => canEdit),
  );
}
</script>

<template>
  <WorkItemSection :workspace-id="workspace.id" name="time" :title="messages.title">
    <div
      ref="frame"
      role="group"
      :aria-label="messages.title"
      tabindex="-1"
      class="space-y-4 text-sm outline-none"
    >
      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <p v-else-if="!time" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
      <template v-else>
        <dl class="flex flex-wrap gap-x-8 gap-y-2">
          <div>
            <dt class="text-xs text-muted-foreground">{{ messages.totals.all }}</dt>
            <dd class="text-base font-semibold">{{ formatDuration(time.recordedSeconds) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-muted-foreground">{{ messages.totals.own }}</dt>
            <dd class="text-base font-semibold">{{ formatDuration(time.ownRecordedSeconds) }}</dd>
          </div>
        </dl>
        <p v-if="!time.isTracking">{{ messages.disabled }}</p>
      </template>

      <WorkItemTimer
        :workspace-id="workspace.id"
        :workspace-slug="workspace.slug"
        :item="item"
        :can-start="canTrack"
        :is-read-only="openItem.isReadOnly.value"
        :outcome="timerOutcome"
      />

      <div v-if="canTrack || isAdding" ref="addFrame">
        <TimeEntryForm v-if="isAdding" :blocked="addingBlocked" :send="add" @close="closeAdding" />
        <Button
          v-else
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          @click="isAdding = true"
        >
          {{ messages.form.add }}
        </Button>
      </div>

      <p role="status" :class="notice ? 'wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>

      <ul
        v-if="rows.length > 0"
        ref="list"
        :aria-label="messages.entries"
        class="divide-y border-y"
      >
        <TimeEntryRow
          v-for="{ entry, isGone } in rows"
          :key="entry.id"
          :entry="entry"
          :is-gone="isGone"
          :is-read-only="openItem.isReadOnly.value"
          :is-correcting="corrected.has(entry.id)"
          :correct="(correction) => handleCorrect(entry, correction)"
          :stop="() => handleStop(entry)"
          :remove="() => handleRemove(entry)"
          :data-entry="entry.id"
          tabindex="-1"
          class="outline-none"
          @open="openCorrection(entry)"
          @close="closeCorrection(entry.id)"
        />
      </ul>
      <p v-else-if="time && !ownTimer" class="text-muted-foreground">{{ messages.none }}</p>
      <p v-if="moreError" role="alert" class="text-destructive">
        {{ describeApiError(moreError) }}
      </p>
      <div ref="moreFrame" class="empty:hidden">
        <Button
          v-if="time?.nextCursor"
          type="button"
          variant="outline"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isLoadingMore"
          @click="showMore"
        >
          {{ messages.more }}
        </Button>
      </div>
    </div>
  </WorkItemSection>
</template>
