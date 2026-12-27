<script setup lang="ts">
import { workspaceRoleMessages } from "~/messages/workspaceRoles";

/** The roles of the workspace by name. With `canManage`, they can be duplicated and deleted. */
const props = defineProps<{ workspace: { id: string; slug: string }; canManage: boolean }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceRoleMessages);
const titleId = useId();
const notice = useTemplateRef("notice");
/** The role that was deleted last. */
const removedName = ref<string>();

function load(page: number) {
  const params = { path: { workspaceId: props.workspace.id }, query: { page } };
  return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/roles", { params }));
}

async function remove(role: WorkspaceRole, reload: () => Promise<void>): Promise<void> {
  removedName.value = undefined;
  const params = { path: { workspaceId: props.workspace.id, roleId: role.id } };
  try {
    await unwrap($api.DELETE("/api/v1/workspaces/{workspaceId}/roles/{roleId}", { params }));
  } catch (error) {
    // Somebody deleted it in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  await reload();
  removedName.value = role.name;
  // The row that had the focus is gone.
  await nextTick();
  notice.value?.focus();
}

function explainRemoval(error: unknown): string | undefined {
  return isRefusal(error, "ROLE_IN_USE") ? messages.value.remove.inUse : undefined;
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.list.title }}</h2>
    <p
      v-if="removedName"
      ref="notice"
      role="status"
      tabindex="-1"
      class="text-sm wrap-anywhere outline-none"
    >
      {{ messages.remove.removed(removedName) }}
    </p>
    <PagedList
      v-slot="{ item: role, reload }"
      :name="`workspace:${workspace.id}:roles`"
      :load="load"
      :empty="messages.list.empty"
      refresh-on-return
    >
      <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-1">
        <div class="min-w-0 space-y-1">
          <NuxtLink
            :to="`/${workspace.slug}/roles/${role.id}`"
            class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline underline-offset-4"
          >
            {{ role.name }}
          </NuxtLink>
          <p v-if="role.description" class="text-sm wrap-anywhere text-muted-foreground">
            {{ role.description }}
          </p>
        </div>
        <PresetMark :preset="role.preset" />
      </div>
      <div v-if="canManage" class="flex flex-wrap items-start gap-2">
        <RoleDuplication :workspace="workspace" :role="role" />
        <RowAction
          :label="messages.remove.submit"
          :subject="role.name"
          :question="messages.remove.question(role.name)"
          :run="() => remove(role, reload)"
          :explain="explainRemoval"
        />
      </div>
    </PagedList>
  </section>
</template>
