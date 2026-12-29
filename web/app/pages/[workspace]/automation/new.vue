<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";
import { commonMessages } from "~/messages/common";

/** Writes a new rule for the place that `?project=`, `?folder=` or `?list=` names, or for the workspace. */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const PLACE_KINDS = ["project", "folder", "list"] as const;

const route = useRoute();
const messages = useMessages(automationMessages);
const common = useMessages(commonMessages);
useHead({ title: () => messages.value.create.title });
const hasUnsavedEdits = collectUnsavedEdits();

const {
  isLoaded,
  failure: permissionsFailure,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const { tree, failure: treeFailure, reload: reloadTree } = useWorkspaceTree();
const { namePlace, findRulesPath, canManage } = useAutomationPlaces(() => props.workspace);
const failure = computed(() => permissionsFailure.value ?? treeFailure.value);

/** `undefined` when the user cannot open what the address names. */
const place = computed<AutomationPlace | undefined>(() => {
  const kind = PLACE_KINDS.find((each) => route.query[each] !== undefined);
  if (!kind) return { kind: "workspace", id: props.workspace.id };
  const entry = tree.value?.find(String(route.query[kind]).toLowerCase());
  return entry?.kind === kind && !entry.isPathOnly ? { kind, id: entry.id } : undefined;
});

announceBreadcrumbs(() => {
  const { title } = messages.value.create;
  if (!place.value || place.value.kind === "workspace") return [{ label: title }];
  return [{ label: namePlace(place.value), path: findRulesPath(place.value) }, { label: title }];
});

async function retry(): Promise<void> {
  await Promise.all([reloadPermissions(), reloadTree()]);
}
</script>

<template>
  <div class="space-y-8">
    <PageHeading
      :title="messages.create.title"
      :detail="place ? messages.create.detail(namePlace(place)) : ''"
      class="wrap-anywhere"
    />
    <WorkspaceAccessNotice :workspace="workspace" />

    <LoadFailure v-if="failure" :error="failure" @retry="retry" />
    <p v-else-if="!isLoaded || !tree" role="status" class="text-muted-foreground">
      {{ messages.loading }}
    </p>
    <p v-else-if="!place">{{ messages.create.missingPlace }}</p>
    <p v-else-if="!canManage(place)">{{ messages.create.notPermitted }}</p>
    <AutomationRuleCreation v-else :key="place.id" :workspace="workspace" :place="place" />
    <LeaveConfirmation
      :is-edited="hasUnsavedEdits"
      :detail="common.leave.unsaved"
      :is-still-shown="(to, from) => isSamePlace(to, from) && isSame(to.query, from.query)"
    />
  </div>
</template>
