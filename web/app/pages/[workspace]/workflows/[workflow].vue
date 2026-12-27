<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { workflowMessages } from "~/messages/workflows";

/**
 * One workflow. Each section is a component of its own, which reads `workflow` and changes it through
 * `change`, so that a new section needs nothing from the others.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(workflowMessages);
const common = useMessages(commonMessages);
const detailsTitleId = useId();

const {
  can,
  isLoaded: arePermissionsLoaded,
  failure: permissionsFailure,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const {
  categories,
  failure: categoriesFailure,
  reload: reloadCategories,
} = useStatusCategories(props.workspace.id);
const {
  workflow,
  failure: workflowFailure,
  reload: reloadWorkflow,
  change,
} = useWorkflow(props.workspace.id, () => String(route.params.workflow));

const canManage = computed(() => can("workflow.manage"));
// The API answers BAD_REQUEST for an address that no workflow can have.
const isMissing = computed(
  () =>
    isRefusal(workflowFailure.value, "NOT_FOUND") ||
    isRefusal(workflowFailure.value, "BAD_REQUEST"),
);
const isForbidden = computed(() => isRefusal(workflowFailure.value, "AUTH_FORBIDDEN"));
const failure = computed(
  () => workflowFailure.value ?? categoriesFailure.value ?? permissionsFailure.value,
);

useHead({
  title: () => (isMissing.value ? messages.value.workflow.missing : workflow.value?.name),
});
announceBreadcrumbs(() =>
  workflow.value ? [{ label: workflow.value.name, path: route.path }] : [],
);

const hasUnsavedEdits = collectUnsavedEdits();
const isRemoved = ref(false);

async function reload(): Promise<void> {
  await Promise.all([reloadWorkflow(), reloadCategories()]);
}

async function retry(): Promise<void> {
  await Promise.all([reload(), reloadPermissions()]);
}

onScopeDispose(onTabReturn(() => void reload()));
</script>

<template>
  <div class="space-y-10">
    <WorkspaceAccessNotice :workspace="workspace" />

    <div v-if="isMissing" class="space-y-4">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.workflow.missing }}</h1>
      <p class="text-muted-foreground">{{ messages.workflow.missingDetail }}</p>
      <NuxtLink
        :to="`/${workspace.slug}/workflows`"
        :class="buttonVariants({ class: 'touch-target' })"
      >
        {{ messages.workflow.backToList }}
      </NuxtLink>
    </div>
    <p v-else-if="isForbidden">{{ messages.notPermitted }}</p>
    <LoadFailure v-else-if="failure" :error="failure" @retry="retry" />
    <p
      v-else-if="!workflow || !categories || !arePermissionsLoaded"
      role="status"
      class="text-muted-foreground"
    >
      {{ messages.workflow.loading }}
    </p>

    <!-- Another workflow starts with new forms. -->
    <div v-else :key="workflow.id" class="space-y-10">
      <PageHeading
        :title="workflow.name"
        :detail="messages.workflow.detail(workspace.name)"
        class="wrap-anywhere"
      >
        <template v-if="!canManage">
          <p v-if="workflow.description" class="whitespace-pre-line">{{ workflow.description }}</p>
          <p class="text-sm">{{ messages.workflow.readOnly }}</p>
        </template>
      </PageHeading>

      <section v-if="canManage" :aria-labelledby="detailsTitleId" class="space-y-4">
        <h2 :id="detailsTitleId" class="text-xl font-semibold">{{ messages.workflow.details }}</h2>
        <WorkflowDetailsForm :workspace-id="workspace.id" :workflow="workflow" :change="change" />
      </section>
      <WorkflowStatuses
        :workspace="workspace"
        :workflow="workflow"
        :categories="categories"
        :can-manage="canManage"
        :change="change"
      />
      <WorkflowRemoval
        v-if="canManage"
        :workspace="workspace"
        :workflow="workflow"
        @removed="isRemoved = true"
      />
    </div>
    <LeaveConfirmation :is-edited="hasUnsavedEdits && !isRemoved" :detail="common.leave.unsaved" />
  </div>
</template>
