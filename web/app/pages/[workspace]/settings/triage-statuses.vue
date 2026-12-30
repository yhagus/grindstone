<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { triageMessages } from "~/messages/triage";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(triageMessages);
const common = useMessages(commonMessages);
const titleId = useId();
useHead({ title: () => messages.value.settings.title });
const hasUnsavedEdits = collectUnsavedEdits();

const catalog = useTriageStatuses(props.workspace.id);
const { entries, failure, reload } = catalog;
useReadOnReturn(reload);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-6">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.settings.title }}</h2>
      <p class="max-w-prose text-sm text-muted-foreground">{{ messages.settings.detail }}</p>
    </div>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!entries" role="status" class="text-muted-foreground">
      {{ messages.settings.texts.loading }}
    </p>
    <CatalogList v-else :catalog="catalog" :texts="messages.settings.texts">
      <template #label="{ entry }">
        <TriageStatusMark :status="entry" />
        <span class="mt-1 block text-sm font-normal text-muted-foreground">
          {{ messages.settings.meanings[entry.kind] }}
        </span>
      </template>
    </CatalogList>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </section>
</template>
