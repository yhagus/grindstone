<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/**
 * Invites an address into the workspace and explains how that person finds the invitation. Those who may
 * assign roles also choose which ones it confers.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();
const emit = defineEmits<{ issued: [] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMemberMessages);
const { describeApiError, describeEmailRejection } = useApiErrorMessages();
const titleId = useId();

const { can } = useWorkspacePermissions(() => props.workspace);
const canAssign = computed(() => can("membership.assign_roles"));
const {
  items: roles,
  failure: rolesFailure,
  reload: reloadRoles,
} = useWorkspaceRoles(() => props.workspace);

const email = ref("");
/** What the user chose. Until then the preset Member is selected, if the workspace still has it. */
const chosenRoleIds = shallowRef<string[]>();
const roleIds = computed({
  get: () =>
    chosenRoleIds.value ??
    (roles.value ?? []).filter(({ preset }) => preset === "member").map(({ id }) => id),
  set: (ids) => {
    chosenRoleIds.value = ids;
  },
});
/** Without the list nobody could see which roles the invitation leaves out. */
const isIncomplete = computed(() => canAssign.value && !roles.value);
/** Who was invited last. */
const invitedEmail = ref<string>();

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (isIncomplete.value) return;
  invitedEmail.value = undefined;
  // The scope of the whole workspace has the ID of the workspace.
  const conferred = { scopeId: props.workspace.id, roleIds: roleIds.value };
  const assignments = canAssign.value && conferred.roleIds.length > 0 ? [conferred] : undefined;
  const request = $api.POST("/api/v1/workspaces/{workspaceId}/invitations", {
    params: { path: { workspaceId: props.workspace.id } },
    body: { email: email.value, assignments },
  });
  const invitation = await unwrap(request).catch(async (failure: unknown) => {
    if (isRoleRejection(failure)) await showCurrentRoles();
    throw failure;
  });

  email.value = "";
  chosenRoleIds.value = undefined;
  invitedEmail.value = invitation.email;
  emit("issued");
});

const emailError = computed(() =>
  isRefusal(error.value, "WORKSPACE_MEMBER_EXISTS")
    ? messages.value.invite.alreadyMember
    : describeEmailRejection(error.value),
);
const problem = computed(() => {
  if (!error.value || emailError.value) return undefined;
  return isRoleRejection(error.value)
    ? messages.value.roles.rejected
    : describeApiError(error.value);
});

/** Leaves out the selected roles that were deleted. */
async function showCurrentRoles(): Promise<void> {
  await reloadRoles();
  roleIds.value = roleIds.value.filter((id) => roles.value?.some((role) => role.id === id));
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.invite.title }}</h2>

    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <!-- The API validates the field, so the browser's own messages are turned off. -->
    <form class="max-w-sm space-y-5" novalidate @submit.prevent="submit">
      <TextField
        v-model="email"
        :label="messages.invite.email"
        type="email"
        name="email"
        autocomplete="off"
        :hint="messages.invite.hint"
        :error="emailError"
      />
      <template v-if="canAssign">
        <LoadFailure v-if="rolesFailure" :error="rolesFailure" @retry="reloadRoles" />
        <RoleChecklist
          v-else-if="roles"
          v-model="roleIds"
          :legend="messages.invite.roles"
          :roles="roles"
        />
        <p v-else role="status" class="text-sm text-muted-foreground">
          {{ messages.roles.loading }}
        </p>
      </template>
      <Button
        type="submit"
        class="aria-disabled:opacity-50"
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
