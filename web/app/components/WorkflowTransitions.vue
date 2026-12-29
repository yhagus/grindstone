<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { transitionMessages } from "~/messages/transitions";

/**
 * The designer of the transitions of the open workflow: a drawing, a form and a list that all show and
 * select the same ones. With `canManage`, transitions can be added and deleted. `canGrant` says whether
 * the user may give them to roles, which happens in the matrix.
 */
const props = defineProps<{
  workspace: { id: string; slug: string };
  workflow: Workflow;
  canManage: boolean;
  canGrant: boolean;
  change: ChangeWorkflow;
}>();

const messages = useMessages(transitionMessages);
const { describeApiError } = useApiErrorMessages();
const titleId = useId();
const createTitleId = useId();
const listTitleId = useId();
const panel = useTemplateRef("panel");
const list = useTemplateRef("list");
const noticeLine = useTemplateRef("noticeLine");

const { addTransition, deleteTransition } = useWorkflowRequests(props.workspace.id);
const canReadGrants = computed(() => props.canManage || props.canGrant);
const {
  grants,
  failure: grantsFailure,
  reload: reloadGrants,
} = useTransitionGrants(props.workspace.id, props.workflow.id, canReadGrants);

const transitions = computed(() => listTransitions(props.workflow));
const roles = computed(() => grants.value && groupRolesByTransition(grants.value));
const workflowPath = computed(() => `/${props.workspace.slug}/workflows/${props.workflow.id}`);

const requirementEdits = useRequirementEdits(() => props.workflow.transitions);
const { editedIds } = requirementEdits;
reportUnsavedEdits(computed(() => props.canManage && editedIds.value.size > 0));

const selectedId = ref<string>();
const selected = computed(() => transitions.value.find(({ id }) => id === selectedId.value));
/** What happened to a transition last, which is read out. */
const outcome = shallowRef<{ kind: "added" | "exists" | "removed"; name: string }>();
const notice = computed(() => {
  if (!outcome.value) return "";
  const { kind, name } = outcome.value;
  return kind === "removed" ? messages.value.remove.done(name) : messages.value.create[kind](name);
});

const NO_ENDS: TransitionEnds = { fromStatusId: "", toStatusId: "" };
/** What the form shows. A drawing that fails stays there, so that the user can try it again. */
const chosenEnds = shallowRef(NO_ENDS);
/** Drawing goes on while a request is on its way, so there can be more than one. */
const pendingAdditions = ref(0);
const additionError = shallowRef<unknown>();

watch(
  () => props.workflow.statuses,
  (statuses) => {
    const { fromStatusId, toStatusId } = chosenEnds.value;
    const chosenIds = [fromStatusId, toStatusId].filter(Boolean);
    const known = chosenIds.filter((chosenId) => statuses.some(({ id }) => id === chosenId));
    if (known.length === chosenIds.length) return;
    chosenEnds.value = {
      fromStatusId: known.includes(fromStatusId) ? fromStatusId : "",
      toStatusId: known.includes(toStatusId) ? toStatusId : "",
    };
  },
);

const problem = computed(() => {
  const error = additionError.value;
  if (!error) return undefined;
  const { changedMeanwhile, existsNow, full, statusGone } = messages.value.create;
  if (isRefusal(error, "WORKFLOW_CHANGED")) return changedMeanwhile;
  if (isRefusal(error, "TRANSITION_EXISTS")) return existsNow;
  if (rejectedFields(error).length > 0) {
    // The API names the same field for both.
    const isFull = props.workflow.transitions.length >= MOST_TRANSITIONS;
    return isFull ? full : statusGone;
  }
  return describeApiError(error);
});

function findNamed(workflow: Workflow, ends: TransitionEnds): NamedTransition | undefined {
  const found = findTransition(workflow, ends);
  return found && listTransitions(workflow).find(({ id }) => id === found.id);
}

