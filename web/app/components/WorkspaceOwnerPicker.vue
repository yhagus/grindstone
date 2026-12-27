<script setup lang="ts">
import type { components } from "~/generated/api";
import { accessManagementMessages } from "~/messages/accessManagement";
import { workspaceMessages } from "~/messages/workspaces";

type User = components["schemas"]["v1UserView"];

/** Finds the Staff user who will own a workspace. It holds a form, so keep it out of another one. */
defineProps<{ error?: string }>();
/** The user may not search for users, so the page has to ask for the owner in another way. */
const emit = defineEmits<{ searchForbidden: [] }>();
const owner = defineModel<User | undefined>({ required: true });

const messages = useMessages(workspaceMessages);
const accessManagement = useMessages(accessManagementMessages);
const { search, load: loadUsers } = useUserSearch(() => "staff");
const titleId = useId();
const group = useTemplateRef("group");

const load = computed(() => {
  const request = loadUsers.value;
  return async (page: number) => {
    try {
      return await request(page);
    } catch (failure) {
      if (isRefusal(failure, "AUTH_FORBIDDEN")) emit("searchForbidden");
      throw failure;
    }
  };
});

function isEligible(user: User): boolean {
  return user.identities.some(({ identityType, enabled }) => identityType === "staff" && enabled);
}

async function select(user: User | undefined): Promise<void> {
  owner.value = user;
  search.value = "";
  // The button had the focus and is gone.
  await nextTick();
  group.value?.focus();
}
</script>

<template>
  <div
    ref="group"
    role="group"
    tabindex="-1"
    :aria-labelledby="titleId"
    class="space-y-3 outline-none"
  >
    <div class="space-y-1">
      <p :id="titleId" class="text-sm font-medium">{{ messages.owner.title }}</p>
      <p v-if="error" role="alert" class="text-sm text-destructive">{{ error }}</p>
      <p v-else-if="!owner" class="text-sm text-muted-foreground">{{ messages.owner.hint }}</p>
    </div>

    <template v-if="owner">
      <UserCell :user="owner" />
      <Button variant="outline" size="sm" @click="select(undefined)">
        {{ messages.owner.chooseAnother }}
      </Button>
    </template>

    <template v-else>
      <UserSearch v-model="search" />
      <PagedList
        v-if="search"
        v-slot="{ item: user }"
        name="workspace-owners"
        :load="load"
        :empty="accessManagement.noUsers"
      >
        <UserCell :user="user" />
        <Button
          v-if="isEligible(user)"
          variant="outline"
          size="sm"
          :aria-label="`${messages.owner.choose}: ${user.email}`"
          @click="select(user)"
        >
          {{ messages.owner.choose }}
        </Button>
        <p v-else class="text-sm text-muted-foreground">{{ messages.owner.staffDisabled }}</p>
      </PagedList>
    </template>
  </div>
</template>
