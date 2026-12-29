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
const isIncomplete = ref(false);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const [itemId] = itemIds.value;
  const asked = event.value;
  outcomes.value = undefined;
  isIncomplete.value = !itemId || !isCompleteEvent(asked);
  if (!itemId || isIncomplete.value) return;
  const answer = await previewEvent(itemId, asked);
  // The user may have chosen something else while the request was on its way.
  if (itemIds.value[0] === itemId && event.value === asked) outcomes.value = answer;
});
watch([itemIds, event], () => {
  outcomes.value = undefined;
  error.value = undefined;
  isIncomplete.value = false;
});

const problem = computed(() => {
  const { incomplete, unavailable, invalid } = messages.value.event;
  if (isIncomplete.value) return incomplete;
  if (!error.value) return undefined;
  if (isRefusal(error.value, "NOT_FOUND") || isRefusal(error.value, "AUTH_FORBIDDEN")) {
    return unavailable;
  }
  return isRefusal(error.value, "VALIDATION_FAILED") ? invalid : describeApiError(error.value);
});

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
    <form class="space-y-4" novalidate @submit.prevent="submit">
      <WorkItemPicker
        v-model="itemIds"
        :workspace-id="workspace.id"
        :project-id="projectId"
        :label="messages.event.item"
        :most="1"
      />
      <AutomationEventFields
        v-model="event"
        :workspace-id="workspace.id"
        :place="place"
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
            v-for="{ rule, outcome } in outcomes"
            :key="rule.id"
            class="grid gap-x-4 gap-y-1 py-2 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]"
          >
            <div class="min-w-0 wrap-anywhere">
              <p v-if="rule.isHidden" class="font-medium">{{ messages.list.hidden.title }}</p>
              <NuxtLink
                v-else
                :to="`/${workspace.slug}/automation/${rule.id}`"
                class="rounded-sm font-medium underline underline-offset-4"
              >
                {{ rule.name }}
              </NuxtLink>
              <p class="text-muted-foreground">{{ messages.list.from(namePlace(rule.place)) }}</p>
            </div>
            <div class="flex gap-2">
              <component
                :is="findIcon(outcome)"
                aria-hidden="true"
                class="size-4 shrink-0"
                :class="outcome === 'matched' ? 'text-success' : 'text-muted-foreground'"
              />
              <div>
                <p class="font-medium">{{ messages.event.outcomes[outcome].label }}</p>
                <p class="text-muted-foreground">{{ messages.event.outcomes[outcome].detail }}</p>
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
