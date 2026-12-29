<script setup lang="ts">
import { CircleAlert, TriangleAlert } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { workItemEditMessages } from "~/messages/workItemEdits";

/**
 * The dialog that makes the same changes to `items`, all or none. Open it with `showDialog("edit-items")`.
 * A refusal leaves everything as it was, the choices of the user too, and names each work item that stops the
 * change. The user goes on without those, or loads their present state. Keep it on the page.
 */
const props = defineProps<{
  workspaceId: string;
  place: QueryPlace;
  items: readonly WorkItem[];
  /** Whether input in the open work item is not saved, and what to tell the user about it. */
  hasUnsavedInput: boolean;
  unsavedText: string;
  finishSaving: () => Promise<void>;
  refresh: (itemIds: readonly string[]) => Promise<void>;
  finish: (outcome: EditOutcome, leftOut: readonly WorkItem[]) => void;
}>();
/** The user goes on without these. */
const emit = defineEmits<{ leaveOut: [items: readonly WorkItem[]] }>();

const messages = useMessages(workItemEditMessages);
const { describeApiError } = useApiErrorMessages();
const { useDialogModel, returnFocus } = useFrameDialogs();
const { nameProperty, describeProperty, canEditProperty } = useWorkItemContext();
const { fields } = useWorkItemQueryFields(props.workspaceId);
const explain = useWorkItemEditRefusals(props.workspaceId);
const isOpen = useDialogModel("edit-items");
const submitButton = useTemplateRef("submitButton");
const body = useTemplateRef("body");
const refusalBox = useTemplateRef("refusalBox");

const changes = shallowRef<readonly BulkChange[]>([]);
/** Whether the user tried it, so that what is missing is marked. */
const wasTried = ref(false);
/** What the user changes together with a status whose approval that ends. */
const endangeringProperties = useBulkEditApprovals(
  props.workspaceId,
  () => props.items,
  () => changes.value,
);
/** Where the refused work items were to go. */
const newStatusId = computed(() => {
  const { value } = changes.value.find(({ property }) => property === "status") ?? {};
  return typeof value === "string" ? value : "";
});
/** Those that the user went on without, for the outcome. */
let leftOut: readonly WorkItem[] = [];

const { isRunning, refusals, error, refreshedIds, forgetRefusals, run, loadPresent } =
  useWorkItemBulkEdit(props.workspaceId, {
    readItems: () => props.items,
    finishSaving: () => props.finishSaving(),
    hasUnsavedInput: () => props.hasUnsavedInput,
    refresh: (itemIds) => props.refresh(itemIds),
    finish: (outcome) => props.finish(outcome, leftOut),
  });

const customFields = computed(() => fields.value?.flatMap(({ custom }) => custom ?? []) ?? []);
const editable = computed(() => {
  const custom = customFields.value.filter(fitsBulkEdit).map(({ key }) => key);
  return [...BULK_PROPERTIES, ...custom].filter((key) =>
    props.items.some((item) => isEditableInBulk(item, key, canEditProperty)),
  );
});
const unused = computed(() =>
  editable.value.filter((key) => !changes.value.some(({ property }) => property === key)),
);
const options = computed<Record<string, string>>(() => {
  const { choose, chooseAnother } = messages.value;
  return {
    "": changes.value.length > 0 ? chooseAnother : choose,
    ...Object.fromEntries(unused.value.map((key) => [key, nameProperty(key)])),
  };
});
/** The API tells nothing about custom fields that no column shows. */
const hasHiddenFields = computed(() =>
  customFields.value.some(
    (field) =>
      fitsBulkEdit(field) && props.items.every((item) => !(field.key in (item.customFields ?? {}))),
  ),
);
const commonPlace = computed(() => findCommonPlace(props.items, props.place));

const remaining = computed(() => {
  const refusedIds = refusals.value.map(({ item }) => item.id);
  return props.items.filter(({ id }) => !refusedIds.includes(id));
});
const canConfirm = computed(
  () => refusals.value.length > 0 && refusals.value.every(awaitsConfirmation),
);
const isBlocked = computed(() => wasTried.value && props.hasUnsavedInput && !isRunning.value);
/** What the work items have now that somebody else changed. */
const presentValues = computed(() =>
  props.items
    .filter(({ id }) => refreshedIds.value.includes(id))
    .flatMap((item) =>
      changes.value.map(({ property }) => {
        const { loadedValue, noValue } = messages.value;
        const text = describeProperty(item, property) ?? noValue;
        return loadedValue(item.key, nameProperty(property), text);
      }),
    ),
);

async function add(property: string): Promise<void> {
  const [mode] = listBulkModes(property);
  if (!property || !mode) return;
  forgetRefusals();
  wasTried.value = false;
  changes.value = [...changes.value, { property, mode, value: null }];
  await nextTick();
  body.value
    ?.querySelector<HTMLElement>("[data-change]:last-of-type :is(select, input, textarea)")
    ?.focus();
}

function edit(edited: BulkChange): void {
  changes.value = changes.value.map((change) =>
    change.property === edited.property ? edited : change,
  );
}

async function drop(dropped: string): Promise<void> {
  changes.value = changes.value.filter(({ property }) => property !== dropped);
  await nextTick();
  body.value?.querySelector<HTMLElement>("[data-add] select")?.focus();
}

async function submit(isConfirmed = false): Promise<void> {
  if (isRunning.value) return;
  wasTried.value = true;
  // The button of a refusal goes with it.
  submitButton.value?.focus();
  if (changes.value.length === 0 || !changes.value.every(isCompleteChange)) return;
  if (!(await run(changes.value, isConfirmed))) {
    await nextTick();
    // On a small screen, the reasons can be below what is in sight.
    refusalBox.value?.scrollIntoView({ block: "nearest" });
    return;
  }
  isOpen.value = false;
  reset();
}

