<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceAccessMessages } from "~/messages/workspaceAccess";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const { $api } = useNuxtApp();
const route = useRoute();
const router = useRouter();
const messages = useMessages(workspaceAccessMessages);
const memberFieldId = useId();
const resourceFieldId = useId();
useHead({ title: () => messages.value.title });

const {
  can,
  userId: ownId,
  isLoaded,
  failure: permissionsFailure,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const canAssign = computed(() => can("membership.assign_roles"));
const {
  items: members,
  failure: membersFailure,
  reload: reloadMembers,
} = useAssignerList(
  () => props.workspace,
  "members",
  (query) => {
    const params = { path: { workspaceId: props.workspace.id }, query };
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/members", { params }));
  },
);

/** The member in the address, so that a reload and Back show the same one, else the user themself. */
const memberId = computed({
  get: () => {
    const { member } = route.query;
    return typeof member === "string" ? member.toLowerCase() : (ownId.value ?? "");
  },
  set: (id) => {
    const member = id === ownId.value ? undefined : id;
    void router.replace({ query: { ...route.query, member } });
  },
});
const isOwnAccess = computed(() => memberId.value === ownId.value);
const chosenMember = computed(
  () => members.value?.find(({ user }) => user.id === memberId.value)?.user,
);
/** `undefined` when the page cannot show the access of the member. */
const title = computed(() => {
  if (isOwnAccess.value) return messages.value.ownAccess;
  return chosenMember.value && messages.value.accessOf(chosenMember.value.name);
});

/** Later specs add projects and folders. */
const resources = computed<[AccessResource, ...AccessResource[]]>(() => [
  { kind: "workspace", id: props.workspace.id, name: props.workspace.name },
]);
const resourceId = ref(props.workspace.id);
const resource = computed(
  () => resources.value.find(({ id }) => id === resourceId.value) ?? resources.value[0],
);

const failure = computed(
  () => permissionsFailure.value ?? (canAssign.value ? membersFailure.value : undefined),
);
const isReady = computed(() => isLoaded.value && (!canAssign.value || members.value !== undefined));

async function retry(): Promise<void> {
  await Promise.all([reloadPermissions(), reloadMembers()]);
}
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-4">
      <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
      <WorkspaceAccessNotice :workspace="workspace" />
    </div>

    <LoadFailure v-if="failure" :error="failure" @retry="retry" />
    <p v-else-if="!isReady" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
    <template v-else>
      <div class="flex flex-wrap gap-4">
        <div v-if="canAssign" class="min-w-0 space-y-2">
          <Label :for="memberFieldId">{{ messages.member }}</Label>
          <NativeSelect
            :id="memberFieldId"
            v-model="memberId"
            class="block touch-target max-w-full"
          >
            <option v-for="{ user } in members" :key="user.id" :value="user.id">
              {{ user.name }} ({{ user.email }})
            </option>
          </NativeSelect>
        </div>
        <div class="min-w-0 space-y-2">
          <Label :for="resourceFieldId">{{ messages.resource }}</Label>
          <NativeSelect
            :id="resourceFieldId"
            v-model="resourceId"
            class="block touch-target max-w-full"
          >
            <option v-for="{ kind, id, name } in resources" :key="id" :value="id">
              {{ messages.resourceKinds[kind] }}: {{ name }}
            </option>
          </NativeSelect>
        </div>
      </div>

      <p v-if="!title">{{ canAssign ? messages.notMember : messages.notPermitted }}</p>
      <MemberAccess
        v-else
        :key="`${memberId}:${resource.kind}:${resource.id}`"
        :workspace="workspace"
        :user-id="memberId"
        :title="title"
        :resource="resource"
      />
    </template>
  </div>
</template>
