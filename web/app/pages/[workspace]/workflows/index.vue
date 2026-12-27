<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { workflowMessages } from "~/messages/workflows";
import { workspaceMessages } from "~/messages/workspaces";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workflowMessages);
const workspaces = useMessages(workspaceMessages);
const common = useMessages(commonMessages);
const listTitleId = useId();
const categoriesTitleId = useId();
const createTitleId = useId();
useHead({ title: () => messages.value.title });
const hasUnsavedEdits = collectUnsavedEdits();

const { can, failure, reload } = useWorkspacePermissions(() => props.workspace);
const { canRead, isDecided } = useWorkflowReading(() => props.workspace);
const {
  entries: categories,
  failure: categoriesFailure,
  reload: reloadCategories,
} = useStatusCategories(props.workspace.id);
const { loadWorkflows } = useWorkflowRequests(props.workspace.id);

function loadPage(page: number) {
  return loadWorkflows({ page });
}
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-4">
      <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
      <WorkspaceAccessNotice :workspace="workspace" />
    </div>

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!isDecided" role="status" class="text-muted-foreground">
      {{ workspaces.permissionsLoading }}
    </p>
    <p v-else-if="!canRead">{{ messages.notPermitted }}</p>
    <template v-else>
      <section :aria-labelledby="listTitleId" class="space-y-4">
        <h2 :id="listTitleId" class="text-xl font-semibold">{{ messages.list.title }}</h2>
        <PagedList
          v-slot="{ item: workflow }"
          :name="`workspace:${workspace.id}:workflows`"
          :load="loadPage"
          :empty="messages.list.empty"
          refresh-on-return
        >
          <div class="space-y-1">
            <NuxtLink
              :to="`/${workspace.slug}/workflows/${workflow.id}`"
              class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline underline-offset-4"
            >
              {{ workflow.name }}
            </NuxtLink>
            <p v-if="workflow.description" class="text-sm wrap-anywhere text-muted-foreground">
              {{ workflow.description }}
            </p>
            <p class="text-sm">{{ messages.list.statuses(workflow.statuses.length) }}</p>
          </div>
        </PagedList>
      </section>

      <section :aria-labelledby="categoriesTitleId" class="space-y-2">
        <h2 :id="categoriesTitleId" class="text-xl font-semibold">
          {{ messages.categories.title }}
        </h2>
        <p class="text-sm text-muted-foreground">{{ messages.categories.detail }}</p>
        <NuxtLink
          :to="`/${workspace.slug}/workflows/categories`"
          class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
        >
          {{ messages.categories.open }}
        </NuxtLink>
      </section>

      <section v-if="can('workflow.manage')" :aria-labelledby="createTitleId" class="space-y-4">
        <h2 :id="createTitleId" class="text-xl font-semibold">{{ messages.create.title }}</h2>
        <LoadFailure
          v-if="categoriesFailure"
          :error="categoriesFailure"
          @retry="reloadCategories"
        />
        <WorkflowCreation v-else-if="categories" :workspace="workspace" :categories="categories" />
      </section>
    </template>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
