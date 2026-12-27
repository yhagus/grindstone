<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { transitionMessages } from "~/messages/transitions";

/**
 * Which roles have which transitions of the open workflow. With `canGrant`, all edits are saved together.
 * The API refuses an edit that started before somebody else's change. The matrix then shows the current
 * grants with the edits on top, and the user decides whether to save them.
 */
const props = defineProps<{
  workflow: Workflow;
  grants: TransitionGrants;
  canGrant: boolean;
  /** Whether the user is the owner, who needs another explanation of the limits. */
  isOwner: boolean;
  /** Ends once `workflow` and `grants` show the state after the change, also after a refusal. */
  save: (changes: TransitionGrantChange[]) => Promise<void>;
}>();

/** What stands for one role and one transition. */
interface MatrixCell {
  key: string;
  role: TransitionGrants["roles"][number];
  transition: NamedTransition;
}

/** How many transitions are shown at first, and with each request for more. */
const ROWS_AT_ONCE = 50;

const route = useRoute();
const messages = useMessages(transitionMessages);
const { describeApiError } = useApiErrorMessages();
const { describeConditions } = useTransitionTexts();
const tableNoteId = useId();
const filterTitleId = useId();
const bulkTitleId = useId();
const bulkHintId = useId();
const bulkConditionsId = useId();

const transitions = computed(() => listTransitions(props.workflow));

function toCells(roles: TransitionGrants["roles"], rows: readonly NamedTransition[]): MatrixCell[] {
  return rows.flatMap((transition) =>
    roles.map((role) => ({ key: toKey(role.id, transition.id), role, transition })),
  );
}

function toKey(roleId: string, transitionId: string): string {
  return `${roleId}:${transitionId}`;
}

/** The conditions of every role for every transition, as `toConditionChoice()` writes them. */
const stored = computed<Record<string, string>>(() => {
  const granted = new Map(
    props.grants.grants.map(({ roleId, transitionId, conditions }) => [
      toKey(roleId, transitionId),
      toConditionChoice(conditions),
    ]),
  );
  const cells = toCells(props.grants.roles, transitions.value);
  return Object.fromEntries(cells.map(({ key }) => [key, granted.get(key) ?? ""]));
});
const {
  content,
  edits,
  isEdited,
  contested,
  isContested,
  save: saveEdits,
  discard,
} = useRebasedEdit(() => stored.value);
// Without the permission, nobody could save them.
reportUnsavedEdits(computed(() => props.canGrant && isEdited.value));
const editCount = computed(() => Object.keys(edits.value).length);
const hasTooManyEdits = computed(() => editCount.value > MOST_GRANT_CHANGES);

/** A status that a link to the page names, such as the one from a transition in the designer. */
function readStatusFromLink(value: unknown): string {
  return props.workflow.statuses.some(({ id }) => id === value) ? String(value) : "";
}

const shownRoleId = ref("");
const fromStatusId = ref(readStatusFromLink(route.query.from));
const toStatusId = ref(readStatusFromLink(route.query.to));
const mostRows = ref(ROWS_AT_ONCE);

const roleOptions = computed<Record<string, string>>(() => ({
  "": messages.value.matrix.everyRole,
  ...Object.fromEntries(props.grants.roles.map(({ id, name }) => [id, name])),
}));
const statusOptions = computed<Record<string, string>>(() => ({
  "": messages.value.matrix.everyStatus,
  ...Object.fromEntries(props.workflow.statuses.map(({ id, name }) => [id, name])),
}));

const matchingRoles = computed(() =>
  props.grants.roles.filter(({ id }) => !shownRoleId.value || id === shownRoleId.value),
);
const matchingTransitions = computed(() =>
  transitions.value.filter(
    ({ from, to }) =>
      (!fromStatusId.value || from.id === fromStatusId.value) &&
      (!toStatusId.value || to.id === toStatusId.value),
  ),
);
const matchingCells = computed(() => toCells(matchingRoles.value, matchingTransitions.value));
const rows = computed(() =>
  matchingTransitions.value.slice(0, mostRows.value).map((transition) => ({
    transition,
    cells: toCells(matchingRoles.value, [transition]),
  })),
);
const hiddenRowCount = computed(() => matchingTransitions.value.length - rows.value.length);

