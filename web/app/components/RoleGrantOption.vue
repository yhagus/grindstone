<script setup lang="ts">
import { workspaceRoleMessages } from "~/messages/workspaceRoles";

/**
 * One permission in the editor of a role, with the grants that the role gives for it. `stored` holds
 * those that the role has at the API: a permission that is not available yet can go, but nobody can add
 * it, only take the removal back.
 */
const props = defineProps<{ permission: CatalogPermission; stored: WorkspaceGrant[] }>();
const grants = defineModel<WorkspaceGrant[]>({ required: true });

const messages = useMessages(workspaceRoleMessages);
const { nameOf } = usePermissionTexts();
const checkboxId = useId();
const markId = useId();

const canAdd = computed(() => canBeAdded(props.permission));
const isSelected = computed({
  get: () => grants.value.length > 0,
  set: (selected) => {
    grants.value = selected ? startingGrants(props.permission, props.stored) : [];
  },
});
const mark = computed(() => {
  if (props.permission.target === "REQUIRED") return messages.value.editor.withWorkflows;
  return canAdd.value ? undefined : messages.value.editor.unavailable;
});
const hasLimits = computed(
  () => props.permission.conditions.length > 1 || props.permission.target === "OPTIONAL",
);

/** The grant that "Add another" adds, or `undefined` when it could allow nothing more. */
const anotherGrant = computed<WorkspaceGrant | undefined>(() => {
  if (grants.value.some(({ condition, target }) => condition === "ALL" && target === "")) {
    return undefined;
  }
  const { name: permission, conditions, target } = props.permission;
  if (target === "OPTIONAL") return { permission, condition: "ALL", target: UNNAMED_FIELD };
  const unused = conditions.find(
    (condition) =>
      condition !== "ALL" && !grants.value.some((each) => each.condition === condition),
  );
  return unused && { permission, condition: unused, target: "" };
});

function replaceGrant(index: number, grant: WorkspaceGrant): void {
  grants.value = grants.value.with(index, grant);
}

function addGrant(): void {
  if (anotherGrant.value) grants.value = [...grants.value, anotherGrant.value];
}

function removeGrant(index: number): void {
  grants.value = grants.value.toSpliced(index, 1);
}
</script>

<template>
  <div class="space-y-3 py-2">
    <div class="flex flex-wrap items-center justify-between gap-x-4">
      <div class="flex items-center gap-3">
        <Checkbox
          :id="checkboxId"
          v-model="isSelected"
          :disabled="!isSelected && !canAdd && stored.length === 0"
          :aria-describedby="mark && markId"
        />
        <Label :for="checkboxId" class="touch-target font-normal">
          {{ nameOf(permission.name) }}
        </Label>
      </div>
      <span v-if="mark" :id="markId" class="text-xs text-muted-foreground">{{ mark }}</span>
    </div>

    <div v-if="isSelected && hasLimits" class="ms-7 space-y-3">
      <template v-if="canAdd">
        <RoleGrantLimitFields
          v-for="(grant, index) in grants"
          :key="index"
          :permission="permission"
          :model-value="grant"
          @update:model-value="replaceGrant(index, $event)"
        >
          <Button
            v-if="grants.length > 1"
            type="button"
            variant="outline"
            size="sm"
            class="touch-target self-end"
            @click="removeGrant(index)"
          >
            {{ messages.editor.removeLimit }}
          </Button>
        </RoleGrantLimitFields>
        <Button
          v-if="anotherGrant"
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="`${messages.editor.addLimit}: ${nameOf(permission.name)}`"
          @click="addGrant"
        >
          {{ messages.editor.addLimit }}
        </Button>
      </template>
      <RoleGrantLimits v-else :grants="grants" :permission="permission" />
    </div>
  </div>
</template>
