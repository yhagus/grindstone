<script setup lang="ts">
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/** Chooses projects and folders for an invitation, and the roles that it confers in each of them. */
const props = defineProps<{ places: AccessPlace[]; roles: WorkspaceRole[] }>();
const chosen = defineModel<ScopeRoles[]>({ required: true });

const messages = useMessages(workspaceMemberMessages);
const { nameScope } = useTreeNames();
const titleId = useId();
const addId = useId();
const section = useTemplateRef("section");

const candidates = computed(() =>
  props.places.filter(
    ({ id, kind, canAssign }) =>
      canAssign && kind !== "workspace" && !chosen.value.some(({ scope }) => scope.id === id),
  ),
);
/** The place that "Add" adds. */
const candidateId = ref("");

async function add(): Promise<void> {
  const place = candidates.value.find(({ id }) => id === candidateId.value);
  if (!place || place.kind === "workspace") return;
  chosen.value = [...chosen.value, { scope: { kind: place.kind, id: place.id }, roleIds: [] }];
  candidateId.value = "";
  await nextTick();
  // Nothing is left to add, so the button is gone.
  if (candidates.value.length === 0) section.value?.focus();
}

function setRoles(scopeId: string, roleIds: string[]): void {
  chosen.value = chosen.value.map((each) =>
    each.scope.id === scopeId ? { ...each, roleIds } : each,
  );
}

async function leaveOut(scopeId: string): Promise<void> {
  chosen.value = chosen.value.filter(({ scope }) => scope.id !== scopeId);
  // The button that had the focus is gone.
  await nextTick();
  section.value?.focus();
}
</script>

<template>
  <div
    ref="section"
    role="group"
    tabindex="-1"
    :aria-labelledby="titleId"
    class="space-y-4 outline-none"
  >
    <div class="space-y-1">
      <h3 :id="titleId" class="text-sm font-medium">{{ messages.invite.scopes.title }}</h3>
      <p class="text-sm text-muted-foreground">{{ messages.invite.scopes.detail }}</p>
    </div>
    <div
      v-for="{ scope, roleIds } in chosen"
      :key="scope.id"
      class="space-y-3 rounded-md border p-3"
    >
      <RoleChecklist
        :model-value="roleIds"
        :legend="messages.invite.scopes.rolesIn(nameScope(scope))"
        :roles="roles"
        @update:model-value="setRoles(scope.id, $event)"
      />
      <p v-if="roleIds.length === 0" class="text-sm">{{ messages.invite.scopes.noRoles }}</p>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        :aria-label="`${messages.invite.scopes.remove}: ${nameScope(scope)}`"
        @click="leaveOut(scope.id)"
      >
        {{ messages.invite.scopes.remove }}
      </Button>
    </div>
    <div v-if="candidates.length > 0" class="grid gap-2">
      <Label :for="addId">{{ messages.invite.scopes.add }}</Label>
      <NativeSelect :id="addId" v-model="candidateId" class="w-full">
        <option value="">{{ messages.invite.scopes.choose }}</option>
        <option v-for="{ id, label } in candidates" :key="id" :value="id">{{ label }}</option>
      </NativeSelect>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target justify-self-start aria-disabled:opacity-50"
        :aria-disabled="!candidateId"
        @click="add"
      >
        {{ messages.invite.scopes.submit }}
      </Button>
    </div>
  </div>
</template>
