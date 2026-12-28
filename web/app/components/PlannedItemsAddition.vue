<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { plannedItemMessages } from "~/messages/plannedItems";
import { workItemMoveMessages } from "~/messages/workItemMoves";
import { workItemMessages } from "~/messages/workItems";

/**
 * Finds work items of a project that a plan does not have yet, chooses several, also from different pages, and
 * adds them at once, for `<PlannedItems>`. The search, the filter and the order are not in the address, because
 * that has those of the plan.
 */
const props = defineProps<{
  workspaceId: string;
  projectId: string;
  planId: string;
  planName: string;
  /** The field of a work item that holds the plan. */
  fieldKey: "cycles" | "modules";
  canAdd: boolean;
  findListName: (item: WorkItem) => string | undefined;
  /** Whether another button is the primary one of the page. */
  isSecondary: boolean;
  /** Calls `handleAdded` as soon as the API has added them, and ends once the page shows that. */
  add: (itemIds: readonly string[], handleAdded: () => void) => Promise<void>;
  explain: (error: unknown) => string;
}>();
defineSlots<{ refusal?(props: { error: unknown }): unknown }>();

const messages = useMessages(plannedItemMessages);
const itemTexts = useMessages(workItemMessages);
const selectionTexts = useMessages(workItemMoveMessages);
const id = useId();

const isOpen = ref(false);
/** Nothing is loaded before the user wants to add something. */
const wasOpened = ref(false);
function toggle(): void {
  isOpen.value = !isOpen.value;
  wasOpened.value = true;
}

const search = ref("");
const expression = shallowRef<WorkItemExpression>();
const sorts = shallowRef<readonly WorkItemSort[]>([]);
const { load, failure, problems } = useWorkItemQuery(
  props.workspaceId,
  () => ({
    place: { projectId: props.projectId },
    search: search.value,
    isArchived: false,
    expression: expression.value,
    sorts: sorts.value,
  }),
  { field: props.fieldKey, operator: "is_none_of", operands: [{ text: props.planId }] },
);

const pages = useTemplateRef("pages");
const items = shallowRef<readonly WorkItem[]>([]);
const { chosen, isChosen, isFull, setChosen, clear, refresh, goneKeys } = useWorkItemSelection(
  props.workspaceId,
  items,
);
const selectable = computed(() =>
  items.value.filter((item) => item.editableFields.includes(props.fieldKey)),
);
const hasInput = computed(() => chosen.value.length > 0);
reportUnsavedEdits(hasInput);
const isInputLost = computed(() => !props.canAdd && hasInput.value && !isSubmitting.value);

/** Whether the user wanted to add nothing. */
const isMissing = ref(false);
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  isMissing.value = !hasInput.value;
  if (isMissing.value) return;
  const sent = chosen.value;
  try {
    await props.add(
      sent.map((item) => item.id),
      () => setChosen(sent, false),
    );
  } catch (refusal) {
    // One that is gone would make every further attempt fail.
    await refresh();
    throw refusal;
  }
  // The pages before this one can have places left by what was added.
  await pages.value?.showFirstPage();
});

function choose(changed: readonly WorkItem[], isChosenNow: boolean): void {
  error.value = undefined;
  isMissing.value = false;
  setChosen(changed, isChosenNow);
}

const isPageChosen = computed({
  get: () => selectable.value.length > 0 && selectable.value.every((item) => isChosen(item.id)),
  set: (isChosenNow) => choose(selectable.value, isChosenNow),
});

function canChoose(item: WorkItem): boolean {
  return isChosen(item.id) || (selectable.value.includes(item) && !isFull.value);
}

function describe(item: WorkItem): string {
  const { estimate, locked } = messages.value.add;
  return [
    item.estimateLabel && estimate(item.estimateLabel),
    props.findListName(item),
    !selectable.value.includes(item) && locked,
  ]
    .filter(Boolean)
    .join(" · ");
}

const chosenNames = computed(() => chosen.value.map(nameWorkItem).join("\n"));

defineExpose({
  /** What the user chose and did not add yet, one name in each line. */
  chosenNames,
  /** Asks the API again, after the plan got other work items. */
  checkAgain: async () => pages.value?.checkAgain(),
});
</script>

