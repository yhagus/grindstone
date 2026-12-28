<script setup lang="ts">
import type { components } from "~/generated/api";
import { subItemMessages } from "~/messages/subItems";

/** The parent of the open work item as the way up, with the choice of another one or none. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const messages = useMessages(subItemMessages);
const toItemLink = useWorkItemLink(props.workspace.slug);
const { changeParent, explainRefusal } = useParentChange(props.workspace.id);
const { subItems } = useSubItems(props.workspace.id, props.item.id);
const { can } = useWorkItemRights(props.workspace.id, ["work_item.edit_sub_items"], () => [
  props.item,
]);
const frame = useTemplateRef("frame");

const canEdit = computed(() => can("work_item.edit_sub_items", props.item));
const parentName = computed(() => nameParent(props.item));
const texts = computed(() => {
  const { parent } = messages.value;
  return { ...parent, open: props.item.parent ? parent.change : parent.choose };
});

const { outcome, problem, announce, runForButton } = useSectionOutcome<{ parent?: string }>(
  frame,
  explainRefusal,
);
const notice = computed(() => {
  if (!outcome.value) return "";
  const { saved, removed } = messages.value.parent;
  return outcome.value.parent ? saved(outcome.value.parent) : removed;
});

/** Whether `candidate` can be the parent, as far as is known here. The API knows the whole hierarchy. */
function canBeParent(candidate: WorkItem): boolean {
  const { id, parent } = props.item;
  if (candidate.id === id || candidate.id === parent?.id) return false;
  const itemAbove = candidate.parent?.id;
  if (itemAbove === undefined) return true;
  return itemAbove !== id && !subItems.value?.items.some((subItem) => subItem.id === itemAbove);
}

async function change(parentId: string): Promise<void> {
  const seen = props.item;
  await props.openItem.changeBeside(() => {
    const current = props.openItem.item.value;
    // While this waited, somebody else can have changed the parent. With the state that the user saw, the
    // API refuses to replace that.
    const isCurrent = current?.id === seen.id && isSame(current.parent, seen.parent);
    return changeParent(isCurrent ? current : seen, parentId);
  });
}

async function choose(parent: WorkItem): Promise<void> {
  announce(undefined);
  await change(parent.id);
  announce({ parent: nameWorkItem(parent) });
}

function removeParent(): Promise<void> {
  return runForButton(
    async () => {
      await change("");
      return {};
    },
    () => canEdit.value && props.item.parent !== undefined,
  );
}
</script>

<template>
  <div
    ref="frame"
    role="group"
    :aria-label="messages.parent.title"
    tabindex="-1"
    class="space-y-2 text-sm outline-none"
  >
    <p v-if="item.parent && parentName" class="wrap-anywhere text-muted-foreground">
      {{ messages.parent.of }}
      <NuxtLink
        :to="toItemLink(item.parent.key ?? '')"
        class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
      >
        {{ parentName }}
      </NuxtLink>
    </p>
    <p v-else-if="item.parent" class="text-muted-foreground">{{ messages.parent.hidden }}</p>
    <div class="flex flex-wrap items-start gap-2">
      <WorkItemChoiceForm
        :workspace-id="workspace.id"
        :project-id="item.projectId"
        :texts="texts"
        :can-edit="canEdit"
        :is-offered="canBeParent"
        :send="choose"
        :explain="explainRefusal"
      />
      <RowAction
        v-if="canEdit && item.parent"
        :label="messages.parent.remove"
        :subject="parentName ?? messages.parent.hidden"
        :question="messages.parent.removeQuestion"
        :run="removeParent"
        :explain="explainRefusal"
      />
    </div>
    <p role="status" :class="notice ? 'wrap-anywhere' : 'sr-only'">{{ notice }}</p>
    <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
  </div>
</template>
