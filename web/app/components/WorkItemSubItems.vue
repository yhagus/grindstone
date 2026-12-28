<script setup lang="ts">
import type { components } from "~/generated/api";
import { subItemMessages } from "~/messages/subItems";
import { workItemMessages } from "~/messages/workItems";

/**
 * The direct sub-items of the open work item, with how many of them are finished. Of those that the user may
 * not view, it shows only the number, and not whether they are finished.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const messages = useMessages(subItemMessages);
const itemTexts = useMessages(workItemMessages);
const { describeApiError } = useApiErrorMessages();
const { formatDate } = useDates();
const toItemLink = useWorkItemLink(props.workspace.slug);
const section = useTemplateRef("section");
const frame = useTemplateRef("frame");

const { subItems, failure, reload, goTo, forgetPage } = useSubItems(
  props.workspace.id,
  props.item.id,
);
onScopeDispose(forgetPage);
// Another state of a sub-item gives the parent no other revision, so each answer of the API counts.
watch(
  () => props.item,
  () => void reload(),
);
const { changeParent, explainRefusal } = useParentChange(props.workspace.id);
const { can } = useWorkItemRights(props.workspace.id, ["work_item.edit_sub_items"], () => [
  props.item,
  ...(subItems.value?.items ?? []),
]);
const canEdit = computed(() => can("work_item.edit_sub_items", props.item));

/** What the user did last, which is read out. The API does not name a sub-item that they may not view. */
const outcome = shallowRef<{ kind: "created" | "added" | "removed" | "gone"; item?: string }>();
const notice = computed(() => {
  if (!outcome.value) return "";
  const { kind, item } = outcome.value;
  const texts = messages.value;
  if (item === undefined) return texts.create.createdHidden;
  switch (kind) {
    case "created":
      return texts.create.created(item);
    case "added":
      return texts.add.added(item);
    case "removed":
    case "gone":
      return texts.remove[kind](item);
  }
});
/** Why the API refused to take out a sub-item whose button is gone since, so that it cannot say so. */
const refusal = shallowRef<unknown>();
const problem = computed(
  () => refusal.value && (explainRefusal(refusal.value) ?? describeApiError(refusal.value)),
);

/** Whether `candidate` can become a sub-item, as far as is known here. The API knows the whole hierarchy. */
function canBeSubItem(candidate: WorkItem): boolean {
  const { id, parent } = props.item;
  return candidate.id !== id && candidate.id !== parent?.id && candidate.parent?.id !== id;
}

function describeMove(candidate: WorkItem): string | undefined {
  if (!candidate.parent) return undefined;
  const parent = nameParent(candidate);
  const { moves, movesFromHidden } = messages.value.add;
  return parent ? moves(parent) : movesFromHidden;
}

async function change(subItem: WorkItem, parentId: string): Promise<void> {
  outcome.value = undefined;
  refusal.value = undefined;
  try {
    await props.openItem.changeBeside(() => changeParent(subItem, parentId));
  } finally {
    await reload();
  }
}

async function add(subItem: WorkItem): Promise<void> {
  await change(subItem, props.item.id);
  outcome.value = { kind: "added", item: nameWorkItem(subItem) };
}

function canRemove(subItem: WorkItem): boolean {
  return canEdit.value && can("work_item.edit_sub_items", subItem);
}

async function remove(subItem: WorkItem): Promise<void> {
  const item = nameWorkItem(subItem);
  try {
    await change(subItem, "");
    outcome.value = { kind: "removed", item };
  } catch (error) {
    const shown = subItems.value?.items.find(({ id }) => id === subItem.id);
    if (isRefusal(error, "NOT_FOUND")) outcome.value = { kind: "gone", item };
    else if (shown && canRemove(shown)) throw error;
    else refusal.value = error;
  }
  await nextTick();
  // The button that had the focus is gone.
  if (document.activeElement === document.body) frame.value?.focus();
}

function handleCreated(created: WorkItem): void {
  refusal.value = undefined;
  // Whoever may not view what they created gets nothing but its ID.
  outcome.value = { kind: "created", item: "key" in created ? nameWorkItem(created) : undefined };
}

props.openItem.registerSectionControls("sub_items", async () => {
  await section.value?.reveal();
  frame.value?.focus();
});
</script>

<template>
  <WorkItemSection
    ref="section"
    :workspace-id="workspace.id"
    name="sub_items"
    :title="messages.title"
  >
    <div
      ref="frame"
      role="group"
      :aria-label="messages.title"
      tabindex="-1"
      class="space-y-4 text-sm outline-none"
    >
      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <p v-else-if="!subItems" role="status" class="text-muted-foreground">
        {{ messages.loading }}
      </p>
      <p v-else-if="countSubItems(subItems) === 0" class="text-muted-foreground">
        {{ messages.none }}
      </p>
      <template v-else>
        <p v-if="subItems.total > 0" role="status">
          {{ messages.progress(subItems.finishedCount, subItems.total) }}
        </p>
        <PageNavigation :page="subItems.page" :pages="countPages(subItems)" @go="goTo" />
        <ul class="divide-y border-y">
          <li
            v-for="subItem in subItems.items"
            :key="subItem.id"
            class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 py-2"
          >
            <div class="min-w-0">
              <NuxtLink
                :to="toItemLink(subItem.key)"
                class="inline-flex touch-target items-center rounded-sm wrap-anywhere underline underline-offset-4"
              >
                {{ nameWorkItem(subItem) }}
              </NuxtLink>
              <p class="flex flex-wrap gap-x-3 text-muted-foreground">
                <WorkItemStatus :status="subItem.status" class="text-foreground" />
                <span v-if="subItem.archivedAt">
                  {{ itemTexts.list.archived(formatDate(subItem.archivedAt)) }}
                </span>
                <span v-if="subItem.assignees?.length" class="min-w-0 wrap-anywhere">
                  {{
                    itemTexts.list.assignees(subItem.assignees.map(({ name }) => name).join(", "))
                  }}
                </span>
              </p>
            </div>
            <RowAction
              v-if="canRemove(subItem)"
              :label="messages.remove.submit"
              :subject="nameWorkItem(subItem)"
              :question="messages.remove.question(nameWorkItem(subItem))"
              :run="() => remove(subItem)"
              :explain="explainRefusal"
            />
          </li>
          <li v-if="subItems.hiddenCount > 0" class="py-2 text-muted-foreground">
            {{ messages.hidden(subItems.hiddenCount) }}
          </li>
        </ul>
      </template>

      <p role="status" :class="notice ? 'wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
      <!-- Both stay without the right to edit, so that nobody loses their input without a word. -->
      <SubItemCreation
        :workspace="workspace"
        :open-item="openItem"
        :item="item"
        :can-edit="canEdit"
        @created="handleCreated"
      />
      <WorkItemChoiceForm
        :workspace-id="workspace.id"
        :project-id="item.projectId"
        :texts="messages.add"
        :can-edit="canEdit"
        :is-offered="canBeSubItem"
        :describe-effect="describeMove"
        :send="add"
        :explain="explainRefusal"
      />
    </div>
  </WorkItemSection>
</template>
