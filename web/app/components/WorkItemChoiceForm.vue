<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { subItemMessages } from "~/messages/subItems";

/**
 * Chooses a work item of the project for a place in the hierarchy, and sends that. Without `canEdit`, it
 * shows only a choice that can no longer be saved, until the user discards that.
 */
const props = defineProps<{
  workspaceId: string;
  projectId: string;
  texts: {
    open: string;
    item: string;
    submit: string;
    submitting: string;
    missing: string;
    permissionLost: string;
  };
  canEdit: boolean;
  isOffered: (item: WorkItem) => boolean;
  /** What else happens with the chosen work item. */
  describeEffect?: (item: WorkItem) => string | undefined;
  send: (item: WorkItem) => Promise<void>;
  explain: (error: unknown) => string | undefined;
}>();

const { $api } = useNuxtApp();
const messages = useMessages(subItemMessages);
const { describeApiError } = useApiErrorMessages();
const revealSection = useSectionReveal();
const formId = useId();
const frame = useTemplateRef("frame");

const isOpen = ref(false);
const chosen = shallowRef<WorkItem>();
/** Whether the user tried to send the form without a choice. */
const wasTried = ref(false);

const hasInput = computed(() => chosen.value !== undefined);
reportUnsavedEdits(hasInput);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const sent = chosen.value;
  if (!sent) return;
  try {
    await props.send(sent);
  } catch (refusal) {
    if (isVerdict(refusal)) await readAgain(sent);
    throw refusal;
  }
  // The user may have gone on while the request was on its way.
  if (chosen.value === sent) await close();
});
// While the choice is on its way, nobody knows whether it is lost.
const isInputLost = computed(() => !props.canEdit && hasInput.value && !isSubmitting.value);
watch(isInputLost, (isLost) => {
  if (isLost) void revealSection();
});
const problem = computed(
  () => error.value && (props.explain(error.value) ?? describeApiError(error.value)),
);

/** The choice can be from before somebody else's change, which the next request would run into again. */
async function readAgain(seen: WorkItem): Promise<void> {
  const params = { path: { workspaceId: props.workspaceId, itemId: seen.id } };
  try {
    const current = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}", { params }),
    );
    if (chosen.value === seen) chosen.value = current;
  } catch {
    // The reason of the refusal is what the user needs to know.
  }
}

function choose(item: WorkItem | undefined): void {
  chosen.value = item;
  // The reason was about the previous choice.
  error.value = undefined;
}

async function close(): Promise<void> {
  choose(undefined);
  wasTried.value = false;
  isOpen.value = false;
  await nextTick();
  (frame.value?.querySelector("button") ?? frame.value)?.focus();
}

async function handleSubmit(event: Event): Promise<void> {
  wasTried.value = true;
  if (chosen.value) return submit(event);
  await nextTick();
  frame.value?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
}
</script>

<template>
  <div ref="frame" tabindex="-1" class="max-w-full min-w-0 space-y-4 outline-none">
    <template v-if="canEdit">
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        :aria-expanded="isOpen"
        :aria-controls="formId"
        @click="isOpen = !isOpen"
      >
        {{ isOpen ? messages.close : texts.open }}
      </Button>
      <!-- Without the form, the next choice starts with an empty search. A choice keeps it. -->
      <form
        v-if="isOpen || hasInput"
        v-show="isOpen"
        :id="formId"
        class="w-lg max-w-full space-y-4 rounded-md border p-3"
        novalidate
        @submit.prevent="handleSubmit"
      >
        <WorkItemPicker
          :model-value="chosen ? [chosen.id] : []"
          :workspace-id="workspaceId"
          :project-id="projectId"
          :label="texts.item"
          :most="1"
          :is-offered="isOffered"
          :error="wasTried && !chosen ? texts.missing : undefined"
          @chosen="choose"
          @update:model-value="$event.length === 0 && choose(undefined)"
        />
        <p v-if="chosen && describeEffect?.(chosen)" class="text-sm wrap-anywhere">
          {{ describeEffect(chosen) }}
        </p>
        <Alert v-if="problem" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ problem }}</AlertDescription>
        </Alert>
        <Button
          type="submit"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? texts.submitting : texts.submit }}
        </Button>
      </form>
    </template>
    <LostInput
      v-else-if="isInputLost && chosen"
      :detail="texts.permissionLost"
      :input="nameWorkItem(chosen)"
      :discard-label="messages.discardInput"
      @discard="close"
    />
  </div>
</template>
