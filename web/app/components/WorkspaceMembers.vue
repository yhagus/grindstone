<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

type Member = components["schemas"]["v1MemberView"];
type Workspace = components["schemas"]["v1WorkspaceView"];
type Outcome = "removed" | "transferred" | "ineligible" | "rolesSaved";

/**
 * Everyone in the workspace. Those who may can remove each of them but the owner, and the owner can
 * make each of them the owner. Nobody removes themself here, because they can leave. Those who assign roles
 * see and change what everybody holds.
 */
const props = defineProps<{ workspace: Workspace }>();
/** Somebody else owns the workspace now. */
const emit = defineEmits<{ transferred: [workspace: Workspace] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMemberMessages);
const {
  can,
  isOwner,
  userId,
  permissions,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const wholeWorkspace = computed<AssignmentScope>(() => ({
  kind: "workspace",
  id: props.workspace.id,
  ownPermissions: permissions.value,
}));
const {
  items: assignments,
  failure: assignmentsFailure,
  reload: reloadAssignments,
} = useWorkspaceAssignments(() => props.workspace, wholeWorkspace);
const titleId = useId();
const route = useRoute();
const memberPage = ref(1);
const pageSize = 20;
watch(
  () => [route.query.member, route.query.position],
  ([member, position]) => {
    const index = Number(position);
    memberPage.value =
      member && Number.isSafeInteger(index) && index > 0 ? Math.ceil(index / pageSize) : 1;
  },
  { immediate: true },
);
const listKey = `workspace:${props.workspace.id}:members`;

/** How the last action on a member ended, unless its row explains that. */
const outcome = ref<{ kind: Outcome; email: string }>();
const notice = useTemplateRef("notice");
const noticeText = computed(() => {
  if (!outcome.value) return undefined;
  const { kind, email } = outcome.value;
  if (kind === "removed") return messages.value.remove.removed(email);
  if (kind === "rolesSaved") return messages.value.roles.saved(email);
  return messages.value.transfer[kind](email);
});

// The list says who the owner is, and the ownership can also change in another tab.
watch(
  () => props.workspace.ownerId,
  () => refreshNuxtData(listKey),
);

function load(page: number) {
  const params = { path: { workspaceId: props.workspace.id }, query: { page, limit: pageSize } };
  return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/members", { params }));
}

function scrollToMember(element: unknown, member: Member): void {
  if (element instanceof HTMLElement && member.id === route.query.member) {
    element.scrollIntoView({ block: "nearest" });
  }
}

function rolesOf({ user }: Member) {
  return assignments.value?.find((assignment) => assignment.user.id === user.id)?.roles ?? [];
}

function describeRoles(member: Member): string {
  const names = rolesOf(member).map(({ name }) => name);
  return names.length > 0 ? messages.value.roles.held(names.join(", ")) : messages.value.roles.none;
}

async function handleRolesSaved({ user }: Member): Promise<void> {
  outcome.value = undefined;
  // One's own permissions follow from the roles, and the assignments are loaded again with them.
  await (user.id === userId.value ? reloadPermissions() : reloadAssignments());
  await showOutcome("rolesSaved", user.email);
}

async function remove({ user }: Member, reload: () => Promise<void>): Promise<void> {
  outcome.value = undefined;
  const params = { path: { workspaceId: props.workspace.id, userId: user.id } };
  try {
    await unwrap($api.DELETE("/api/v1/workspaces/{workspaceId}/members/{userId}", { params }));
  } catch (error) {
    // They left in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  await reload();
  await showOutcome("removed", user.email);
}

async function transfer({ user }: Member, reload: () => Promise<void>): Promise<void> {
  outcome.value = undefined;
  const request = $api.POST("/api/v1/workspaces/{workspaceId}/transfer-ownership", {
    params: { path: { workspaceId: props.workspace.id } },
    body: { successorId: user.id },
  });
  try {
    emit("transferred", await unwrap(request));
  } catch (error) {
    if (!isRefusal(error, "WORKSPACE_SUCCESSOR_INELIGIBLE")) throw error;
    await reload();
    return showOutcome("ineligible", user.email);
  }
  await showOutcome("transferred", user.email);
}

/** Moves the focus to the explanation, because the row that had it may be gone. */
async function showOutcome(kind: Outcome, email: string): Promise<void> {
  outcome.value = { kind, email };
  await nextTick();
  notice.value?.focus();
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.list.title }}</h2>
    <p
      v-if="outcome"
      ref="notice"
      :role="outcome.kind === 'ineligible' ? 'alert' : 'status'"
      tabindex="-1"
      class="text-sm wrap-anywhere outline-none"
      :class="{ 'text-destructive': outcome.kind === 'ineligible' }"
    >
      {{ noticeText }}
    </p>
    <LoadFailure
      v-if="can('membership.assign_roles') && assignmentsFailure"
      :error="assignmentsFailure"
      @retry="reloadAssignments"
    />
    <PagedList v-model:page="memberPage" :name="listKey" :load="load" :empty="messages.list.empty">
      <template #summary="{ total }">
        <p class="text-sm text-muted-foreground">{{ messages.list.count(total) }}</p>
        <p v-if="isOwner && total === 1" class="text-sm">{{ messages.transfer.onlyMember }}</p>
      </template>
      <template #default="{ item: member, reload }">
        <div
          class="flex flex-wrap items-start justify-between gap-x-4 gap-y-1"
          :class="{ 'rounded-md bg-theme-subtle p-2': member.id === route.query.member }"
          :aria-current="member.id === route.query.member ? 'true' : undefined"
          :ref="(element) => scrollToMember(element, member)"
        >
          <UserCell :user="member.user" />
          <p v-if="member.isOwner" class="rounded-md bg-secondary px-2 py-1 text-xs font-medium">
            {{ messages.list.owner }}
          </p>
        </div>
        <p v-if="assignments" class="text-sm wrap-anywhere">{{ describeRoles(member) }}</p>
        <div class="flex flex-wrap items-start gap-2 empty:hidden">
          <MemberRolesEditor
            v-if="assignments"
            :workspace="workspace"
            :scope="wholeWorkspace"
            :user="member.user"
            :held="rolesOf(member)"
            :reload="reloadAssignments"
            @saved="handleRolesSaved(member)"
          />
          <RowAction
            v-if="isOwner && !member.isOwner"
            :label="messages.transfer.submit"
            :subject="member.user.email"
            :question="messages.transfer.question(member.user.name, member.user.email)"
            :run="() => transfer(member, reload)"
          />
          <RowAction
            v-if="can('membership.remove') && !member.isOwner && member.user.id !== userId"
            :label="messages.remove.submit"
            :subject="member.user.email"
            :question="messages.remove.question(member.user.email)"
            :run="() => remove(member, reload)"
          />
        </div>
      </template>
    </PagedList>
  </section>
</template>
