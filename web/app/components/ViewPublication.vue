<script setup lang="ts">
import { viewPublicationMessages } from "~/messages/viewPublication";

/** Who can read the open view without an account, and what the user can do about it. Below `<WorkItemList>`. */
const props = defineProps<{ view: OpenView }>();

const messages = useMessages(viewPublicationMessages);
const { workspace } = useWorkItemContext();
const { tree } = useWorkspaceTree();
const { fields, failure, reload } = useWorkItemQueryFields(workspace.value.id);
const { open, isChanged, publication } = props.view;

const place = computed(() => {
  const { listId, folderId, projectId } = open.value ?? {};
  return tree.value?.find(listId || folderId || projectId || "");
});

function describeProblem(view: SavedView, position: string): string {
  const { problems } = messages.value;
  const problem = readPublicationProblem(view, position, fields.value ?? []);
  switch (problem.part) {
    case "visibility":
    case "place":
    case "archived":
    case "other":
      return problems[problem.part];
  }
  const { part, field, isValue } = problem;
  if (!field) return problems.gone[part];
  if (isValue) return problems.value(field.name);
  // The members see the field of the groups in any case, so readers would too if it could be public.
  const { withheld } = splitPublicColumns(view, fields.value ?? []);
  if (part === "groupBy" || withheld.includes(field)) return problems.private[part](field.name);
  return problems.noColumn[part](field.name);
}

/** Which rights the user lacks. The API says only that they may not publish it. */
function listMissingRights({ canEdit, publication: { canPublish } }: SavedView): string[] {
  const { rights } = messages.value;
  // Nobody can publish a view of the whole workspace, which is a problem of the view.
  if (canPublish || !place.value) return [];
  const missing = [
    ...(place.value.permissions.includes("view.publish") ? [] : [rights.noPermission]),
    ...(canEdit ? [] : [rights.notEditable]),
  ];
  return missing.length > 0 ? missing : [rights.notReached];
}

const obstacles = computed(() => {
  const { value: view } = open;
  if (!view) return [];
  if (tree.value && place.value && findArchivedProject(tree.value, place.value)) {
    return [messages.value.rights.archived];
  }
  const problems = view.publicationProblems.map((position) => describeProblem(view, position));
  return [...new Set([...problems, ...listMissingRights(view)])];
});

function nameAll(columns: readonly NamedQueryField[]): string {
  return columns.map(({ name }) => name).join(", ");
}

const publishedParts = computed(() => {
  if (!open.value) return [];
  const { shown, withheld } = splitPublicColumns(open.value, fields.value ?? []);
  return [
    messages.value.shown(nameAll(shown)),
    ...(withheld.length > 0 ? [messages.value.withheld(nameAll(withheld))] : []),
    ...(isChanged.value ? [messages.value.unsaved] : []),
  ];
});
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!fields || !tree" role="status" class="text-sm text-muted-foreground">
    {{ messages.loading }}
  </p>
  <PublicationPanel
    v-else
    :publication="publication"
    kind="view"
    :obstacles="obstacles"
    :published-parts="publishedParts"
  />
</template>
