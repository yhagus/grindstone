<script setup lang="ts">
import type { RouteLocationNormalized } from "vue-router";

import type { components } from "~/generated/api";
import { intakeMessages } from "~/messages/intake";

/**
 * Holds every page in the directory intake. Each receives the project, beside `workspace`, and shows what its
 * user may do there. The first page of the intake is the first one that they can use.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();
definePageMeta({ isOpenToIntake: true });

const messages = useMessages(intakeMessages);
useLiveWorkspace(props.workspace.id);
useHead({
  title: () =>
    props.project.name ? messages.value.titleOf(props.project.name) : messages.value.title,
});

const links = computed(() => {
  const path = toIntakePath(props.workspace.slug, props.project);
  const can = (permission: WorkspacePermission): boolean =>
    props.project.permissions.includes(permission);
  const { queue, start, forms } = messages.value;
  const [first, ...others] = [
    { path: `${path}/queue`, label: queue.title, isOffered: can("intake.view") },
    { path: `${path}/submit`, label: start.title, isOffered: can("intake.submit") },
    {
      path: `${path}/forms`,
      label: forms.title,
      isOffered: mayOpenIntakeForms(props.project.permissions),
    },
  ].filter(({ isOffered }) => isOffered);
  return first ? [{ ...first, path }, ...others] : [];
});

/** Another form or request has the same page, but everything on it is another. */
function toPageKey(page: RouteLocationNormalized): string {
  const { form, request } = page.params;
  return [String(page.name), form, request].filter(Boolean).join(":");
}
</script>

<template>
  <div class="space-y-6">
    <SectionNavigation :label="messages.title" :links="links" />
    <ProjectAccessNotice :workspace-id="workspace.id" :project="project" />
    <NuxtPage :workspace="workspace" :project="project" :page-key="toPageKey" />
  </div>
</template>
