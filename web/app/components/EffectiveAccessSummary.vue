<script setup lang="ts">
import { workspaceAccessMessages } from "~/messages/workspaceAccess";

/** What a member may do with one resource, and which roles decide that. */
const props = defineProps<{ access: EffectiveAccess; catalog: CatalogPermission[] }>();

const messages = useMessages(workspaceAccessMessages);

const { tree } = useWorkspaceTree();
const { namePlace } = useTreeNames();

/** The API gives only the ID of the scope, because the user may not know it. */
const decidingScope = computed(() => {
  const scope = props.access.decidingScope;
  if (!scope) return undefined;
  const kind = messages.value.resourceKinds[scope.kind];
  const entry = tree.value?.find(scope.id);
  return tree.value && entry && !entry.isPathOnly
    ? `${kind}: ${namePlace(tree.value, entry)}`
    : kind;
});
const roleNames = computed(() => props.access.roles.map(({ name }) => name).join(", "));
const hasConditions = computed(() =>
  props.access.permissions.some(({ state }) => state === "CONDITIONAL"),
);
/** One grant for each condition. What only the ownership gives has no condition and no limit. */
const grants = computed(() =>
  props.access.permissions.flatMap(({ name, target, conditions }) =>
    (conditions.length > 0 ? conditions : (["ALL"] as const)).map((condition): WorkspaceGrant => ({
      permission: name,
      condition,
      target,
    })),
  ),
);
</script>

<template>
  <div class="space-y-4">
    <dl v-if="decidingScope" class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
      <dt class="text-muted-foreground">{{ messages.decidedBy }}</dt>
      <dd class="wrap-anywhere">{{ decidingScope }}</dd>
      <dt class="text-muted-foreground">{{ messages.rolesThere }}</dt>
      <dd class="wrap-anywhere">{{ roleNames }}</dd>
    </dl>
    <p v-else class="text-sm">{{ messages.noRole }}</p>
    <p v-if="access.recovery" class="text-sm">{{ messages.recovery }}</p>
    <RoleGrantSummary :grants="grants" :catalog="catalog" :empty="messages.permitsNothing" />
    <p v-if="hasConditions" class="text-sm text-muted-foreground">{{ messages.conditions }}</p>
    <p class="text-sm">{{ messages.everythingElse }}</p>
  </div>
</template>
