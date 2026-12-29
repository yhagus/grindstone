<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** What the user can do with a schedule. `obstacle` says why that can be less than usual. */
const props = defineProps<{
  workspace: { id: string; slug: string };
  schedule: RecurringWorkItem;
  obstacle?: ScheduleObstacle;
}>();
const emit = defineEmits<{
  /** `notice` says what the user did, to be read out. */
  changed: [current: RecurringWorkItem, notice: string];
  removed: [notice: string];
  /** Somebody else changed the schedule, so what the page shows is outdated. */
  outdated: [];
}>();

const messages = useMessages(recurringWorkItemMessages);
const { describeActionRefusal } = useRecurringWorkItemRefusals();
const requests = useRecurringWorkItemRequests(props.workspace.id);

const isPaused = computed(() => props.schedule.isPaused);
/** Nobody can resume it for as long as there is an obstacle, but everybody who manages it can pause it. */
const canSwitch = computed(() => !isPaused.value || !props.obstacle);
const canEdit = computed(() => !props.obstacle || props.obstacle === "trashed");
const canRemove = computed(() => props.obstacle !== "archived");

async function handleSwitch(): Promise<void> {
  const { schedule } = props;
  const { pause, resume } = messages.value;
  try {
    const wasPaused = schedule.isPaused;
    const current = await (wasPaused ? requests.resume(schedule) : requests.pause(schedule));
    emit("changed", current, (wasPaused ? resume : pause).done(current.name));
  } catch (error) {
    reportOutdated(error);
    throw error;
  }
}

async function handleRemoval(): Promise<void> {
  const { id, name } = props.schedule;
  try {
    await requests.remove(id);
  } catch (error) {
    reportOutdated(error);
    // Somebody deleted it in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  emit("removed", messages.value.remove.done(name));
}

function reportOutdated(error: unknown): void {
  if (isRefusal(error, "RECURRING_WORK_ITEM_CHANGED")) emit("outdated");
}
</script>

<template>
  <div class="flex flex-wrap items-start gap-2">
    <!-- One button for both, so that it keeps the focus and an explanation after the change. -->
    <RowAction
      v-if="canSwitch"
      :label="isPaused ? messages.resume.submit : messages.pause.submit"
      :subject="schedule.name"
      :question="isPaused ? messages.resume.question(schedule.name) : undefined"
      :run="handleSwitch"
      :explain="describeActionRefusal"
    />
    <NuxtLink
      v-if="canEdit"
      :to="`${toRecurringWorkItemPath(workspace.slug, schedule.id)}/edit`"
      :aria-label="`${messages.edit.open}: ${schedule.name}`"
      :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
    >
      {{ messages.edit.open }}
    </NuxtLink>
    <RowAction
      v-if="canRemove"
      :label="messages.remove.submit"
      :subject="schedule.name"
      :question="messages.remove.question(schedule.name)"
      :run="handleRemoval"
      :explain="describeActionRefusal"
    />
  </div>
</template>