const bulkChoice = ref(toConditionChoice(["ALL"]));
/** How many permissions the last change of several at once set. */
const bulkCount = ref<number>();
const bulkResult = computed(() => {
  if (bulkCount.value === undefined) return "";
  const { done, same } = messages.value.matrix.bulk;
  return bulkCount.value > 0 ? done(bulkCount.value) : same;
});
const wasSaved = ref(false);

watch([shownRoleId, fromStatusId, toStatusId], () => {
  mostRows.value = ROWS_AT_ONCE;
  bulkCount.value = undefined;
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value || hasTooManyEdits.value) return;
  wasSaved.value = false;
  bulkCount.value = undefined;
  await saveEdits((edited) => props.save(toChanges(edited)));
  wasSaved.value = true;
});
const problem = computed(() => {
  const { tooMany, changedMeanwhile, delegationExceeded, delegationExceededOwner, gone, roleFull } =
    messages.value.matrix;
  if (hasTooManyEdits.value) return tooMany(editCount.value, MOST_GRANT_CHANGES);
  if (isRefusal(error.value, "ROLE_CHANGED")) return changedMeanwhile;
  if (isRefusal(error.value, "DELEGATION_EXCEEDED")) {
    return props.isOwner ? delegationExceededOwner : delegationExceeded;
  }
  const rejected = rejectedFields(error.value);
  if (rejected.some((field) => field.endsWith(".conditions"))) return roleFull;
  if (rejected.length > 0) return gone;
  if (error.value) return describeApiError(error.value);
  return isContested.value ? changedMeanwhile : undefined;
});

function toChanges(edited: Partial<Record<string, string>>): TransitionGrantChange[] {
  return toCells(props.grants.roles, transitions.value).flatMap(({ key, role, transition }) => {
    const choice = edited[key];
    if (choice === undefined) return [];
    return [
      {
        roleId: role.id,
        transitionId: transition.id,
        conditions: readConditionChoice(choice),
        expectedConditions: readConditionChoice(stored.value[key] ?? ""),
      },
    ];
  });
}

function setCells(changed: Record<string, string>): void {
  content.value = { ...content.value, ...changed };
  wasSaved.value = false;
  error.value = undefined;
}

function handleCellChange(key: string, choice: string): void {
  setCells({ [key]: choice });
  bulkCount.value = undefined;
}

function setMatchingCells(): void {
  const different = matchingCells.value.filter(
    ({ key }) => content.value[key] !== bulkChoice.value,
  );
  setCells(Object.fromEntries(different.map(({ key }) => [key, bulkChoice.value])));
  bulkCount.value = different.length;
}

function handleDiscard(): void {
  discard();
  error.value = undefined;
  bulkCount.value = undefined;
}

function describeChoice(choice: string | undefined): string {
  return describeConditions(readConditionChoice(choice ?? ""));
}
</script>

