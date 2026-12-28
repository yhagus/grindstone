<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemCreationMessages } from "~/messages/workItemCreation";

/** The drafts of the user in the workspace, to go on with or to delete. */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workItemCreationMessages);
const { formatDateTime } = useDates();
const { tree } = useWorkspaceTree();
const { namePlace } = useTreeNames();
const { openCreation } = useWorkItemCreation();
const { drafts, failure, reload, remove } = useWorkItemDrafts(props.workspace.id);
const list = useTemplateRef("list");

useHead({ title: () => messages.value.drafts.title });
announceBreadcrumbs(() => [
  { label: messages.value.drafts.title, path: toDraftsPath(props.workspace.slug) },
]);
onScopeDispose(onTabReturn(() => void reload()));

function nameDraft({ values }: WorkItemDraft): string {
  return values.title?.trim() || messages.value.drafts.untitled;
}

function describeList({ listId }: WorkItemDraft): string {
  if (!listId) return messages.value.drafts.withoutList;
  if (!tree.value) return "";
  const found = tree.value.find(listId);
  return found && !found.isPathOnly ? namePlace(tree.value, found) : messages.value.drafts.listGone;
}

async function handleRemove(draftId: string): Promise<void> {
  await remove(draftId);
  await nextTick();
  // The button that had the focus is gone.
  list.value?.focus();
}
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.drafts.title" :detail="messages.drafts.detail" />
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!drafts" role="status" class="text-muted-foreground">
      {{ messages.drafts.loading }}
    </p>
    <div v-else ref="list" tabindex="-1" class="max-w-3xl outline-none">
      <p v-if="drafts.length === 0" role="status" class="text-muted-foreground">
        {{ messages.drafts.empty }}
      </p>
      <ul v-else class="divide-y border-y">
        <li v-for="draft in drafts" :key="draft.id" class="space-y-3 py-4">
          <div class="space-y-1">
            <p class="font-medium wrap-anywhere">{{ nameDraft(draft) }}</p>
            <p class="text-sm wrap-anywhere text-muted-foreground">{{ describeList(draft) }}</p>
            <p class="text-sm text-muted-foreground">
              {{ messages.drafts.savedAt(formatDateTime(draft.updatedAt)) }}
            </p>
          </div>
          <div class="flex flex-wrap items-start gap-2">
            <Button
              type="button"
              size="sm"
              class="touch-target"
              aria-haspopup="dialog"
              :aria-label="`${messages.drafts.resume}: ${nameDraft(draft)}`"
              @click="openCreation({ draftId: draft.id })"
            >
              {{ messages.drafts.resume }}
            </Button>
            <RowAction
              :label="messages.drafts.remove"
              :subject="nameDraft(draft)"
              :question="messages.drafts.removeQuestion(nameDraft(draft))"
              :run="() => handleRemove(draft.id)"
            />
          </div>
        </li>
      </ul>
    </div>
  </div>
</template>
