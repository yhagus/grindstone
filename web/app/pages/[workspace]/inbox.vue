<script setup lang="ts">
import { CheckCheck, Settings2 } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { inboxMessages } from "~/messages/inbox";
import { notificationSettingsMessages } from "~/messages/notificationSettings";
import { reminderMessages } from "~/messages/reminders";

/** The notifications of the user in the workspace. `?view=` names one of the views. */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(inboxMessages);
const common = useMessages(commonMessages);
/** Such as the reason for a rejection, which goes with the view too. */
const hasUnsavedEdits = collectUnsavedEdits();
const settings = useMessages(notificationSettingsMessages);
const reminderTexts = useMessages(reminderMessages);
const { describeApiError } = useApiErrorMessages();
const { showDialog } = useFrameDialogs();
const { counts } = useInboxCounts();
const frame = useTemplateRef("frame");
const pageId = useId();

useHead({ title: () => messages.value.title });
useLiveWorkspace(props.workspace.id);
const view = computed(() => readInboxView(route.query.view));
const inbox = useInbox(props.workspace.id, () => view.value);
const { entries, failure, hasMore, losses, arrivals } = inbox;
const canOpenRuns = useItemAutomationAccess(props.workspace.id, () =>
  (entries.value ?? []).flatMap(({ notifications }) =>
    notifications.flatMap(({ automation, item }) => (automation && item ? item.id : [])),
  ),
);

const chosenKeys = ref<ReadonlySet<string>>(new Set());
const chosen = computed(() =>
  (entries.value ?? []).filter(({ groupKey }) => chosenKeys.value.has(groupKey)),
);
const isPageChosen = computed({
  get: () => chosen.value.length > 0 && chosen.value.length === entries.value?.length,
  set: (isChosenNow) => {
    const keys = isChosenNow ? (entries.value ?? []).map(({ groupKey }) => groupKey) : [];
    chosenKeys.value = new Set(keys);
  },
});

function setChosen(groupKey: string, isChosen: boolean): void {
  const others = [...chosenKeys.value].filter((key) => key !== groupKey);
  chosenKeys.value = new Set(isChosen ? [...others, groupKey] : others);
}

// What left the view does not come back chosen.
watch(entries, () => {
  chosenKeys.value = new Set(chosen.value.map(({ groupKey }) => groupKey));
});

const { findPlace, focusPlace } = useKeptFocus(frame, () => [entries.value, chosen.value]);

const outcome = ref("");
const problem = shallowRef<unknown>();
/** What became of entries that the user did not change. */
const notice = ref<"lost" | "noneLeft">();

/** Says it again too when it is the same as before. */
async function announce(text: string): Promise<void> {
  outcome.value = "";
  await nextTick();
  outcome.value = text;
}

watch(view, () => {
  outcome.value = "";
  problem.value = undefined;
  notice.value = undefined;
});
watch(losses, () => {
  notice.value = "lost";
});
watch(arrivals, () => void announce(messages.value.arrived));

async function perform(change: () => Promise<void>, done?: string): Promise<void> {
  problem.value = undefined;
  notice.value = undefined;
  try {
    await change();
    if (done) await announce(done);
  } catch (error) {
    problem.value = error;
  }
}

/** The entries with something that the user typed and did not send. */
const inputKeys = ref<ReadonlySet<string>>(new Set());
const inputLoss = useTemplateRef("inputLoss");

function noteInput(groupKey: string, hasInput: boolean): void {
  const others = [...inputKeys.value].filter((key) => key !== groupKey);
  inputKeys.value = new Set(hasInput ? [...others, groupKey] : others);
}

/** Asks first when `change` takes input of the user out of the view. Returns whether to go on. */
async function confirmInputLoss(
  subjects: readonly InboxEntry[],
  change: InboxChange,
): Promise<boolean> {
  const isLost =
    leavesView(view.value, change) &&
    subjects.some(({ groupKey }) => inputKeys.value.has(groupKey));
  return !isLost || ((await inputLoss.value?.ask()) ?? false);
}

async function act(
  action: InboxAction,
  subjects: readonly InboxEntry[],
  until?: string,
): Promise<void> {
  const change = toInboxChange(action, until);
  if (!(await confirmInputLoss(subjects, change))) return;
  return perform(
    () => inbox.change(subjects, change),
    messages.value.done[action](subjects.length),
  );
}

/** What the open dialog is about, and where the focus was then. */
const snoozedKeys = shallowRef<readonly string[]>([]);
let snoozedPlace = -1;

async function askSnoozeEnd(subjects: readonly InboxEntry[]): Promise<void> {
  const place = findPlace();
  // Any end takes the entries out of the view.
  const change = toInboxChange("snooze", new Date().toISOString());
  if (!(await confirmInputLoss(subjects, change))) return;
  snoozedKeys.value = subjects.map(({ groupKey }) => groupKey);
  snoozedPlace = place;
  showDialog("snooze");
}

async function snoozeUntil(until: string): Promise<void> {
  // Some can be gone since the dialog opened.
  const subjects = (entries.value ?? []).filter(({ groupKey }) =>
    snoozedKeys.value.includes(groupKey),
  );
  if (subjects.length === 0) {
    notice.value = "noneLeft";
    return;
  }
  await inbox.change(subjects, toInboxChange("snooze", until));
  await announce(messages.value.done.snooze(subjects.length));
}