<template>
  <form class="space-y-8" novalidate @submit.prevent="submit">
    <div role="group" :aria-labelledby="filterTitleId" class="max-w-3xl space-y-3">
      <h2 :id="filterTitleId" class="font-semibold">{{ messages.matrix.filters }}</h2>
      <div class="grid gap-4 sm:grid-cols-3">
        <SelectField v-model="shownRoleId" :name="messages.matrix.role" :options="roleOptions" />
        <SelectField v-model="fromStatusId" :name="messages.matrix.from" :options="statusOptions" />
        <SelectField v-model="toStatusId" :name="messages.matrix.to" :options="statusOptions" />
      </div>
    </div>

    <div
      v-if="canGrant && matchingCells.length > 0"
      role="group"
      :aria-labelledby="bulkTitleId"
      :aria-describedby="bulkHintId"
      class="max-w-3xl space-y-3"
    >
      <div class="space-y-1">
        <h2 :id="bulkTitleId" class="font-semibold">{{ messages.matrix.bulk.title }}</h2>
        <p :id="bulkHintId" class="text-sm text-muted-foreground">
          {{ messages.matrix.bulk.hint }}
        </p>
      </div>
      <div class="flex flex-wrap items-end gap-3">
        <div class="grid max-w-full gap-2">
          <Label :for="bulkConditionsId">{{ messages.matrix.bulk.conditions }}</Label>
          <TransitionConditionSelect
            :id="bulkConditionsId"
            v-model="bulkChoice"
            can-be-none
            class="max-w-full"
          />
        </div>
        <Button type="button" variant="outline" class="touch-target" @click="setMatchingCells">
          {{ messages.matrix.bulk.submit(matchingCells.length) }}
        </Button>
      </div>
      <p role="status" :class="bulkResult ? 'text-sm' : 'sr-only'">{{ bulkResult }}</p>
    </div>

    <div class="space-y-3">
      <p v-if="rows.length === 0" role="status">{{ messages.matrix.noResults }}</p>
      <template v-else>
        <p :id="tableNoteId" class="text-sm text-muted-foreground">
          {{ messages.matrix.shown(rows.length, transitions.length) }}
        </p>
        <!-- On a narrow screen, each transition is a block with a line for each role. -->
        <div
          role="region"
          tabindex="0"
          :aria-label="messages.matrix.table"
          :aria-describedby="tableNoteId"
          class="md:overflow-x-auto md:rounded-md md:border"
        >
          <table class="block w-full text-left text-sm md:table">
            <thead class="hidden md:table-header-group">
              <tr class="border-b">
                <th scope="col" class="sticky left-0 z-10 bg-background p-3 font-medium">
                  {{ messages.matrix.transition }}
                </th>
                <th
                  v-for="role in matchingRoles"
                  :key="role.id"
                  scope="col"
                  class="max-w-56 min-w-40 p-3 align-bottom font-medium wrap-anywhere"
                >
                  {{ role.name }}
                </th>
              </tr>
            </thead>
            <tbody class="block space-y-6 md:table-row-group">
              <tr
                v-for="{ transition, cells } in rows"
                :key="transition.id"
                class="block rounded-md border p-3 md:table-row md:rounded-none md:border-0 md:border-b md:p-0"
              >
                <th
                  scope="row"
                  class="block pb-2 font-medium wrap-anywhere md:sticky md:left-0 md:z-10 md:table-cell md:max-w-64 md:min-w-48 md:bg-background md:p-3"
                >
                  {{ transition.name }}
                </th>
                <td
                  v-for="{ key, role } in cells"
                  :key="key"
                  class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 border-t py-2 md:table-cell md:border-t-0 md:p-3 md:align-top"
                >
                  <span class="min-w-0 wrap-anywhere md:hidden">{{ role.name }}</span>
                  <div class="max-w-full space-y-1">
                    <TransitionConditionSelect
                      v-if="canGrant"
                      :model-value="content[key] ?? ''"
                      :aria-label="messages.matrix.cell(role.name, transition.name)"
                      :aria-describedby="
                        edits[key] === undefined ? undefined : `${tableNoteId}-${key}`
                      "
                      can-be-none
                      class="max-w-full md:w-full"
                      :class="{ 'border-2 border-primary': edits[key] !== undefined }"
                      @update:model-value="handleCellChange(key, $event)"
                    />
                    <span v-else :class="{ 'text-muted-foreground': !stored[key] }">{{
                      describeChoice(stored[key])
                    }}</span>
                    <p
                      v-if="canGrant && edits[key] !== undefined"
                      :id="`${tableNoteId}-${key}`"
                      class="text-xs font-medium"
                    >
                      {{
                        contested[key] === undefined
                          ? messages.matrix.edited
                          : messages.matrix.storedNow(describeChoice(contested[key]))
                      }}
                    </p>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <Button
          v-if="hiddenRowCount > 0"
          type="button"
          variant="outline"
          class="touch-target"
          @click="mostRows += ROWS_AT_ONCE"
        >
          {{ messages.matrix.showMore(Math.min(hiddenRowCount, ROWS_AT_ONCE)) }}
        </Button>
      </template>
    </div>

    <div v-if="canGrant" class="space-y-4">
      <Alert v-if="problem" variant="destructive" class="max-w-3xl">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
      <div class="flex flex-wrap items-center gap-3">
        <Button
          type="submit"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting || !isEdited || hasTooManyEdits"
        >
          {{ isSubmitting ? messages.matrix.submitting : messages.matrix.submit }}
        </Button>
        <Button
          v-if="isEdited"
          type="button"
          variant="outline"
          class="touch-target"
          @click="handleDiscard"
        >
          {{ messages.matrix.discard }}
        </Button>
        <p v-if="isEdited" class="text-sm">{{ messages.matrix.unsaved(editCount) }}</p>
        <p v-else-if="wasSaved" role="status" class="text-sm">{{ messages.matrix.saved }}</p>
      </div>
    </div>
  </form>
</template>
