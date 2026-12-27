<script setup lang="ts">
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

type Member = components["schemas"]["v1MemberView"];

/** Everyone in the workspace. With `canRemove`, each of them but the owner can be removed. */
const props = defineProps<{ workspaceId: string; canRemove: boolean }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMemberMessages);
const titleId = useId();

/** Who was removed last. */
const removedEmail = ref<string>();
const notice = useTemplateRef("notice");

function load(page: number) {
  const params = { path: { workspaceId: props.workspaceId }, query: { page } };
  return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/members", { params }));
}

async function remove({ user }: Member, reload: () => Promise<void>): Promise<void> {
  removedEmail.value = undefined;
  const params = { path: { workspaceId: props.workspaceId, userId: user.id } };
  try {
    await unwrap($api.DELETE("/api/v1/workspaces/{workspaceId}/members/{userId}", { params }));
  } catch (error) {
    // They left in the meantime, which is what the owner wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  await reload();
  removedEmail.value = user.email;
  // The row had the focus and is gone.
  await nextTick();
  notice.value?.focus();
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.list.title }}</h2>
    <p
      v-if="removedEmail"
      ref="notice"
      role="status"
      tabindex="-1"
      class="text-sm wrap-anywhere outline-none"
    >
      {{ messages.remove.removed(removedEmail) }}
    </p>
    <PagedList :name="`workspace:${workspaceId}:members`" :load="load" :empty="messages.list.empty">
      <template #summary="{ total }">
        <p class="text-sm text-muted-foreground">{{ messages.list.count(total) }}</p>
      </template>
      <template #default="{ item: member, reload }">
        <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-1">
          <UserCell :user="member.user" />
          <p v-if="member.isOwner" class="rounded-md bg-secondary px-2 py-1 text-xs font-medium">
            {{ messages.list.owner }}
          </p>
        </div>
        <RowAction
          v-if="canRemove && !member.isOwner"
          :label="messages.remove.submit"
          :subject="member.user.email"
          :question="messages.remove.question(member.user.email)"
          :run="() => remove(member, reload)"
        />
      </template>
    </PagedList>
  </section>
</template>
