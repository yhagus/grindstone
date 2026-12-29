<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { automationMessages } from "~/messages/automations";

/**
 * The actions of a rule in the order in which they run. `refused` are the actions that the API answered about,
 * and `problems` what is wrong with them by their places there. Each is marked until it is edited. `held` are
 * the permissions of the rule.
 */
const props = defineProps<{
  workspaceId: string;
  held: readonly WorkspaceGrant[];
  refused: readonly ActionDraft[];
  problems: readonly ActionProblem[];
  /** Whether there were none, or too many. */
  isCountRefused: boolean;
}>();
const actions = defineModel<readonly ActionDraft[]>({ required: true });

const messages = useMessages(automationMessages);
const frame = useTemplateRef("frame");
const countErrorId = useId();
const chosenKind = ref<AutomationActionKind>("assign");
const addedId = ref<string>();
const isFull = computed(() => actions.value.length >= MOST_RULE_ACTIONS);

const items = computed(() =>
  actions.value.map((action, index) => ({
    id: action.id,
    label: messages.value.fields.actions.numbered(
      index + 1,
      messages.value.fields.actions.kinds[action.kind],
    ),
    action,
  })),
);
const countError = computed(() =>
  props.isCountRefused && props.refused === actions.value
    ? messages.value.fields.actions.countInvalid(MOST_RULE_ACTIONS)
    : undefined,
);

function explain(action: ActionDraft): string | undefined {
  // An edit makes a new object, so the refusal is no longer about it.
  const index = props.refused.indexOf(action);
  const problems = props.problems.filter((problem) => index >= 0 && problem.index === index);
  if (problems.length === 0) return undefined;
  const { incomplete, personGone, needsGrants } = messages.value.fields.actions;
  if (!isCompleteAction(action)) return incomplete[action.kind];
  if (problems.some(({ personIndex }) => personIndex !== undefined)) return personGone;
  const isGrantMissing = withoutHeldGrants(listActionGrants(action), props.held).length > 0;
  return isGrantMissing ? needsGrants : undefined;
}

function change(id: string, edits: Partial<ActionDraft>): void {
  actions.value = actions.value.map((action) =>
    action.id === id ? { ...action, ...edits } : action,
  );
}

function remove(id: string): void {
  actions.value = actions.value.filter((action) => action.id !== id);
}

function move(id: string, step: -1 | 1): void {
  const from = actions.value.findIndex((action) => action.id === id);
  const arranged = [...actions.value];
  arranged.splice(from + step, 0, ...arranged.splice(from, 1));
  actions.value = arranged;
}

async function add(): Promise<void> {
  if (isFull.value) return;
  const action = startAction(chosenKind.value);
  addedId.value = action.id;
  actions.value = [...actions.value, action];
  await nextTick();
  // The editor of a comment takes the focus itself, once it is loaded.
  const fields = frame.value?.querySelector(`[data-action-id="${action.id}"]`);
  fields?.querySelector<HTMLElement>("input, [role='checkbox']")?.focus();
}
</script>

<template>
  <div ref="frame" class="space-y-4">
    <ArrangeableList
      :title="messages.fields.actions.order"
      :items="items"
      :empty="messages.fields.actions.none"
      @move="move"
    >
      <template #default="{ item }">
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="messages.fields.actions.removeNamed(item.label)"
          @click="remove(item.id)"
        >
          {{ messages.fields.actions.remove }}
        </Button>
      </template>
      <template #below="{ item: { id, label, action } }">
        <div role="group" :aria-label="label" :data-action-id="id" class="max-w-xl py-2">
          <AutomationPeople
            v-if="action.kind === 'assign' || action.kind === 'notify'"
            :model-value="action.userIds"
            :workspace-id="workspaceId"
            :label="
              action.kind === 'assign'
                ? messages.fields.actions.assignees
                : messages.fields.actions.recipients
            "
            :error="explain(action)"
            @update:model-value="change(id, { userIds: $event })"
          />
          <RichTextField
            v-else-if="action.kind === 'comment'"
            :model-value="action.text"
            :label="messages.fields.actions.comment"
            :name="`comment-${id}`"
            surface="comment"
            :most-characters="MOST_COMMENT_CHARACTERS"
            :error="explain(action)"
            :starts-focused="id === addedId"
            @update:model-value="change(id, { text: $event })"
          />
          <TextField
            v-else
            :model-value="action.days"
            :label="messages.fields.actions.days"
            :hint="messages.fields.actions.daysHint"
            :error="explain(action)"
            inputmode="numeric"
            autocomplete="off"
            class="max-w-24"
            @update:model-value="change(id, { days: $event })"
          />
        </div>
      </template>
    </ArrangeableList>
    <p v-if="countError" :id="countErrorId" class="text-sm text-destructive">{{ countError }}</p>
    <p v-if="isFull" class="text-sm">{{ messages.fields.actions.full(MOST_RULE_ACTIONS) }}</p>
    <div v-else class="flex flex-wrap items-end gap-3">
      <SelectField
        v-model="chosenKind"
        class="min-w-0 grow sm:max-w-xs"
        :name="messages.fields.actions.add"
        :options="messages.fields.actions.kinds"
      />
      <Button
        type="button"
        variant="outline"
        class="touch-target"
        :aria-invalid="countError ? true : undefined"
        :aria-describedby="countError ? countErrorId : undefined"
        @click="add"
      >
        <Plus aria-hidden="true" />{{ messages.fields.actions.addSubmit }}
      </Button>
    </div>
  </div>
</template>
