<script setup lang="ts">
import type { components } from "~/generated/api";
import { pageTemplateMessages } from "~/messages/pageTemplates";
import { workspaceMessages } from "~/messages/workspaces";

/**
 * The frame of every page in the directory settings, for those who may change the workspace. To add one, give it
 * a line in `screens`.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(workspaceMessages);
const templateTexts = useMessages(pageTemplateMessages);
const { can, isLoaded, failure, reload } = useWorkspacePermissions(() => props.workspace);

const screens = computed(() => {
  const path = `/${props.workspace.slug}/settings`;
  return [
    { path, label: messages.value.settings.general },
    { path: `${path}/page-templates`, label: templateTexts.value.title },
  ];
});

useHead({ title: () => messages.value.settings.title });
announceBreadcrumbs(() => screens.value.slice(1).filter(({ path }) => path === route.path));
</script>

<template>
  <div class="space-y-8">
    <PageHeading
      :title="messages.settings.title"
      :detail="messages.settings.purpose(workspace.name)"
    />
    <WorkspaceAccessNotice :workspace="workspace" />

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!isLoaded" role="status" class="text-muted-foreground">
      {{ messages.permissionsLoading }}
    </p>
    <template v-else-if="can('workspace.update')">
      <SectionNavigation :label="messages.settings.navigation" :links="screens" />
      <!-- The form stays when it moves the workspace to another address. -->
      <NuxtPage :workspace="workspace" :page-key="({ name }) => String(name)" />
    </template>
    <p v-else>{{ messages.settings.notPermitted }}</p>
  </div>
</template>
