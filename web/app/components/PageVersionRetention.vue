<script setup lang="ts">
import type { components } from "~/generated/api";
import { pageVersionMessages } from "~/messages/pageVersions";

/**
 * Says how long the workspace keeps page versions without a name. Those with `workspace.update` in all of it
 * change that.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(pageVersionMessages);
const titleId = useId();
const { can } = useWorkspacePermissions(() => props.workspace);
const { settings, failure, reload, changeRetention } = usePageVersionSettings(props.workspace.id);
useReadOnReturn(reload);
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-xl space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.retention.title }}</h2>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!settings" role="status" class="text-muted-foreground">
      {{ messages.retention.loading }}
    </p>
    <template v-else>
      <p class="text-sm">{{ messages.retention.current(settings.retentionDays) }}</p>
      <RetentionForm
        v-if="can('workspace.update')"
        :retention-days="settings.retentionDays"
        :texts="messages.retention"
        :save="changeRetention"
      />
      <p v-else class="text-sm text-muted-foreground">{{ messages.retention.notPermitted }}</p>
    </template>
  </section>
</template>
