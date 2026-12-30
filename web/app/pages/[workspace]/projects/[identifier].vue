<script setup lang="ts">
import type { RouteLocationNormalized } from "vue-router";

import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";
import { cycleMessages } from "~/messages/cycles";
import { intakeMessages } from "~/messages/intake";
import { moduleMessages } from "~/messages/modules";
import { projectMessages } from "~/messages/projects";
import { workItemMessages } from "~/messages/workItems";

/**
 * Finds the project at the address for every page in the directory [identifier], which receives it as the
 * property `project`, beside `workspace`. The address can hold the ID of the project instead of its identifier.
 * Only this way do those who reach just a folder of it find the pages with `isOpenToPart`, which then receive
 * a `PlanningProject`: the API tells these users neither the name nor the identifier. Those who may use only the
 * intake of the project find the pages with `isOpenToIntake` and nothing else. The author of a request finds
 * these at the ID, also without any permission left.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const router = useRouter();
const messages = useMessages(projectMessages);
const workItemTexts = useMessages(workItemMessages);
const cycleTexts = useMessages(cycleMessages);
const moduleTexts = useMessages(moduleMessages);
const automationTexts = useMessages(automationMessages);
const intakeTexts = useMessages(intakeMessages);
const { project: found, isUnavailable, failure, reload } = useProjectAddress(props.workspace.id);
useProjectAccess(found, isUnavailable, reload);
/** The project for somebody who finds more of it than its intake. */
const project = computed(() => (found.value?.isLimited ? undefined : found.value));

const { tree, isLoading: isTreeLoading } = useWorkspaceTree();
const { nameEntry } = useTreeNames();
/** The project whose ID is in the address, as the tree knows it. */
const projectById = computed(() => {
  if (!isUnavailable.value && !found.value?.isLimited) return undefined;
  const id = found.value?.id ?? String(route.params.identifier).toLowerCase();
  return tree.value?.projects.find((entry) => entry.id === id);
});
const { project: intakeProject, isLoading: isIntakeLoading } = useIntakeProject(
  props.workspace.id,
  () => {
    const isServed = isUnavailable.value && route.meta.isOpenToIntake;
    return isServed ? String(route.params.identifier) : undefined;
  },
);
const partOfProject = computed<PlanningProject | undefined>(() => {
  if (found.value?.isLimited && route.meta.isOpenToIntake) return found.value;
  if (isUnavailable.value && intakeProject.value) return intakeProject.value;
  const { value: entry } = projectById;
  if (!entry?.isPathOnly || !route.meta.isOpenToPart) return undefined;
  return { id: entry.id, permissions: [] };
});
/** Only the tree tells whether the address holds an ID, and only the API whether its intake is open. */
const isDeciding = computed(() => (!tree.value && isTreeLoading.value) || isIntakeLoading.value);

/** Nothing at the address is for this user, as far as anybody can tell. */
const isNothingFound = computed(() => {
  const isClosed = isUnavailable.value || Boolean(found.value?.isLimited);
  return isClosed && !partOfProject.value && !isDeciding.value;
});

useHead({
  title: () => (isNothingFound.value ? messages.value.unavailable.title : undefined),
});

/** The pages of the project. `isOffered` only keeps the navigation short: each page explains itself. */
const screens = computed(() => {
  if (!project.value) return [];
  const { permissions, features } = project.value;
  const path = toProjectPath(props.workspace.slug, project.value);
  const openFeatures = listOpenFeatures(features, permissions).map(({ key }) => key);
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
      path: `${path}/intake`,
      label: intakeTexts.value.title,
      isOffered: openFeatures.includes("intake"),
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
  if (partOfProject.value) {
    const path = toProjectPath(props.workspace.slug, partOfProject.value);
    const openPages = [
      { label: cycleTexts.value.title, path: `${path}/cycles` },
      { label: moduleTexts.value.title, path: `${path}/modules` },
      { label: intakeTexts.value.title, path: `${path}/intake` },
    ].filter((page) => isWithin(page.path));
    const name = projectById.value ? [{ label: nameEntry(projectById.value) }] : [];
    return [...name, ...openPages];
  }
  const [overview, ...others] = screens.value;
  if (!project.value || !overview) return [];
  const current = others.filter(({ path }) => isWithin(path));
  const icon = findTreeIcon("project", project.value.icon);
  return [{ label: project.value.name, path: overview.path, icon }, ...current];
});

/**
 * Another cycle or module has the same page, but everything on it is another. A page with pages of its own,
 * which is the third record of the route, stays while these change.
 */
function toPageKey(projectId: string | undefined, page: RouteLocationNormalized): string {
  const { cycle, module } = page.params;
  return [projectId, page.matched[2]?.path, cycle, module].filter(Boolean).join(":");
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
  [() => found.value?.identifier, () => route.params.identifier],
  ([identifier]) => {
    if (identifier) void showCurrentAddress(identifier);
  },
  { immediate: true },
);
watch(
  projectById,
  (entry) => {
    if (entry?.identifier) void showCurrentAddress(entry.identifier);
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

  <div v-else-if="isNothingFound" class="space-y-4">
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
