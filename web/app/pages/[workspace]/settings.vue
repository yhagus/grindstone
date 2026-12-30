<script setup lang="ts">
import type { components } from "~/generated/api";
import { pageTemplateMessages } from "~/messages/pageTemplates";
import { triageMessages } from "~/messages/triage";
import { workspaceMessages } from "~/messages/workspaces";

/**
 * The frame of every page in the directory settings. To add one, give it a line in `screens`, with the permission
 * that it needs in the whole workspace.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(workspaceMessages);
const templateTexts = useMessages(pageTemplateMessages);
const triageTexts = useMessages(triageMessages);
const { can, isLoaded, failure, reload } = useWorkspacePermissions(() => props.workspace);

interface SettingsScreen {
  /** What follows the address of the workspace. */
  place: string;
  label: string;
  permission: WorkspacePermission;
}

const everyScreen = computed<SettingsScreen[]>(() => [
  { place: "settings", label: messages.value.settings.general, permission: "workspace.update" },
  {
    place: "settings/page-templates",
    label: templateTexts.value.title,
    permission: "workspace.update",
  },
  {
    place: "settings/triage-statuses",
    label: triageTexts.value.settings.title,
    permission: "intake.manage",
  },
]);
const screens = computed(() =>
  everyScreen.value
    .filter(({ permission }) => can(permission))
    .map((screen) => ({ ...screen, path: `/${props.workspace.slug}/${screen.place}` })),
);
/** The open page. A change of the address of the workspace does not make it another one. */
const openPlace = computed(() => route.path.split("/").filter(Boolean).slice(1).join("/"));
const openScreen = computed(() => screens.value.find(({ place }) => place === openPlace.value));

/** The settings open at the first page that the user can use, which is not the general one for everybody. */
watch(
  [isLoaded, screens],
  ([isKnown, [first]]) => {
    if (isKnown && first && openPlace.value === "settings" && !openScreen.value) {
      void navigateTo(first.path, { replace: true });
    }
  },
  { immediate: true },
);

useHead({ title: () => messages.value.settings.title });
announceBreadcrumbs(() =>
  openScreen.value && openPlace.value !== "settings" ? [openScreen.value] : [],
);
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
    <template v-else-if="screens.length > 0">
      <SectionNavigation :label="messages.settings.navigation" :links="screens" />
      <!-- The form stays when it moves the workspace to another address. -->
      <NuxtPage v-if="openScreen" :workspace="workspace" :page-key="({ name }) => String(name)" />
      <p v-else>{{ messages.settings.notPermitted }}</p>
    </template>
    <p v-else>{{ messages.settings.notPermitted }}</p>
  </div>
</template>
