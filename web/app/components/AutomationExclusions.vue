<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

/**
 * The places below that of a rule in which it does nothing. `exclude` and `include` change them, in a rule that
 * nobody saved yet or at the API, and throw what the API refused.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  /** The place of the rule. */
  place: AutomationRulePlace;
  exclusions: readonly AutomationRulePlace[];
  /** How many more there are that the user cannot open. */
  hiddenExclusions?: number;
  canEdit: boolean;
  /** When a change here is saved. */
  hint?: string;
  error?: string;
  exclude: (place: AutomationRulePlace) => Promise<void>;
  include: (place: AutomationRulePlace) => Promise<void>;
}>();

const messages = useMessages(automationMessages);
const { describeApiError } = useApiErrorMessages();
const { tree } = useWorkspaceTree();
const { namePlace } = useAutomationPlaces(() => props.workspace);
const heading = useTemplateRef("heading");
const addControls = useTemplateRef("addControls");
const titleId = useId();
const chosenId = ref("");
const isAdding = ref(false);
const addingError = shallowRef<unknown>();

/** What is below the place, without what is left out already together with something above it. */
const offered = computed(() => {
  const { value: current } = tree;
  if (!current) return [];
  const { kind, id } = props.place;
  const start = id ? current.find(id) : undefined;
  if (kind !== "workspace" && !start) return [];
  const excludedIds = new Set(props.exclusions.map((place) => place.id));
  return listEntries(current)
    .filter((entry) => {
      const way = current.ancestorsOf(entry.id).map((ancestor) => ancestor.id);
      const isBelow = kind === "workspace" || (id !== undefined && way.includes(id));
      return isBelow && ![entry.id, ...way].some((each) => excludedIds.has(each));
    })
    .flatMap((entry) =>
      // No rule is about a page.
      entry.isPathOnly || entry.kind === "page"
        ? []
        : [{ kind: entry.kind, id: entry.id, name: entry.name }],
    );
});
const options = computed<Record<string, string>>(() => ({
  "": messages.value.exclusions.chooseFirst,
  ...Object.fromEntries(offered.value.map((entry) => [entry.id, namePlace(entry)])),
}));

async function add(): Promise<void> {
  const entry = offered.value.find(({ id }) => id === chosenId.value);
  if (!entry || isAdding.value) return;
  isAdding.value = true;
  addingError.value = undefined;
  try {
    await props.exclude(entry);
    chosenId.value = "";
    await nextTick();
    // With the last place on offer, or the last one possible, the button that had the focus is gone.
    if (!addControls.value) heading.value?.focus();
  } catch (failure) {
    addingError.value = failure;
  } finally {
    isAdding.value = false;
  }
}

async function takeBack(place: AutomationRulePlace): Promise<void> {
  await props.include(place);
  await nextTick();
  // The button that had the focus is gone with its row.
  heading.value?.focus();
}

const addingProblem = computed(() => {
  if (addingError.value === undefined) return props.error;
  return isRefusal(addingError.value, "VALIDATION_FAILED")
    ? messages.value.exclusions.refused
    : describeApiError(addingError.value);
});
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-3xl space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" ref="heading" tabindex="-1" class="text-xl font-semibold">
        {{ messages.exclusions.title }}
      </h2>
      <p class="text-sm text-muted-foreground">{{ messages.exclusions.detail }}</p>
      <p v-if="canEdit && hint" class="text-sm text-muted-foreground">{{ hint }}</p>
    </div>

    <ul v-if="exclusions.length > 0" class="divide-y border-y text-sm">
      <li
        v-for="excluded in exclusions"
        :key="excluded.id"
        class="flex flex-wrap items-center justify-between gap-2 py-1.5"
      >
        <span class="min-w-0 font-medium wrap-anywhere">{{ namePlace(excluded) }}</span>
        <RowAction
          v-if="canEdit"
          :label="messages.exclusions.include"
          :subject="namePlace(excluded)"
          :run="() => takeBack(excluded)"
        />
      </li>
    </ul>
    <p v-else-if="!hiddenExclusions" class="text-sm">{{ messages.exclusions.none }}</p>
    <p v-if="hiddenExclusions" class="text-sm text-muted-foreground">
      {{ messages.list.hiddenExclusions(hiddenExclusions) }}
    </p>

    <template v-if="canEdit && exclusions.length < MOST_EXCLUSIONS">
      <p v-if="offered.length === 0 && chosenId === ''" class="text-sm text-muted-foreground">
        {{ messages.exclusions.nothingBelow }}
      </p>
      <div v-else ref="addControls" class="flex flex-wrap items-end gap-3">
        <SelectField
          v-model="chosenId"
          class="min-w-0 grow sm:max-w-xs"
          :name="messages.exclusions.choose"
          :options="options"
        />
        <Button
          type="button"
          variant="outline"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="!chosenId || isAdding"
          @click="add"
        >
          {{ messages.exclusions.add }}
        </Button>
      </div>
      <p v-if="addingProblem" role="alert" class="text-sm text-destructive">{{ addingProblem }}</p>
    </template>
  </section>
</template>
