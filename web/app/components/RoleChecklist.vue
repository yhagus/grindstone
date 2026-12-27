<script setup lang="ts">
import { workspaceRoleMessages } from "~/messages/workspaceRoles";

/** Selects any number of the roles of a workspace. The model holds their IDs. */
defineProps<{ legend: string; roles: WorkspaceRole[] }>();
const selectedIds = defineModel<string[]>({ required: true });

const messages = useMessages(workspaceRoleMessages);
const idPrefix = useId();

function toggle(id: string, isSelected: boolean): void {
  const others = selectedIds.value.filter((each) => each !== id);
  selectedIds.value = isSelected ? [...others, id] : others;
}
</script>

<template>
  <fieldset class="space-y-1">
    <legend class="mb-2 text-sm font-medium wrap-anywhere">{{ legend }}</legend>
    <p v-if="roles.length === 0" class="text-sm text-muted-foreground">{{ messages.list.empty }}</p>
    <div v-for="role in roles" :key="role.id" class="flex items-center gap-3 py-1">
      <Checkbox
        :id="`${idPrefix}-${role.id}`"
        :model-value="selectedIds.includes(role.id)"
        @update:model-value="toggle(role.id, $event)"
      />
      <Label :for="`${idPrefix}-${role.id}`" class="touch-target font-normal wrap-anywhere">
        {{ role.name }}
      </Label>
    </div>
  </fieldset>
</template>
