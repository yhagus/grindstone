<script setup lang="ts">
import type { components } from "~/generated/api";
import { trashMessages } from "~/messages/trash";

/** Says how long the workspace keeps what was deleted. Those with `trash.purge` in all of it change that. */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();
/** The dates of everything in the Trash follow from it. */
const emit = defineEmits<{ changed: [] }>();

const messages = useMessages(trashMessages);
const titleId = useId();
const { can } = useWorkspacePermissions(() => props.workspace);
const { data: settings, error, refresh } = useTrashSettings(props.workspace.id);
useReadOnReturn(() => refresh());

const { changeRetention } = useTrashRequests(props.workspace.id);

async function save(retentionDays: number): Promise<void> {
  settings.value = await changeRetention(retentionDays);
  emit("changed");
}
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-xl space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.retention.title }}</h2>
    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <p v-else-if="!settings" role="status" class="text-muted-foreground">
      {{ messages.retention.loading }}
    </p>
    <template v-else>
      <p class="text-sm">{{ messages.retention.current(settings.retentionDays) }}</p>
      <RetentionForm
        v-if="can('trash.purge')"
        :retention-days="settings.retentionDays"
        :texts="messages.retention"
        :save="save"
      />
      <p v-else class="text-sm text-muted-foreground">{{ messages.retention.notPermitted }}</p>
    </template>
  </section>
</template>