function handleDialogClosed(): void {
  const { activeElement } = document;
  // The button that opened the dialog went with its entry.
  if (activeElement === document.body || activeElement?.id === "main-content") {
    focusPlace(snoozedPlace);
  }
}

const unreadCount = computed(() => countUnread(counts.value, view.value));
const isBusy = ref(false);

async function runAlone(change: () => Promise<void>, done?: string): Promise<void> {
  if (isBusy.value) return;
  isBusy.value = true;
  await perform(change, done);
  isBusy.value = false;
}

async function markAllRead(): Promise<void> {
  if (unreadCount.value === 0) return;
  if (!(await confirmInputLoss(entries.value ?? [], toInboxChange("read")))) return;
  await runAlone(() => inbox.readAll(), messages.value.done.readAll);
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-start justify-between gap-2">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight">{{ messages.title }}</h1>
        <p class="mt-1 text-sm text-muted-foreground">{{ messages.detail }}</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <Button
          v-if="entries?.length"
          type="button"
          variant="outline"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="unreadCount === 0 || isBusy"
          @click="markAllRead"
        >
          <CheckCheck aria-hidden="true" />
          {{ messages.readAll }}
        </Button>
        <NuxtLink
          :to="`/${workspace.slug}/notification-settings`"
          :class="buttonVariants({ variant: 'outline', class: 'touch-target' })"
        >
          <Settings2 aria-hidden="true" />
          {{ settings.title }}
        </NuxtLink>
      </div>
    </div>
    <InboxViewTabs :view="view" />
    <template v-if="view === 'reminders'">
      <ScheduledReminders :workspace="workspace" />
      <h2 class="pt-4 text-base font-semibold">{{ reminderTexts.arrived }}</h2>
    </template>

    <p role="status" class="sr-only">{{ outcome }}</p>
    <p role="status" class="text-sm text-muted-foreground empty:hidden">
      {{ notice && messages[notice] }}
    </p>
    <p v-if="problem" role="alert" class="text-sm text-destructive">
      {{ describeApiError(problem) }}
    </p>

    <LoadFailure v-if="failure" :error="failure" @retry="inbox.reload" />
    <p v-else-if="!entries" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
    <div
      v-else
      ref="frame"
      role="group"
      :aria-label="messages.title"
      tabindex="-1"
      class="outline-none"
    >
      <p v-if="entries.length === 0" class="py-8 text-center text-sm text-muted-foreground">
        {{ messages.empty[view] }}
      </p>
      <div
        v-else
        role="group"
        :aria-label="messages.selection"
        class="flex flex-wrap items-center gap-x-4 gap-y-2 border-b bg-background py-2 text-sm"
        :class="{ 'z-5 md:sticky md:top-(--bar-height)': chosen.length > 0 }"
      >
        <div class="flex items-center gap-2">
          <Checkbox :id="pageId" v-model="isPageChosen" />
          <Label :for="pageId" class="touch-target font-normal">{{ messages.choosePage }}</Label>
        </div>
        <p role="status">{{ chosen.length > 0 ? messages.chosen(chosen.length) : "" }}</p>
        <div v-if="chosen.length > 0" class="flex flex-wrap gap-2">
          <InboxActions
            :entries="chosen"
            :view="view"
            @act="(action, until) => act(action, chosen, until)"
            @ask-end="askSnoozeEnd(chosen)"
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            @click="isPageChosen = false"
          >
            {{ messages.clear }}
          </Button>
        </div>
      </div>
      <ul v-if="entries.length > 0" :aria-label="messages.entries">
        <template v-for="entry in entries" :key="entry.groupKey">
          <InboxEntryRow
            v-if="entry.notifications[0]"
            :chosen="chosenKeys.has(entry.groupKey)"
            :workspace-id="workspace.id"
            :workspace-slug="workspace.slug"
            :entry="entry"
            :latest="entry.notifications[0]"
            :view="view"
            :can-open-runs="canOpenRuns"
            :reload="inbox.reload"
            @update:chosen="setChosen(entry.groupKey, $event)"
            @act="(action, until) => act(action, [entry], until)"
            @ask-end="askSnoozeEnd([entry])"
            @input="noteInput(entry.groupKey, $event)"
            @read-one="(notification) => perform(() => inbox.read(notification))"
          />
        </template>
      </ul>
      <Button
        v-if="hasMore"
        type="button"
        variant="outline"
        class="mt-4 touch-target aria-disabled:opacity-50"
        :aria-disabled="isBusy"
        @click="runAlone(inbox.loadMore)"
      >
        {{ messages.more }}
      </Button>
    </div>
    <LeaveConfirmation
      :is-edited="hasUnsavedEdits"
      :detail="common.leave.unsaved"
      :is-still-shown="
        (to, from) =>
          isSamePlace(to, from) && readInboxView(to.query.view) === readInboxView(from.query.view)
      "
    />
    <LeaveConfirmation
      ref="inputLoss"
      :is-edited="false"
      :question="messages.inputLoss.question"
      :detail="messages.inputLoss.detail"
      :submit="messages.inputLoss.submit"
    />
    <InboxSnoozeDialog :send="snoozeUntil" @closed="handleDialogClosed" />
  </div>
</template>