async function add(ends: TransitionEnds): Promise<void> {
  chosenEnds.value = ends;
  additionError.value = undefined;
  outcome.value = undefined;

  const existing = findNamed(props.workflow, ends);
  if (existing) {
    selectedId.value = existing.id;
    outcome.value = { kind: "exists", name: existing.name };
    return;
  }

  pendingAdditions.value++;
  try {
    const added = findNamed(await props.change((current) => addTransition(current, ends)), ends);
    // The user may have chosen something else while the request was on its way.
    if (chosenEnds.value === ends) chosenEnds.value = NO_ENDS;
    if (!added) return;
    selectedId.value = added.id;
    outcome.value = { kind: "added", name: added.name };
  } catch (error) {
    additionError.value = error;
  } finally {
    pendingAdditions.value--;
  }
}

async function removeSelected(): Promise<void> {
  if (!selected.value) return;
  const { id, name } = selected.value;
  await props.change((current) => deleteTransition(current, id));
  outcome.value = { kind: "removed", name };
  await nextTick();
  // The button that had the focus is gone.
  noticeLine.value?.focus();
}

async function selectInDrawing(transitionId: string): Promise<void> {
  selectedId.value = transitionId;
  outcome.value = undefined;
  await nextTick();
  panel.value?.reveal();
}

async function selectInList(transitionId: string): Promise<void> {
  selectedId.value = transitionId;
  outcome.value = undefined;
  await nextTick();
  panel.value?.focus();
}

async function closePanel(): Promise<void> {
  const closedId = selectedId.value;
  selectedId.value = undefined;
  await nextTick();
  if (closedId) list.value?.focus(closedId);
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-6">
    <div class="max-w-3xl space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.detail }}</p>
    </div>

    <div v-if="workflow.statuses.length > 0" class="space-y-2">
      <WorkflowDiagram
        :statuses="workflow.statuses"
        :transitions="transitions"
        :selected-id="selected?.id"
        :can-draw="canManage"
        @select="selectInDrawing"
        @draw="add"
      />
      <div aria-hidden="true" class="max-w-3xl space-y-1 text-sm text-muted-foreground">
        <p>{{ messages.drawing.sides }}</p>
        <p v-if="canManage">{{ messages.drawing.draw }}</p>
      </div>
    </div>

    <section v-if="canManage" :aria-labelledby="createTitleId" class="space-y-4">
      <h3 :id="createTitleId" class="font-semibold">{{ messages.create.title }}</h3>
      <WorkflowTransitionCreation
        v-model="chosenEnds"
        :statuses="workflow.statuses"
        :is-submitting="pendingAdditions > 0"
        @submit="add(chosenEnds)"
      />
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
    </section>

    <p
      ref="noticeLine"
      role="status"
      tabindex="-1"
      :class="notice ? 'text-sm wrap-anywhere' : 'sr-only'"
    >
      {{ notice }}
    </p>
    <WorkflowTransitionPanel
      v-if="selected"
      :key="selected.id"
      ref="panel"
      :transition="selected"
      :roles="roles && (roles.get(selected.id) ?? [])"
      :roles-failure="grantsFailure"
      :can-read-grants="canReadGrants"
      :can-grant="canGrant"
      :can-manage="canManage"
      :permissions-path="`${workflowPath}/permissions`"
      :check-path="`${workflowPath}/check`"
      :remove="removeSelected"
      @close="closePanel"
      @retry="reloadGrants"
    >
      <TransitionRequirements
        :workspace-id="workspace.id"
        :transition="selected.transition"
        :can-manage="canManage"
        :roles="grants?.roles"
        :edits="requirementEdits"
        :change="change"
        @outdated="reloadGrants"
      />
    </WorkflowTransitionPanel>

    <section :aria-labelledby="listTitleId" class="max-w-3xl space-y-4">
      <h3 :id="listTitleId" class="font-semibold">{{ messages.list.title }}</h3>
      <WorkflowTransitionList
        ref="list"
        :transitions="transitions"
        :selected-id="selected?.id"
        :roles="roles"
        :edited-ids="editedIds"
        @select="selectInList"
      />
    </section>
  </section>
</template>
