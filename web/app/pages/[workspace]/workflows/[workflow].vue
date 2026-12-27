<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { transitionCheckMessages } from "~/messages/transitionChecks";
import { transitionMessages } from "~/messages/transitions";
import { workflowMessages } from "~/messages/workflows";

/**
 * Finds the workflow at the address for every page in the directory [workflow]. Each receives it as the
 * property `workflow`, beside `workspace`, with `change` to change it and `reload` to load it again.
 * Whoever may not read the workflows can still check a transition of the one in a list that they reach, so
 * the address of the check may name that list.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(workflowMessages);
const pageMessages = useMessages(transitionMessages);
const checkMessages = useMessages(transitionCheckMessages);

const {
  can,
  isLoaded: arePermissionsLoaded,
  failure: permissionsFailure,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const { canRead, isDecided } = useWorkflowReading(() => props.workspace);
const {
  workflow,
  failure: workflowFailure,
  reload,
  change,
} = useWorkflow(
  props.workspace.id,
  () => String(route.params.workflow),
  () => (typeof route.query.list === "string" ? route.query.list : undefined),
);

// The API answers BAD_REQUEST for an address that no workflow can have.
const isMissing = computed(
  () =>
    isRefusal(workflowFailure.value, "NOT_FOUND") ||
    isRefusal(workflowFailure.value, "BAD_REQUEST"),
);
const isForbidden = computed(() => isRefusal(workflowFailure.value, "AUTH_FORBIDDEN"));
const failure = computed(() => workflowFailure.value ?? permissionsFailure.value);

useHead({ title: () => (isMissing.value ? messages.value.workflow.missing : undefined) });

/** The pages of the workflow. `isOffered` only keeps the navigation short: each page explains itself. */
const screens = computed(() => {
  if (!workflow.value) return [];
  const path = `/${props.workspace.slug}/workflows/${workflow.value.id}`;
  return [
    {
      path,
      label: pageMessages.value.pages.designer,
      isOffered: canRead.value || !isDecided.value,
    },
    {
      path: `${path}/permissions`,
      label: pageMessages.value.pages.permissions,
      isOffered: can("workspace.manage_roles") || can("workflow.manage"),
    },
    { path: `${path}/check`, label: checkMessages.value.page, isOffered: true },
  ];
});
const offeredScreens = computed(() => screens.value.filter(({ isOffered }) => isOffered));

announceBreadcrumbs(() => {
  const [designer, ...others] = screens.value;
  if (!workflow.value || !designer) return [];
  const current = others.filter(({ path }) => path === route.path);
  const path = designer.isOffered ? designer.path : undefined;
  return [{ label: workflow.value.name, path }, ...current];
});

async function retry(): Promise<void> {
  await Promise.all([reload(), reloadPermissions()]);
}

onScopeDispose(onTabReturn(() => void reload()));
</script>

<template>
  <div class="space-y-8">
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
    <p v-else-if="!workflow || !arePermissionsLoaded" role="status" class="text-muted-foreground">
      {{ messages.workflow.loading }}
    </p>

    <template v-else>
      <SectionNavigation :label="pageMessages.pages.navigation" :links="offeredScreens" />
      <!-- Another workflow starts with new forms. -->
      <NuxtPage
        :workspace="workspace"
        :workflow="workflow"
        :change="change"
        :reload="reload"
        :page-key="(page) => `${workflow?.id}:${String(page.name)}`"
      />
    </template>
  </div>
</template>
