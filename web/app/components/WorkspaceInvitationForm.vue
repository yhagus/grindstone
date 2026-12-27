<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/**
 * Invites an address into the workspace and explains how that person finds the invitation. Those who may
 * assign roles also choose which ones it confers, wherever they may do that. `?scope=<id>` in the address
 * names a project or folder to start with.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();
const emit = defineEmits<{ issued: [] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMemberMessages);
const { describeApiError, describeEmailRejection } = useApiErrorMessages();
const route = useRoute();
const titleId = useId();

const { can } = useWorkspacePermissions(() => props.workspace);
const canAssign = computed(() => can("membership.assign_roles"));
const { places, assignerPermissions } = useAccessPlaces(() => props.workspace);
/** Whether the invitation can confer roles anywhere. */
const canConfer = computed(() => assignerPermissions.value.length > 0);
const {
  items: roles,
  failure: rolesFailure,
  reload: reloadRoles,
  dropDeleted,
} = useWorkspaceRoles(() => props.workspace, assignerPermissions);

const email = ref("");
/** The projects and folders that the invitation is about, besides the whole workspace. */
const chosenScopes = shallowRef<ScopeRoles[]>([]);
/**
 * What the user chose for the whole workspace. Until then the preset Member is selected, if the workspace
 * still has it. Whoever is invited to a single project or folder gets nothing beyond that by default.
 */
const chosenRoleIds = shallowRef<string[]>();
const roleIds = computed({
  get: () => {
    if (chosenRoleIds.value) return chosenRoleIds.value;
    if (chosenScopes.value.length > 0) return [];
    return (roles.value ?? []).filter(({ preset }) => preset === "member").map(({ id }) => id);
  },
  set: (ids) => {
    chosenRoleIds.value = ids;
  },
});
/** Without the list nobody could see which roles the invitation leaves out. */
const isIncomplete = computed(
  () =>
    (canConfer.value && !roles.value) ||
    chosenScopes.value.some((chosen) => chosen.roleIds.length === 0),
);

const requestedPlace = computed(() =>
  places.value.find(({ id, canAssign: isOffered }) => isOffered && id === route.query.scope),
);
watch(
  // Another answer with the same place does not bring back what the user left out.
  () => requestedPlace.value?.id,
  () => {
    const place = requestedPlace.value;
    if (!place || place.kind === "workspace") return;
    const { kind, id } = place;
    if (chosenScopes.value.some(({ scope }) => scope.id === id)) return;
    chosenScopes.value = [...chosenScopes.value, { scope: { kind, id }, roleIds: [] }];
  },
  { immediate: true },
);

// The form then no longer shows them.
watch(canConfer, (isPossible) => {
  if (!isPossible) chosenScopes.value = [];
});

/** Who was invited last. */
const invitedEmail = ref<string>();

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (isIncomplete.value) return;
  invitedEmail.value = undefined;
  const assignments = chosenScopes.value.map((chosen) => ({
    scopeId: chosen.scope.id,
    roleIds: chosen.roleIds,
  }));
  if (canAssign.value && roleIds.value.length > 0) {
    // The scope of the whole workspace has the ID of the workspace.
    assignments.unshift({ scopeId: props.workspace.id, roleIds: roleIds.value });
  }
  const request = $api.POST("/api/v1/workspaces/{workspaceId}/invitations", {
    params: { path: { workspaceId: props.workspace.id } },
    body: { email: email.value, assignments },
  });
  const invitation = await unwrap(request).catch(async (failure: unknown) => {
    if (isRoleRejection(failure)) await dropDeletedEverywhere();
    throw failure;
  });

  email.value = "";
  chosenRoleIds.value = undefined;
  chosenScopes.value = [];
  invitedEmail.value = invitation.email;
  emit("issued");
});

async function dropDeletedEverywhere(): Promise<void> {
  await dropDeleted(roleIds);
  const existing = new Set(roles.value?.map(({ id }) => id));
  chosenScopes.value = chosenScopes.value.map((chosen) => ({
    ...chosen,
    roleIds: chosen.roleIds.filter((id) => existing.has(id)),
  }));
}

const emailError = computed(() =>
  isRefusal(error.value, "WORKSPACE_MEMBER_EXISTS")
    ? messages.value.invite.alreadyMember
    : describeEmailRejection(error.value),
);
const problem = computed(() => {
  if (!error.value || emailError.value) return undefined;
  if (chosenScopes.value.length > 0 && isRefusal(error.value, "NOT_FOUND")) {
    return messages.value.invite.scopes.gone;
  }
  return isRoleRejection(error.value)
    ? messages.value.roles.rejected
    : describeApiError(error.value);
});
</script>

<template>
  <section :id="INVITATION_FORM_ID" :aria-labelledby="titleId" class="scroll-mt-20 space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.invite.title }}</h2>

    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <!-- The API validates the field, so the browser's own messages are turned off. -->
    <form class="max-w-md space-y-5" novalidate @submit.prevent="submit">
      <TextField
        v-model="email"
        :label="messages.invite.email"
        type="email"
        name="email"
        autocomplete="off"
        :hint="messages.invite.hint"
        :error="emailError"
      />
      <template v-if="canConfer">
        <LoadFailure v-if="rolesFailure" :error="rolesFailure" @retry="reloadRoles" />
        <template v-else-if="roles">
          <RoleChecklist
            v-if="canAssign"
            v-model="roleIds"
            :legend="
              chosenScopes.length > 0 ? messages.invite.wholeWorkspace : messages.invite.roles
            "
            :roles="roles"
          />
          <InvitationScopes v-model="chosenScopes" :places="places" :roles="roles" />
        </template>
        <p v-else role="status" class="text-sm text-muted-foreground">
          {{ messages.roles.loading }}
        </p>
      </template>
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || isIncomplete"
      >
        {{ isSubmitting ? messages.invite.submitting : messages.invite.submit }}
      </Button>
    </form>

    <div v-if="invitedEmail" role="status" class="space-y-1 text-sm">
      <p class="wrap-anywhere">{{ messages.invite.issued(invitedEmail) }}</p>
      <p>{{ messages.invite.admission }}</p>
    </div>
  </section>
</template>
