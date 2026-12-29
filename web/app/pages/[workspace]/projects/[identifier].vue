<script setup lang="ts">
import type { RouteLocationNormalized } from "vue-router";

import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";
import { cycleMessages } from "~/messages/cycles";
import { moduleMessages } from "~/messages/modules";
import { projectMessages } from "~/messages/projects";
import { workItemMessages } from "~/messages/workItems";

/**
 * Finds the project at the address for every page in the directory [identifier], which receives it as the
 * property `project`, beside `workspace`. The address can hold the ID of the project instead of its identifier.
 * Only this way do those who reach just a folder of it find the pages with `isOpenToPart`, which then receive
 * a `PlanningProject`: the API tells these users neither the name nor the identifier.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const router = useRouter();
const messages = useMessages(projectMessages);
const workItemTexts = useMessages(workItemMessages);
const cycleTexts = useMessages(cycleMessages);
const moduleTexts = useMessages(moduleMessages);
const automationTexts = useMessages(automationMessages);
const { project, isUnavailable, failure, reload } = useProjectAddress(props.workspace.id);
useProjectAccess(project, isUnavailable, reload);

const { tree, isLoading: isTreeLoading } = useWorkspaceTree();
const { nameEntry } = useTreeNames();
/** The project whose ID is in the address, as the tree knows it. */
const projectById = computed(() => {
  if (!isUnavailable.value) return undefined;
  const id = String(route.params.identifier).toLowerCase();
  return tree.value?.projects.find((entry) => entry.id === id);
});
const partOfProject = computed<PlanningProject | undefined>(() => {
  const { value: entry } = projectById;
  if (!entry?.isPathOnly || !route.meta.isOpenToPart) return undefined;
  return { id: entry.id, permissions: [] };
});
/** Only the tree tells whether the address holds an ID. */
const isDeciding = computed(() => !tree.value && isTreeLoading.value);

useHead({
  title: () =>
    isUnavailable.value && !partOfProject.value && !isDeciding.value
      ? messages.value.unavailable.title
      : undefined,
});

/** The pages of the project. `isOffered` only keeps the navigation short: each page explains itself. */
const screens = computed(() => {
  if (!project.value) return [];
  const { permissions, features } = project.value;
  const path = toProjectPath(props.workspace.slug, project.value);
  const openFeatures = listOpenFeatures(features).map(({ key }) => key);
  return [
    { path, label: messages.value.overview.title, isOffered: true },
    {
      path: `${path}/work-items`,
      label: workItemTexts.value.project.title,
      isOffered: openFeatures.includes("work_items"),
    },
    {
      path: `${path}/cycles`,
      label: cycleTexts.value.title,
      isOffered: openFeatures.includes("cycles"),
    },
    {
      path: `${path}/modules`,
      label: moduleTexts.value.title,
      isOffered: openFeatures.includes("modules"),
    },
    {
      path: `${path}/members`,
      label: messages.value.members.title,
      isOffered: permissions.includes("membership.assign_roles"),
    },
    {
      path: `${path}/automation`,
      label: automationTexts.value.title,
      isOffered: AUTOMATION_READING_PERMISSIONS.some((each) => permissions.includes(each)),
    },
    {
      path: `${path}/settings`,
      label: messages.value.settings.title,
      isOffered: permissions.includes("project.update") || permissions.includes("project.delete"),
    },
  ];
});
const offeredScreens = computed(() => screens.value.filter(({ isOffered }) => isOffered));

/** Whether the open page is the one at `path` or below it. */
function isWithin(path: string): boolean {
  return route.path === path || route.path.startsWith(`${path}/`);
}

announceBreadcrumbs(() => {
  if (partOfProject.value && projectById.value) {
    const path = toProjectPath(props.workspace.slug, partOfProject.value);
    const openPages = [
      { label: cycleTexts.value.title, path: `${path}/cycles` },
      { label: moduleTexts.value.title, path: `${path}/modules` },
    ].filter((page) => isWithin(page.path));
    return [{ label: nameEntry(projectById.value) }, ...openPages];
  }
  const [overview, ...others] = screens.value;
  if (!project.value || !overview) return [];
  const current = others.filter(({ path }) => isWithin(path));
  const icon = findTreeIcon("project", project.value.icon);
  return [{ label: project.value.name, path: overview.path, icon }, ...current];
});

/** Another cycle or module has the same page, but everything on it is another. */
function toPageKey(projectId: string | undefined, page: RouteLocationNormalized): string {
  const { cycle, module } = page.params;
  return [projectId, String(page.name), cycle, module].filter(Boolean).join(":");
}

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
watch(
  projectById,
  (entry) => {
    if (entry?.isPathOnly === false && entry.kind === "project") {
      void showCurrentAddress(entry.identifier);
    }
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
      :page-key="(page) => toPageKey(project?.id, page)"
    />
  </div>

  <NuxtPage
    v-else-if="partOfProject"
    :workspace="workspace"
    :project="partOfProject"
    :page-key="(page) => toPageKey(partOfProject?.id, page)"
  />

  <div v-else-if="isUnavailable && !isDeciding" class="space-y-4">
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
