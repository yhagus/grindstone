<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { cycleClosureMessages } from "~/messages/cycleClosure";
import { cycleMessages } from "~/messages/cycles";

/**
 * Closes an active cycle, or transfers the unfinished work of a closed one, after a dialog. Nobody can undo
 * either, so the user has to say where the unfinished work goes.
 */
const props = defineProps<{
  task: CycleClosureTask;
  cycle: Cycle;
  workspaceId: string;
  projectId: string;
  /** Where the user can plan another cycle. */
  listPath: string;
  send: (destinationId: string | undefined) => Promise<CycleClosure>;
}>();
const emit = defineEmits<{
  /** Sent once the dialog is closed, like `overtaken`. */
  done: [closure: CycleClosure];
  /** The cycle is in another state than the page shows, so the API refused it. */
  overtaken: [error: unknown];
}>();

/** The choice to transfer nothing. No ID of a cycle looks like this. */
const NO_CYCLE = "none";

const messages = useMessages(cycleClosureMessages);
const cycleTexts = useMessages(cycleMessages);
const { formatCalendarDate } = useDates();
const { describeCycleRefusal } = useCycleRefusals();
const { useDialogModel, returnFocus } = useFrameDialogs();
const isOpen = useDialogModel("cycle-closure");

const { cycles, failure, reload } = useCycles(props.workspaceId, props.projectId);
const destinations = computed(() => cycles.value && findDestinations(cycles.value, props.cycle));
const chosen = ref("");
/** Whether the user sent the form without a choice. */
const isMissing = ref(false);

const texts = computed(() => messages.value[props.task]);
const unfinished = computed(() => countUnfinishedItems(props.cycle.progress));
const options = computed<Record<string, string>>(() => {
  const { choose, none, option } = messages.value;
  const { period, states } = cycleTexts.value;
  const offered = (destinations.value ?? []).map(({ id, name, startDate, endDate, state }) => {
    const days = period(formatCalendarDate(startDate), formatCalendarDate(endDate));
    return [id, option(name, days, states[state])];
  });
  return {
    "": choose,
    ...(props.task === "close" ? { [NO_CYCLE]: none } : {}),
    ...Object.fromEntries(offered),
  };
});

/** What to tell the page once the dialog is closed and has given the focus back. */
let announce: (() => void) | undefined;

function isOvertaken(error: unknown): boolean {
  return (
    isRefusal(error, "CYCLE_NOT_ACTIVE") ||
    isRefusal(error, "CYCLE_NOT_CLOSED") ||
    isRefusal(error, "CYCLE_ALREADY_TRANSFERRED")
  );
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const hasChoice = Boolean(destinations.value?.length);
  isMissing.value = hasChoice && chosen.value === "";
  if (isMissing.value) return;
  const destinationId = !hasChoice || chosen.value === NO_CYCLE ? undefined : chosen.value;
  try {
    const closure = await props.send(destinationId);
    announce = () => emit("done", closure);
    isOpen.value = false;
  } catch (refusal) {
    if (isOvertaken(refusal)) {
      announce = () => emit("overtaken", refusal);
      isOpen.value = false;
      return;
    }
    if (rejectedFields(refusal).includes("destinationId")) {
      await reload();
      chosen.value = "";
      await nextTick();
    }
    throw refusal;
  }
});
/** What is wrong with the choice. Any other refusal concerns no field. */
const choiceError = computed(() => {
  if (isMissing.value) return messages.value.missing;
  return rejectedFields(error.value).includes("destinationId")
    ? describeCycleRefusal(error.value)
    : undefined;
});

watch(chosen, () => {
  error.value = undefined;
  isMissing.value = false;
});
watch(isOpen, (isOpening) => {
  if (!isOpening) return;
  chosen.value = "";
  error.value = undefined;
  isMissing.value = false;
  void reload();
});
const stopListening = onTabReturn(() => {
  if (isOpen.value) void reload();
});

/** It stays open while the request is on its way, so that the answer has a place. */
function toggle(isOpening: boolean): void {
  if (!isSubmitting.value) isOpen.value = isOpening;
}

function handleCloseFocus(event: Event): void {
  returnFocus(event);
  announce?.();
  announce = undefined;
}

onBeforeUnmount(() => {
  stopListening();
  isOpen.value = false;
});
</script>

<template>
  <Dialog :open="isOpen" @update:open="toggle">
    <DialogTrigger :class="buttonVariants({ size: 'sm', class: 'touch-target' })">
      {{ texts.open }}
    </DialogTrigger>
    <DialogContent @close-auto-focus="handleCloseFocus">
      <div class="space-y-2 pr-8">
        <DialogTitle class="wrap-anywhere">{{ texts.title(cycle.name) }}</DialogTitle>
        <DialogDescription>{{ texts.detail }}</DialogDescription>
      </div>
      <div class="space-y-1 text-sm">
        <p class="font-medium">{{ messages.unfinished(unfinished) }}</p>
        <p class="text-muted-foreground">{{ messages.hidden }}</p>
      </div>
      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <p v-else-if="!destinations" role="status" class="text-sm text-muted-foreground">
        {{ messages.loading }}
      </p>
      <!-- The API validates the choice, so the browser's own messages are turned off. -->
      <form v-else class="space-y-4" novalidate @submit.prevent="submit">
        <SelectField
          v-if="destinations.length > 0"
          v-model="chosen"
          :name="messages.destination"
          :options="options"
          :hint="task === 'close' ? messages.close.later : undefined"
          :error="choiceError"
        />
        <div v-else class="space-y-2 text-sm">
          <p>{{ messages.noOther }}</p>
          <p v-if="task === 'close'" class="text-muted-foreground">{{ messages.close.later }}</p>
          <NuxtLink
            :to="listPath"
            class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
          >
            {{ messages.plan }}
          </NuxtLink>
        </div>
        <CycleRefusal v-if="error && (!choiceError || destinations.length === 0)" :error="error" />
        <Button
          v-if="task === 'close' || destinations.length > 0"
          type="submit"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? texts.submitting : texts.submit }}
        </Button>
      </form>
    </DialogContent>
  </Dialog>
</template>