<template>
  <LostInput
    v-if="isInputLost"
    :detail="messages.add.permissionLost"
    :input="chosenNames"
    :discard-label="messages.add.discard"
    @discard="clear"
  />
  <div v-else-if="canAdd" class="space-y-4">
    <Button
      type="button"
      variant="outline"
      class="touch-target"
      :aria-expanded="isOpen"
      :aria-controls="id"
      @click="toggle"
    >
      {{ isOpen ? messages.add.close : messages.add.open }}
    </Button>
    <div
      v-show="isOpen"
      :id="id"
      role="group"
      :aria-label="messages.add.choose(planName)"
      class="space-y-3 rounded-md border p-3"
    >
      <template v-if="wasOpened">
        <div class="space-y-1">
          <p class="text-sm font-medium wrap-anywhere">{{ messages.add.choose(planName) }}</p>
          <p class="max-w-3xl text-sm text-muted-foreground">{{ messages.add.hint }}</p>
        </div>
        <SearchForm
          v-model="search"
          :label="messages.add.search"
          :submit="itemTexts.list.search.submit"
        />
        <WorkItemQueryControls
          v-model:expression="expression"
          v-model:sorts="sorts"
          :workspace-id="workspaceId"
          :place="{ projectId }"
          :problems="problems"
          has-fixed-condition
        />
        <!-- In sight while the user goes through the list, as in every list of work items. -->
        <form
          class="space-y-2 bg-background py-2 text-sm"
          :class="{ 'sticky top-(--bar-height) z-5 border-b': hasInput }"
          @submit.prevent="submit"
        >
          <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
            <div v-if="selectable.length > 0" class="flex items-center gap-2">
              <Checkbox :id="`${id}-page`" v-model="isPageChosen" />
              <Label :for="`${id}-page`" class="touch-target font-normal">
                {{ selectionTexts.selection.choosePage }}
              </Label>
            </div>
            <p role="status">
              {{ selectionTexts.selection.count(chosen.length) }}
              <template v-if="isFull">
                {{ selectionTexts.selection.full(MOST_CHOSEN_ITEMS) }}
              </template>
              <template v-if="goneKeys.length > 0">
                {{ selectionTexts.selection.gone(goneKeys.join(", ")) }}
              </template>
            </p>
            <div class="flex flex-wrap gap-2">
              <Button
                type="submit"
                :variant="isSecondary ? 'outline' : 'default'"
                size="sm"
                class="touch-target aria-disabled:opacity-50"
                :aria-disabled="isSubmitting"
              >
                {{ isSubmitting ? messages.add.submitting : messages.add.submit }}
              </Button>
              <Button
                v-if="hasInput"
                type="button"
                variant="outline"
                size="sm"
                class="touch-target"
                @click="choose(chosen, false)"
              >
                {{ selectionTexts.selection.clear }}
              </Button>
            </div>
          </div>
          <p v-if="isMissing" role="alert" class="text-destructive">{{ messages.add.missing }}</p>
          <Alert v-if="error" variant="destructive">
            <CircleAlert aria-hidden="true" />
            <AlertDescription>
              <p>{{ explain(error) }}</p>
              <slot name="refusal" :error="error" />
            </AlertDescription>
          </Alert>
          <!-- They can be on other pages, or outside the filter by now. -->
          <details v-if="hasInput">
            <summary
              class="cursor-pointer rounded-sm py-1 font-medium max-md:py-3 pointer-coarse:py-3"
            >
              {{ messages.add.review }}
            </summary>
            <ul class="max-h-60 divide-y overflow-y-auto border-y">
              <li
                v-for="item in chosen"
                :key="item.id"
                class="flex items-center justify-between gap-3 py-1"
              >
                <span class="min-w-0 wrap-anywhere">{{ nameWorkItem(item) }}</span>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  class="touch-target"
                  :aria-label="`${messages.add.takeBack}: ${nameWorkItem(item)}`"
                  @click="choose([item], false)"
                >
                  {{ messages.add.takeBack }}
                </Button>
              </li>
            </ul>
          </details>
        </form>
        <PagedList
          ref="pages"
          :name="`workspace:${workspaceId}:${fieldKey}:${planId}:candidates`"
          :load="load"
          :empty="search || expression ? itemTexts.list.noMatch.active : messages.add.none"
          refresh-on-return
          @shown="items = $event"
          @failed="failure = $event"
        >
          <template v-if="problems" #failure><WorkItemQueryRefusal /></template>
          <template #summary="{ total }">
            <p v-if="total > 0" role="status" class="text-sm text-muted-foreground">
              {{ itemTexts.list.total(total) }}
            </p>
          </template>
          <template #rows="{ items: rows }">
            <ul class="divide-y border-y text-sm">
              <li v-for="item in rows" :key="item.id" class="flex items-start gap-3 py-2">
                <Checkbox
                  :id="`${id}-${item.id}`"
                  class="mt-0.5 max-md:mt-3.5 pointer-coarse:mt-3.5"
                  :model-value="isChosen(item.id)"
                  :disabled="!canChoose(item)"
                  :aria-describedby="`${id}-${item.id}-details`"
                  @update:model-value="choose([item], $event)"
                />
                <div class="min-w-0 flex-1 space-y-1">
                  <Label
                    :for="`${id}-${item.id}`"
                    class="touch-target text-sm leading-5 font-medium wrap-anywhere"
                  >
                    {{ nameWorkItem(item) }}
                  </Label>
                  <p
                    :id="`${id}-${item.id}-details`"
                    class="flex flex-wrap gap-x-3 text-muted-foreground"
                  >
                    <WorkItemStatus :status="item.status" class="text-foreground" />
                    <span class="min-w-0 wrap-anywhere">{{ describe(item) }}</span>
                  </p>
                </div>
              </li>
            </ul>
          </template>
        </PagedList>
      </template>
    </div>
  </div>
</template>
