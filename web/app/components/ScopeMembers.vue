<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { scopeMemberMessages } from "~/messages/scopeMembers";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

type Assignment = components["schemas"]["v1ScopeAssignmentView"];
type User = Assignment["user"];

/**
 * Who holds roles in a project or folder itself, for those who assign them there. They give a role to another
 * member of the workspace, change what somebody holds and take it away.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  scope: MemberScope;
  /** Whether only roles in the scope itself count there. */
  isRestricted: boolean;
  /** Asks the API again what the user may do there, unless the tree of the workspace says that. */
  reloadPermissions?: () => Promise<void>;
}>();
/** The user follows a link to another page. */
const emit = defineEmits<{ left: [] }>();

const { $api } = useNuxtApp();
const messages = useMessages(scopeMemberMessages);
const memberMessages = useMessages(workspaceMemberMessages);
const listTitleId = useId();
const addTitleId = useId();
const personId = useId();

const profile = useLoadedProfile();
const { can } = useWorkspacePermissions(() => props.workspace);
const {
  items: assignments,
  failure: assignmentsFailure,
  reload: reloadAssignments,
} = useWorkspaceAssignments(
  () => props.workspace,
  () => props.scope,
);
const {
  data: members,
  error: membersError,
  refresh: refreshMembers,
} = useWorkspaceMembers(props.workspace.id);

/** The member who is about to get a first role here. Empty until one is chosen. */
const chosenId = ref("");
const chosen = computed(() => members.value?.find(({ user }) => user.id === chosenId.value)?.user);
/** Whoever holds a role already is in the list instead. */
const candidates = computed(() =>
  (members.value ?? [])
    .map(({ user }) => user)
    .filter(({ id }) => id === chosenId.value || rolesOf(id).length === 0),
);

/** What the last change did. */
const outcome = ref<string>();
const notice = useTemplateRef("notice");

function rolesOf(userId: string): Assignment["roles"] {
  return assignments.value?.find(({ user }) => user.id === userId)?.roles ?? [];
}

function describeRoles({ roles }: Assignment): string {
  return memberMessages.value.roles.held(roles.map(({ name }) => name).join(", "));
}

async function handleSaved(user: User): Promise<void> {
  chosenId.value = "";
  await showOutcome(user, memberMessages.value.roles.saved(user.email));
}

async function remove({ user, roles }: Assignment): Promise<void> {
  const request = $api.PUT(
    "/api/v1/workspaces/{workspaceId}/scopes/{scopeId}/assignments/{userId}",
    {
      params: {
        path: { workspaceId: props.workspace.id, scopeId: props.scope.id, userId: user.id },
      },
      body: { roleIds: [], expectedRoleIds: roles.map(({ id }) => id) },
    },
  );
  try {
    await unwrap(request);
  } catch (failure) {
    if (isRefusal(failure, "ASSIGNMENTS_CHANGED")) await reloadAssignments();
    throw failure;
  }
  await showOutcome(user, messages.value.removed[props.scope.kind](user.email));
}

/** Loads what the change of the roles of `user` affects and moves the focus to `text`. */
async function showOutcome(user: User, text: string): Promise<void> {
  outcome.value = undefined;
  // One's own permissions follow from the roles, and the assignments are loaded again with them.
  const isOwn = user.id === profile.value?.id;
  await (isOwn && props.reloadPermissions ? props.reloadPermissions() : reloadAssignments());
  outcome.value = text;
  await nextTick();
  notice.value?.focus();
}

function askToRemove({ user }: Assignment): string {
  const { question, questionRestricted, questionSelf } = messages.value;
  const { kind } = props.scope;
  if (user.id === profile.value?.id) return questionSelf[kind];
  return props.isRestricted ? questionRestricted[kind](user.email) : question[kind](user.email);
}

function explainRemoval(error: unknown): string | undefined {
  if (isRefusal(error, "ASSIGNMENTS_CHANGED")) return messages.value.changedMeanwhile;
  return isRefusal(error, "DELEGATION_EXCEEDED") ? messages.value.removalExceeds : undefined;
}

async function retry(): Promise<void> {
  await Promise.all([reloadAssignments(), refreshMembers()]);
}
</script>

<template>
  <LoadFailure
    v-if="assignmentsFailure || membersError"
    :error="assignmentsFailure ?? membersError?.cause"
    @retry="retry"
  />
  <p v-else-if="!assignments || !members" role="status" class="text-muted-foreground">
    {{ messages.loading }}
  </p>
  <div v-else class="space-y-10">
    <section :aria-labelledby="listTitleId" class="space-y-4">
      <h2 :id="listTitleId" class="text-xl font-semibold">{{ messages.listTitle[scope.kind] }}</h2>
      <p
        v-if="outcome"
        ref="notice"
        role="status"
        tabindex="-1"
        class="text-sm wrap-anywhere outline-none"
      >
        {{ outcome }}
      </p>
      <p v-if="assignments.length === 0" class="text-muted-foreground">
        {{ messages.empty[scope.kind] }}
      </p>
      <ul v-else class="divide-y border-y">
        <li v-for="assignment in assignments" :key="assignment.user.id" class="space-y-3 py-4">
          <UserCell :user="assignment.user" />
          <p class="text-sm wrap-anywhere">{{ describeRoles(assignment) }}</p>
          <div class="flex flex-wrap items-start gap-2">
            <MemberRolesEditor
              :workspace="workspace"
              :scope="scope"
              :user="assignment.user"
              :held="assignment.roles"
              :reload="reloadAssignments"
              @saved="handleSaved(assignment.user)"
            />
            <RowAction
              :label="messages.remove"
              :subject="assignment.user.email"
              :question="askToRemove(assignment)"
              :run="() => remove(assignment)"
              :explain="explainRemoval"
            />
          </div>
        </li>
      </ul>
    </section>

    <section :aria-labelledby="addTitleId" class="max-w-xl space-y-4">
      <div class="space-y-1">
        <h2 :id="addTitleId" class="text-xl font-semibold">{{ messages.addTitle }}</h2>
        <p class="text-sm text-muted-foreground">{{ messages.addDetail[scope.kind] }}</p>
      </div>
      <div class="grid gap-2">
        <Label :for="personId">{{ messages.person }}</Label>
        <NativeSelect :id="personId" v-model="chosenId" class="w-full">
          <option value="">{{ messages.choosePerson }}</option>
          <option v-for="user in candidates" :key="user.id" :value="user.id">
            {{ user.name }} ({{ user.email }})
          </option>
        </NativeSelect>
      </div>
      <div v-if="chosen" class="rounded-md border p-3">
        <MemberRolesForm
          :key="chosen.id"
          :workspace="workspace"
          :scope="scope"
          :user="chosen"
          :held="rolesOf(chosen.id)"
          :reload="reloadAssignments"
          @saved="handleSaved(chosen)"
          @cancelled="chosenId = ''"
        />
      </div>
      <NuxtLink
        v-if="can('membership.invite')"
        :to="{
          path: `/${workspace.slug}/members`,
          query: { scope: scope.id },
          hash: `#${INVITATION_FORM_ID}`,
        }"
        :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
        @click="emit('left')"
      >
        {{ messages.invite }}
      </NuxtLink>
    </section>
  </div>
</template>
