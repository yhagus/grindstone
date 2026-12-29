<script setup lang="ts">
import { Ban, CircleCheck, CircleDashed } from "@lucide/vue";

import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

/**
 * Tells what each rule would do about an event of one work item, and why, without running anything. The work
 * items on offer are those of the project of `place`, or of the whole workspace.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  place: AutomationPlace;
  /** The rules that apply in `place`. An answer from before a change of them goes. */
  rules: readonly AutomationRule[];
}>();

const messages = useMessages(automationMessages);
const { describeApiError } = useApiErrorMessages();
const { previewEvent } = useAutomationRequests(props.workspace.id);
const { namePlace } = useAutomationPlaces(() => props.workspace);
const { tree } = useWorkspaceTree();
const titleId = useId();
const projectId = computed(() =>
  props.place.kind === "workspace" ? undefined : tree.value?.find(props.place.id)?.projectId,
);

const itemIds = ref<readonly string[]>([]);
const event = shallowRef<AutomationEvent>({ kind: "work_item.created" });
const outcomes = shallowRef<AutomationOutcome[]>();

const chosenItem = shallowRef<WorkItem>();
/** The work item can be in another list with other statuses than those of the open place. */
const eventPlace = computed((): AutomationPlace => {
  const { value: item } = chosenItem;
  return item && itemIds.value.includes(item.id) ? { kind: "list", id: item.listId } : props.place;
});

/** What the user last tried to check. Each part is marked until it is another one. */
const attempt = shallowRef<{ itemIds: readonly string[]; event: AutomationEvent }>();
const itemError = computed(() =>
  attempt.value?.itemIds === itemIds.value && itemIds.value.length === 0
    ? messages.value.event.chooseItem
    : undefined,
);
/** An empty text stands for the whole event. */
const eventProblems = computed(() =>
  attempt.value?.event === event.value && !isCompleteEvent(event.value) ? [""] : [],
);
const isIncomplete = computed(
  () => itemError.value !== undefined || eventProblems.value.length > 0,
);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const [itemId] = itemIds.value;
  if (!itemId) return;
  const asked = event.value;
  const { rules } = props;
  outcomes.value = undefined;
  const answer = await previewEvent(itemId, asked);
  // The user may have chosen something else or changed a rule while the request was on its way.
  const isCurrent =
    itemIds.value[0] === itemId && event.value === asked && isSame(rules, props.rules);
  if (isCurrent) outcomes.value = answer;
});

async function handleSubmit(submission: Event): Promise<void> {
  const form = submission.currentTarget;
  attempt.value = { itemIds: itemIds.value, event: event.value };
  if (!isIncomplete.value) return submit(submission);
  await nextTick();
  if (form instanceof HTMLFormElement) focusFirstInvalidField(form);
}

function clearAnswer(): void {
  outcomes.value = undefined;
  error.value = undefined;
}
watch([itemIds, event], clearAnswer);
watch(
  () => props.rules,
  (rules, former) => {
    if (!isSame(rules, former)) clearAnswer();
  },
);

const problem = computed(() => {
  const { incomplete, unavailable, invalid } = messages.value.event;
  if (isIncomplete.value) return incomplete;
  if (!error.value) return undefined;
  if (isRefusal(error.value, "NOT_FOUND") || isRefusal(error.value, "AUTH_FORBIDDEN")) {
    return unavailable;
  }
  return isRefusal(error.value, "VALIDATION_FAILED") ? invalid : describeApiError(error.value);
});

function describeOutcome({ outcome }: AutomationOutcome): { label: string; detail: string } {
  return messages.value.event.outcomes[outcome] ?? messages.value.event.unknownOutcome;
}

function findIcon(outcome: AutomationOutcome["outcome"]) {
  if (outcome === "matched") return CircleCheck;
  return outcome === "excluded" || outcome === "disabled" ? Ban : CircleDashed;
}
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-3xl space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.event.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.event.detail }}</p>
    </div>
    <form class="space-y-4" novalidate @submit.prevent="handleSubmit">
      <WorkItemPicker
        v-model="itemIds"
        :workspace-id="workspace.id"
        :project-id="projectId"
        :label="messages.event.item"
        :most="1"
        :error="itemError"
        @chosen="chosenItem = $event"
      />
      <AutomationEventFields
        :key="eventPlace.id"
        v-model="event"
        :workspace-id="workspace.id"
        :place="eventPlace"
        :problems="eventProblems"
        :any-status="messages.event.presentStatus"
      />
      <p v-if="problem" role="alert" class="text-sm text-destructive">{{ problem }}</p>
      <Button
        type="submit"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.event.submitting : messages.event.submit }}
      </Button>
    </form>

    <div role="status" class="space-y-3 text-sm">
      <template v-if="outcomes">
        <p class="font-medium">
          {{ outcomes.length > 0 ? messages.event.results : messages.event.noRules }}
        </p>
        <ul v-if="outcomes.length > 0" class="divide-y border-y">
          <li
            v-for="answer in outcomes"
            :key="answer.rule.id"
            class="grid gap-x-4 gap-y-1 py-2 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]"
          >
            <div class="min-w-0 wrap-anywhere">
              <p v-if="answer.rule.isHidden" class="font-medium">
                {{ messages.list.hidden.title }}
              </p>
              <NuxtLink
                v-else
                :to="`/${workspace.slug}/automation/${answer.rule.id}`"
                class="rounded-sm font-medium underline underline-offset-4"
              >
                {{ answer.rule.name }}
              </NuxtLink>
              <p class="text-muted-foreground">
                {{ messages.list.from(namePlace(answer.rule.place)) }}
              </p>
            </div>
            <div class="flex gap-2">
              <component
                :is="findIcon(answer.outcome)"
                aria-hidden="true"
                class="size-4 shrink-0"
                :class="answer.outcome === 'matched' ? 'text-success' : 'text-muted-foreground'"
              />
              <div>
                <p class="font-medium">{{ describeOutcome(answer).label }}</p>
                <p class="text-muted-foreground">{{ describeOutcome(answer).detail }}</p>
              </div>
            </div>
          </li>
        </ul>
        <p class="text-muted-foreground">
          {{ messages.event.presentState }} {{ messages.event.nothingRun }}
        </p>
      </template>
    </div>
  </section>
</template>
