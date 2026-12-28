<script setup lang="ts">
import type { components } from "~/generated/api";
import { relationshipMessages } from "~/messages/relationships";

/**
 * The relationships of the open work item, by the name that it reads. Of those with work items that the
 * user may not view, it shows only the number.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const toItemLink = useWorkItemLink(props.workspace.slug);
const messages = useMessages(relationshipMessages);
const frame = useTemplateRef("frame");
const { relationships, failure, reload, canEdit, link, unlink } = useWorkItemRelationships(
  props.workspace.id,
  props.openItem,
  props.item.id,
);
// What the user may view can change without another revision, so each answer of the API counts.
watch(
  () => props.item,
  () => void reload(),
);

interface Outcome {
  kind: "linked" | "unlinked" | "gone";
  relationship: string;
  item: string;
}
const { outcome, problem, announce, runForButton } = useSectionOutcome<Outcome>(
  frame,
  explainRemoval,
);
const notice = computed(() => {
  if (!outcome.value) return "";
  const { kind, relationship, item } = outcome.value;
  return kind === "linked"
    ? messages.value.add.linked(relationship, item)
    : messages.value.remove[kind](relationship, item);
});

function handleLinked(relationship: string, item: string): void {
  announce({ kind: "linked", relationship, item });
}

function isRemovable(relationshipId: string): boolean {
  const links = relationships.value?.groups.flatMap((group) => group.relationships) ?? [];
  return canEdit.value && links.some((each) => each.id === relationshipId && each.canDelete);
}

async function endRelationship(
  relationship: string,
  { id, item: other }: Relationship,
): Promise<Outcome> {
  const item = nameWorkItem(other);
  try {
    await unlink(id);
    return { kind: "unlinked", relationship, item };
  } catch (error) {
    // Somebody removed it in the meantime, or the user may no longer view the other work item.
    if (isRefusal(error, "NOT_FOUND")) return { kind: "gone", relationship, item };
    throw error;
  }
}

function remove(relationship: string, ended: Relationship): Promise<void> {
  return runForButton(
    () => endRelationship(relationship, ended),
    () => isRemovable(ended.id),
  );
}

function explainRemoval(error: unknown): string | undefined {
  if (isRefusal(error, "AUTH_FORBIDDEN")) return messages.value.forbidden;
  return isRefusal(error, "PROJECT_ARCHIVED") ? messages.value.archived : undefined;
}
</script>

<template>
  <WorkItemSection :workspace-id="workspace.id" name="relationships" :title="messages.title">
    <div
      ref="frame"
      role="group"
      :aria-label="messages.title"
      tabindex="-1"
      class="space-y-4 text-sm outline-none"
    >
      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <p v-else-if="!relationships" role="status" class="text-muted-foreground">
        {{ messages.loading }}
      </p>
      <p v-else-if="relationships.groups.length === 0" class="text-muted-foreground">
        {{ messages.none }}
      </p>
      <template v-else>
        <div v-for="group in relationships.groups" :key="group.key" class="space-y-1">
          <h3 class="font-medium wrap-anywhere">{{ group.name }}</h3>
          <ul class="divide-y border-y">
            <li
              v-for="relationship in group.relationships"
              :key="relationship.id"
              class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 py-2"
            >
              <div class="min-w-0">
                <NuxtLink
                  :to="toItemLink(relationship.item.key)"
                  class="inline-flex touch-target items-center rounded-sm wrap-anywhere underline underline-offset-4"
                >
                  {{ nameWorkItem(relationship.item) }}
                </NuxtLink>
                <WorkItemStatus :status="relationship.item.status" class="flex" />
              </div>
              <RowAction
                v-if="canEdit && relationship.canDelete"
                :label="messages.remove.submit"
                :subject="`${group.name} – ${nameWorkItem(relationship.item)}`"
                :question="messages.remove.question(group.name, nameWorkItem(relationship.item))"
                :run="() => remove(group.name, relationship)"
                :explain="explainRemoval"
              />
            </li>
            <li v-if="group.hiddenCount > 0" class="py-2 text-muted-foreground">
              {{ messages.hidden(group.hiddenCount) }}
            </li>
          </ul>
        </div>
      </template>

      <p role="status" :class="notice ? 'wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
      <!-- It stays without the right to edit, so that nobody loses their input without a word. -->
      <WorkItemRelationshipForm
        :workspace-id="workspace.id"
        :item-id="item.id"
        :open-item="openItem"
        :can-edit="canEdit"
        :link="link"
        @linked="handleLinked"
      />
    </div>
  </WorkItemSection>
</template>
