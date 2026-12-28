<script setup lang="ts">
import { Plus, X } from "@lucide/vue";

import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * The conditions and groups of which all or any have to hold, for `<WorkItemFilterBuilder>`. `position` is
 * empty for the outermost group. Any other one asks to be removed when nothing is left in it.
 */
const props = withDefaults(
  defineProps<{
    workspaceId: string;
    place: QueryPlace;
    fields: readonly NamedQueryField[];
    problems: readonly FilterProblem[];
    position?: string;
    /** How many groups are around its conditions, itself included. */
    depth: number;
    /** How many conditions the whole filter can have. */
    most: number;
    /** Whether it has that many. */
    isFull: boolean;
  }>(),
  { position: "" },
);
const group = defineModel<FilterGroup>({ required: true });
const emit = defineEmits<{ remove: [] }>();

const messages = useMessages(workItemFilterMessages);
const frame = useTemplateRef("frame");
const problemId = useId();

const problem = computed(() => {
  if (!props.problems.some(({ nodeId }) => nodeId === group.value.id)) return undefined;
  const { group: nested, noConditions, tooLarge } = messages.value.problems;
  if (props.position) return nested;
  return group.value.nodes.length === 0 ? noConditions : tooLarge;
});

function placeOf(index: number): string {
  return props.position ? `${props.position}.${index + 1}` : String(index + 1);
}

function replaceNodes(nodes: readonly FilterNode[]): void {
  group.value = { ...group.value, nodes };
}

function replaceNode(node: FilterNode): void {
  replaceNodes(group.value.nodes.map((present) => (present.id === node.id ? node : present)));
}

async function add(node: FilterNode): Promise<void> {
  replaceNodes([...group.value.nodes, node]);
  // A new group is for its first condition.
  await focusNode(isFilterGroup(node) ? node.nodes[0] : node);
}

async function remove(index: number): Promise<void> {
  const left = group.value.nodes.toSpliced(index, 1);
  if (left.length === 0 && props.position) return emit("remove");
  replaceNodes(left);
  await focusNode(left[index] ?? left.at(-1));
}

/** Moves the focus to the first control of a node, or to the button for a new condition. */
async function focusNode(node: FilterNode | undefined): Promise<void> {
  await nextTick();
  const target = node ? `[data-node-id="${node.id}"] select` : "[data-add-condition]";
  frame.value?.querySelector<HTMLElement>(target)?.focus();
}
</script>

<template>
  <div
    ref="frame"
    role="group"
    :aria-label="position ? messages.group(position) : messages.title"
    :data-node-id="group.id"
    class="min-w-0 space-y-2 max-md:space-y-4"
    :class="{ 'rounded-lg border bg-muted p-2': position }"
  >
    <div class="flex flex-wrap items-center gap-2">
      <NativeSelect
        :model-value="group.match"
        :aria-label="messages.match.label"
        :aria-invalid="problem ? true : undefined"
        :aria-describedby="problem ? problemId : undefined"
        @update:model-value="group = { ...group, match: $event }"
      >
        <option value="all">{{ messages.match.all }}</option>
        <option value="any">{{ messages.match.any }}</option>
      </NativeSelect>
      <Button
        v-if="position"
        type="button"
        variant="ghost"
        size="icon"
        class="ml-auto touch-target"
        :aria-label="messages.removeGroupNamed(position)"
        :title="messages.removeGroup"
        @click="emit('remove')"
      >
        <X aria-hidden="true" />
      </Button>
    </div>
    <p v-if="problem" :id="problemId" class="text-sm text-destructive">{{ problem }}</p>
    <p v-else-if="group.nodes.length === 0" class="text-sm text-muted-foreground">
      {{ messages.empty }}
    </p>
    <template v-for="(node, index) in group.nodes" :key="node.id">
      <WorkItemFilterGroup
        v-if="isFilterGroup(node)"
        :model-value="node"
        :workspace-id="workspaceId"
        :place="place"
        :fields="fields"
        :problems="problems"
        :position="placeOf(index)"
        :depth="depth + 1"
        :most="most"
        :is-full="isFull"
        @update:model-value="replaceNode"
        @remove="remove(index)"
      />
      <WorkItemFilterCondition
        v-else
        :model-value="node"
        :workspace-id="workspaceId"
        :place="place"
        :fields="fields"
        :problem="problems.find(({ nodeId }) => nodeId === node.id)"
        :position="placeOf(index)"
        @update:model-value="replaceNode"
        @remove="remove(index)"
      />
    </template>
    <p v-if="isFull" class="text-sm text-muted-foreground">
      {{ messages.full(most) }}
    </p>
    <div v-else class="flex flex-wrap gap-2">
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        data-add-condition
        :aria-label="position ? messages.addConditionTo(position) : undefined"
        @click="add(createCondition())"
      >
        <Plus aria-hidden="true" />{{ messages.addCondition }}
      </Button>
      <Button
        v-if="depth < MOST_NESTED_GROUPS"
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        :aria-label="position ? messages.addGroupTo(position) : undefined"
        @click="add(createGroup('any', [createCondition()]))"
      >
        <Plus aria-hidden="true" />{{ messages.addGroup }}
      </Button>
    </div>
  </div>
</template>
