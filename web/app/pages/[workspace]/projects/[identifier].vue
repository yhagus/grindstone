<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { projectMessages } from "~/messages/projects";
import { workItemMessages } from "~/messages/workItems";

/**
 * Finds the project at the address for every page in the directory [identifier], which receives it as the
 * property `project`, beside `workspace`.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const router = useRouter();
const messages = useMessages(projectMessages);
const workItemTexts = useMessages(workItemMessages);
const { project, isUnavailable, failure, reload } = useProjectAddress(props.workspace.id);
useProjectAccess(project, isUnavailable, reload);

useHead({
  title: () => (isUnavailable.value ? messages.value.unavailable.title : undefined),
});

/** The pages of the project. `isOffered` only keeps the navigation short: each page explains itself. */
const screens = computed(() => {
  if (!project.value) return [];
  const { identifier, permissions, features } = project.value;
  const path = `/${props.workspace.slug}/projects/${identifier}`;
  return [
    { path, label: messages.value.overview.title, isOffered: true },
    {
      path: `${path}/work-items`,
      label: workItemTexts.value.project.title,
      isOffered: listOpenFeatures(features).some(({ key }) => key === "work_items"),
    },
    {
      path: `${path}/members`,
      label: messages.value.members.title,
      isOffered: permissions.includes("membership.assign_roles"),
    },
    {
      path: `${path}/settings`,
      label: messages.value.settings.title,
      isOffered: permissions.includes("project.update") || permissions.includes("project.delete"),
    },
  ];
});
const offeredScreens = computed(() => screens.value.filter(({ isOffered }) => isOffered));

announceBreadcrumbs(() => {
  const [overview, ...others] = screens.value;
  if (!project.value || !overview) return [];
  const current = others.filter(({ path }) => path === route.path);
  const icon = findTreeIcon("project", project.value.icon);
  return [{ label: project.value.name, path: overview.path, icon }, ...current];
});

/** Puts the current identifier in place of a former one. The rest of the link stays. */
async function showCurrentAddress(identifier: string): Promise<void> {
  const { name, params, query, hash } = router.currentRoute.value;
  // The user may have left for a page outside any project.
  if (!params.identifier || params.identifier === identifier) return;
  await router.replace({ name, params: { ...params, identifier }, query, hash });
}

watch(
  // Also another spelling of the same address, such as /projects/atl, which changes nothing else.
  [() => project.value?.identifier, () => route.params.identifier],
  ([identifier]) => {
    if (identifier) void showCurrentAddress(identifier);
  },
  { immediate: true },
);
</script>

<template>
  <div v-if="project" class="space-y-8">
    <SectionNavigation :label="messages.navigation" :links="offeredScreens" />
    <ArchivedNotice
      v-if="project.archivedAt"
      :project-id="project.id"
      :archived-at="project.archivedAt"
    />
    <NuxtPage
      :workspace="workspace"
      :project="project"
      :page-key="(page) => `${project?.id}:${String(page.name)}`"
    />
  </div>

  <div v-else-if="isUnavailable" class="space-y-4">
    <h1 class="text-3xl font-semibold tracking-tight">{{ messages.unavailable.title }}</h1>
    <p class="text-lg text-muted-foreground">{{ messages.unavailable.detail }}</p>
    <NuxtLink
      :to="`/${workspace.slug}/projects`"
      :class="buttonVariants({ size: 'lg', class: 'mt-2 touch-target' })"
    >
      {{ messages.unavailable.backToList }}
    </NuxtLink>
  </div>

  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-muted-foreground">{{ messages.loading }}</p>
</template>
