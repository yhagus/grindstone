<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { timeTrackingMessages } from "~/messages/timeTracking";

/**
 * The timer of the user on the open work item: starts one, or shows the open one with its description. That is
 * saved by itself or together with the time.
 */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  item: WorkItem;
  canStart: boolean;
  isReadOnly: boolean;
  outcome: TimeOutcomeControl;
}>();

const messages = useMessages(timeTrackingMessages);
const { explainTimeRefusal } = useTimeEntryRefusals();
const toItemLink = useWorkItemLink(props.workspaceSlug);
const { timers, hasFailed, start, stop, describe, discard } = useOpenTimers(props.workspaceId);

const timer = computed(() => timers.value?.find(({ item }) => item.id === props.item.id));
const otherRunning = computed(() =>
  timers.value?.find(({ item, entry }) => item.id !== props.item.id && entry.state === "running"),
);
const isLoaded = computed(() => timers.value !== undefined || hasFailed.value);

const storedDescription = computed(() => timer.value?.entry.description ?? "");
const {
  content,
  isEdited,
  isContested,
  save,
  discard: discardInput,
} = useRebasedEdit(() => ({ description: storedDescription.value }));
reportUnsavedEdits(isEdited);
const entered = computed(() => content.value.description.trim());
/** The API keeps a description once there is one. */
const isCleared = computed(() => storedDescription.value !== "" && entered.value === "");
const canEdit = computed(() =>
  timer.value ? timer.value.entry.canEdit && !props.isReadOnly : props.canStart,
);
const isShown = computed(
  () =>
    isLoaded.value &&
    (props.canStart || isEdited.value || Boolean(timer.value) || Boolean(otherRunning.value)),
);

function handleStart(): Promise<void> {
  const { id, key, title } = props.item;
  return props.outcome.runForButton(
    async () => {
      await save(() => start({ id, key, title }, entered.value));
      return { kind: "started" };
    },
    () => props.canStart && !timer.value,
  );
}

/** Records the time, and the description with it when the user changed that. */
async function stopWithDescription(stopped: OpenTimer): Promise<TimeEntry> {
  const description = isEdited.value && entered.value ? entered.value : undefined;
  let recorded = stopped.entry;
  await save(async () => {
    recorded = await stop(stopped, description);
  });
  return recorded;
}

async function handleDescribe(): Promise<void> {
  const described = timer.value;
  if (!described) return;
  await props.outcome.runForButton(
    async () => {
      await save(() => describe(described, entered.value));
      return { kind: "described" };
    },
    () => timer.value !== undefined && isEdited.value,
  );
}

async function handleDiscard(): Promise<void> {
  const discarded = timer.value;
  if (!discarded) return;
  await props.outcome.runForButton(
    async () => {
      await save(() => discard(discarded));
      return { kind: "discarded" };
    },
    () => timer.value !== undefined,
  );
}

/** The button goes with the input. */
async function handleDiscardInput(): Promise<void> {
  await props.outcome.runForButton(
    async () => {
      discardInput();
      return { kind: "inputDiscarded" };
    },
    () => false,
  );
}
</script>

<template>
  <section
    v-if="isShown"
    :aria-label="messages.timer.title"
    class="space-y-3 rounded-md border p-3"
  >
    <p v-if="timer" class="flex flex-wrap items-baseline gap-x-3">
      <TimerClock :entry="timer.entry" class="text-base font-semibold" />
      <span class="text-muted-foreground">{{ messages.state[timer.entry.state] }}</span>
    </p>
    <TextField
      v-if="canEdit || isEdited"
      :model-value="content.description"
      name="timerDescription"
      autocomplete="off"
      :label="messages.timer.description"
      :error="isCleared ? messages.timer.cannotClear(storedDescription) : undefined"
      @update:model-value="content = { description: $event }"
    />
    <p v-else-if="storedDescription" class="wrap-anywhere">{{ storedDescription }}</p>
    <Alert v-if="isContested" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ messages.timer.contested(storedDescription) }}</AlertDescription>
    </Alert>

    <TimerActions
      v-if="timer"
      :workspace-id="workspaceId"
      :timer="timer"
      :outcome="outcome"
      :stop="stopWithDescription"
    >
      <RowAction
        v-if="canEdit && isEdited && !isCleared"
        :label="messages.timer.saveDescription"
        :subject="item.key"
        :run="handleDescribe"
        :explain="explainTimeRefusal"
      />
      <RowAction
        v-if="canEdit"
        :label="messages.timer.discard"
        :subject="item.key"
        :question="messages.timer.discardQuestion"
        :run="handleDiscard"
        :explain="explainTimeRefusal"
      />
    </TimerActions>
    <RowAction
      v-else-if="canStart"
      :label="messages.timer.start"
      :subject="item.key"
      :run="handleStart"
      :explain="explainTimeRefusal"
    />
    <Button
      v-if="isEdited && !canEdit"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target"
      @click="handleDiscardInput"
    >
      {{ messages.form.discard }}
    </Button>

    <!-- On a narrow screen the work item covers the top bar, which has all timers. -->
    <div v-if="otherRunning" class="space-y-2 border-t pt-3">
      <p class="wrap-anywhere">
        {{ messages.timer.otherRunning }}
        <NuxtLink
          :to="toItemLink(otherRunning.item.key)"
          class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
        >
          {{ otherRunning.item.key }}: {{ otherRunning.item.title }}
        </NuxtLink>
        (<TimerClock :entry="otherRunning.entry" />)
      </p>
      <p v-if="canStart || timer" class="text-muted-foreground">
        {{ messages.timer.otherRunningHint }}
      </p>
      <TimerActions :workspace-id="workspaceId" :timer="otherRunning" :outcome="outcome" />
    </div>
  </section>
</template>
