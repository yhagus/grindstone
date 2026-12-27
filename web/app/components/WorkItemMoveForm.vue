<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemMoveMessages } from "~/messages/workItemMoves";

/** Chooses the list for `<WorkItemMove>`, shows what the move changes and asks for what it needs. */
const props = defineProps<{
  move: WorkItemMove;
  items: readonly WorkItem[];
  explain: (error: unknown) => string;
}>();

const messages = useMessages(workItemMoveMessages);
const { tree } = useWorkspaceTree();
const { namePlace } = useTreeNames();
const {
  destinations,
  destinationId,
  isDestinationLost,
  preview,
  isLoading,
  failure,
  decisions,
  wasTried,
  isSubmitting,
  error,
} = props.move;

const destinationNames = computed<Record<string, string>>(() => {
  const { value: openTree } = tree;
  if (!openTree) return {};
  const names = destinations.value.map((list) => [list.id, namePlace(openTree, list)]);
  return { "": messages.value.chooseDestination, ...Object.fromEntries(names) };
});
const destination = computed(() => destinations.value.find(({ id }) => id === destinationId.value));
const destinationError = computed(() => {
  if (isDestinationLost.value) return messages.value.destinationLost;
  const isMissing = wasTried.value && !destinationId.value && !isSubmitting.value;
  return isMissing ? messages.value.destinationMissing : undefined;
});

const problem = computed(() => {
  if (failure.value) return props.explain(failure.value);
  if (!error.value) return undefined;
  const refusedKeys = listRefusedFieldKeys(rejectedFields(error.value));
  const shownKeys = preview.value?.fields.map(({ field }) => field.key) ?? [];
  const isExplainedBeside =
    refusedKeys.length > 0 && refusedKeys.every((key) => shownKeys.includes(key));
  return isExplainedBeside ? undefined : props.explain(error.value);
});
/** What the user confirms. It is out of reach while the preview is not the current one. */
const isReady = computed(
  () =>
    !isSubmitting.value && !isLoading.value && (preview.value !== undefined || !destination.value),
);
</script>

<template>
  <div class="min-w-0 space-y-6">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>
        <p>{{ problem }}</p>
        <Button
          v-if="failure"
          type="button"
          variant="outline"
          size="sm"
          class="mt-2 touch-target text-foreground"
          @click="move.reload"
        >
          {{ messages.tryAgain }}
        </Button>
      </AlertDescription>
    </Alert>
    <p v-if="destinations.length === 0 && !isSubmitting" role="status" class="text-sm">
      {{ messages.noDestination }}
    </p>
    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form v-else class="min-w-0 space-y-6" novalidate @submit.prevent="move.submit">
      <details v-if="items.length > 1" class="text-sm">
        <summary class="cursor-pointer rounded-sm py-1 font-medium max-md:py-3 pointer-coarse:py-3">
          {{ messages.chosenItems(items.length) }}
        </summary>
        <ul class="divide-y border-y">
          <li v-for="item in items" :key="item.id" class="py-2 wrap-anywhere">
            {{ nameWorkItem(item) }}
          </li>
        </ul>
      </details>
      <!-- Another list would not hear of a move that is on its way. -->
      <fieldset :disabled="isSubmitting" class="min-w-0">
        <SelectField
          v-model="destinationId"
          :name="messages.destination"
          :options="destinationNames"
          :hint="items.length > 1 ? messages.destinationHintMany : messages.destinationHint"
          :error="destinationError"
        />
      </fieldset>

      <template v-if="destination">
        <WorkItemMoveEffects :items="items" :destination="destination" />
        <p role="status" class="text-sm" :class="{ 'sr-only': !isLoading }">
          {{ isLoading ? messages.loading : "" }}
        </p>
        <fieldset v-if="preview" :disabled="isSubmitting" class="min-w-0 space-y-6">
          <WorkItemMoveMappings
            v-if="preview.statuses.length > 0"
            :model-value="decisions.statuses"
            kind="statuses"
            :mappings="preview.statuses"
            :was-tried="wasTried"
            @update:model-value="decisions = { ...decisions, statuses: $event }"
          />
          <WorkItemMoveMappings
            v-if="preview.types.length > 0"
            :model-value="decisions.types"
            kind="types"
            :mappings="preview.types"
            :was-tried="wasTried"
            @update:model-value="decisions = { ...decisions, types: $event }"
          />
          <WorkItemMoveValues
            v-if="preview.fields.length > 0"
            :model-value="decisions.values"
            :fields="preview.fields"
            :list-id="destination.id"
            :was-tried="wasTried"
            :is-refused="move.isValueRefused"
            @update:model-value="decisions = { ...decisions, values: $event }"
          />
          <WorkItemMoveLosses
            v-if="hasMoveLoss(preview.impact)"
            :model-value="decisions.acceptedRevision === preview.impact.revision"
            :impact="preview.impact"
            :was-tried="wasTried"
            @update:model-value="
              decisions = {
                ...decisions,
                acceptedRevision: $event ? preview.impact.revision : undefined,
              }
            "
          />
          <p v-if="needsNoDecision(preview)" role="status" class="text-sm">
            {{ messages.noDecision }}
          </p>
          <p v-else class="text-sm text-muted-foreground">{{ messages.counted }}</p>
        </fieldset>
      </template>

      <div class="flex flex-wrap gap-2">
        <Button
          type="submit"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="!isReady"
        >
          {{ isSubmitting ? messages.submitting : messages.submit }}
        </Button>
        <Button
          v-if="move.hasDecisions.value && !isSubmitting"
          type="button"
          variant="outline"
          class="touch-target"
          @click="move.discardDecisions"
        >
          {{ messages.startOver }}
        </Button>
      </div>
    </form>
  </div>
</template>