async function goOn(): Promise<void> {
  leftOut = [...leftOut, ...refusals.value.map(({ item }) => item)];
  emit("leaveOut", leftOut);
  await nextTick();
  await submit();
}

async function load(): Promise<void> {
  submitButton.value?.focus();
  await loadPresent();
}

/** It stays open while it runs, so that the user learns what came of it. */
function toggle(isOpening: boolean): void {
  if (!isRunning.value) isOpen.value = isOpening;
}

// The values belong to the choice of work items, and end with it.
watch(
  () => props.items.length,
  (count) => {
    if (count === 0) reset();
  },
);
function reset(): void {
  changes.value = [];
  wasTried.value = false;
  leftOut = [];
  forgetRefusals();
}
watch(isOpen, (isOpening) => {
  if (isOpening) leftOut = [];
});

onBeforeUnmount(() => {
  isOpen.value = false;
});
</script>

<template>
  <Dialog :open="isOpen" @update:open="toggle">
    <DialogContent class="max-w-xl" @close-auto-focus="returnFocus">
      <div class="space-y-2 pr-8">
        <DialogTitle>{{ messages.title(items.length) }}</DialogTitle>
        <DialogDescription>{{ messages.detail }}</DialogDescription>
      </div>
      <ChosenWorkItems :items="items" />
      <p v-if="editable.length === 0" role="status" class="text-sm">
        {{ messages.nothingEditable }}
      </p>
      <form v-else ref="body" class="grid gap-4" novalidate @submit.prevent="submit()">
        <WorkItemBulkChange
          v-for="change in changes"
          :key="change.property"
          data-change
          :model-value="change"
          :workspace-id="workspaceId"
          :place="commonPlace"
          :items="items"
          :name="nameProperty(change.property)"
          :custom="customFields.find(({ key }) => key === change.property)"
          :is-missing="wasTried && !isCompleteChange(change)"
          @update:model-value="edit"
          @drop="drop(change.property)"
        />
        <SelectField
          v-if="unused.length > 0"
          data-add
          model-value=""
          :name="messages.add"
          :options="options"
          :hint="hasHiddenFields ? messages.hiddenFields : undefined"
          :error="wasTried && changes.length === 0 ? messages.missingChange : undefined"
          @update:model-value="add"
        />
        <Alert v-if="endangeringProperties.length > 0" variant="warning">
          <TriangleAlert aria-hidden="true" />
          <AlertDescription>
            {{ messages.endsApproval(endangeringProperties.map(nameProperty).join(", ")) }}
          </AlertDescription>
        </Alert>
        <Alert v-if="isBlocked" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ unsavedText }}</AlertDescription>
        </Alert>
        <p v-if="error" role="alert" class="text-sm text-destructive">
          {{ describeApiError(error) }}
        </p>
        <div
          v-if="refusals.length > 0"
          ref="refusalBox"
          class="space-y-3 rounded-lg border border-destructive p-3"
        >
          <div role="alert" class="space-y-2 text-sm">
            <p class="font-medium text-destructive">{{ messages.refused(refusals.length) }}</p>
            <ul class="max-h-60 list-disc space-y-1 overflow-y-auto pl-5">
              <li v-for="refusal in refusals" :key="refusal.item.id" class="wrap-anywhere">
                <span class="font-medium">{{ refusal.item.key }}</span>:
                {{ explain(refusal).join(" ") }}
                <!-- The changes stay in the dialog, which the user can open again. -->
                <RequiredApprovalLink
                  v-if="newStatusId && findLackingApproval(refusal)"
                  :item-key="refusal.item.key"
                  :to-status-id="newStatusId"
                  :state="findLackingApproval(refusal)?.approvalState"
                  class="mt-1"
                  @click="isOpen = false"
                />
              </li>
            </ul>
          </div>
          <div class="flex flex-wrap gap-2">
            <Button
              v-if="canConfirm"
              type="button"
              variant="outline"
              size="sm"
              class="h-auto touch-target min-h-7 whitespace-normal"
              @click="submit(true)"
            >
              {{ messages.confirm }}
            </Button>
            <Button
              v-if="refusals.some(isStaleRefusal)"
              type="button"
              variant="outline"
              size="sm"
              class="h-auto touch-target min-h-7 whitespace-normal"
              @click="load"
            >
              {{ messages.loadPresent }}
            </Button>
            <Button
              v-if="remaining.length > 0"
              type="button"
              variant="outline"
              size="sm"
              class="h-auto touch-target min-h-7 whitespace-normal"
              @click="goOn"
            >
              {{ messages.goOn(remaining.length) }}
            </Button>
          </div>
        </div>
        <div role="status" class="space-y-1 text-sm empty:hidden">
          <template v-if="refreshedIds.length > 0">
            <p>{{ messages.loaded }}</p>
            <ul class="list-disc pl-5">
              <li v-for="text in presentValues" :key="text" class="wrap-anywhere">{{ text }}</li>
            </ul>
          </template>
        </div>
        <button
          ref="submitButton"
          type="submit"
          :class="buttonVariants()"
          class="touch-target justify-self-start aria-disabled:opacity-50"
          :aria-disabled="isRunning"
        >
          {{ isRunning ? messages.submitting : messages.submit(items.length) }}
        </button>
      </form>
    </DialogContent>
  </Dialog>
</template>
