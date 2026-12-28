<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { inboxMessages } from "~/messages/inbox";
import { notificationSettingsMessages } from "~/messages/notificationSettings";

/** How the user hears of events in the workspace. */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(notificationSettingsMessages);
const inbox = useMessages(inboxMessages);
const common = useMessages(commonMessages);
const route = useRoute();
useHead({ title: () => messages.value.title });
announceBreadcrumbs(() => [
  { label: inbox.value.title, path: `/${props.workspace.slug}/inbox` },
  { label: messages.value.title, path: route.path },
]);
const hasUnsavedEdits = collectUnsavedEdits();

const { settings, failure, reload, saveWorkspace, saveProject, removeProject } =
  useNotificationSettings(props.workspace.id);
useReadOnReturn(reload);
</script>

<template>
  <div class="max-w-4xl space-y-8">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">{{ messages.title }}</h1>
      <p class="mt-1 text-sm text-muted-foreground">{{ messages.detail(workspace.name) }}</p>
    </div>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!settings" role="status" class="text-sm text-muted-foreground">
      {{ messages.loading }}
    </p>
    <template v-else>
      <NotificationWorkspaceForm :settings="settings" :save="saveWorkspace" />
      <BrowserPush
        v-if="settings.channels.pushPublicKey"
        :public-key="settings.channels.pushPublicKey"
        :has-events="carriesPush(settings)"
      />
      <NotificationProjects :settings="settings" :save="saveProject" :remove="removeProject" />
    </template>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
