<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { customFieldMessages } from "~/messages/customFields";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(customFieldMessages);
const common = useMessages(commonMessages);
const listTitleId = useId();
const createTitleId = useId();
useHead({ title: () => messages.value.title });
const hasUnsavedEdits = collectUnsavedEdits();

const {
  can,
  isLoaded: arePermissionsLoaded,
  failure: permissionsFailure,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const catalog = useCustomFields(props.workspace.id);
const { entries: fields, failure: fieldsFailure, reload: reloadFields } = catalog;
const failure = computed(() => fieldsFailure.value ?? permissionsFailure.value);
const canManage = computed(() => can("field.manage"));

onScopeDispose(onTabReturn(() => void reloadFields()));

async function retry(): Promise<void> {
  await Promise.all([reloadFields(), reloadPermissions()]);
}

function explainRefusal(error: unknown): string | undefined {
  const { inUse, rejected } = messages.value.edit;
  if (isRefusal(error, "CUSTOM_FIELD_IN_USE")) return inUse;
  // The form says beside each field what is wrong.
  const isExplained =
    isRefusal(error, "CUSTOM_FIELD_KEY_TAKEN") || isRefusal(error, "VALIDATION_FAILED");
  return isExplained ? rejected : undefined;
}
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-4">
      <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
      <WorkspaceAccessNotice :workspace="workspace" />
    </div>

    <LoadFailure v-if="failure" :error="failure" @retry="retry" />
    <p v-else-if="!fields || !arePermissionsLoaded" role="status" class="text-muted-foreground">
      {{ messages.loading }}
    </p>
    <template v-else>
      <section :aria-labelledby="listTitleId" class="max-w-3xl space-y-4">
        <h2 :id="listTitleId" class="text-xl font-semibold">{{ messages.list.title }}</h2>
        <CatalogList
          v-if="canManage"
          :catalog="catalog"
          :texts="messages"
          :explain="explainRefusal"
        >
          <template #label="{ entry }"><CustomFieldLabel :field="entry" /></template>
          <template #fields="{ content, errors, refusal, stored, change }">
            <CustomFieldFields
              is-existing
              :content="content"
              :errors="errors"
              :refusal="refusal"
              :stored="stored"
              @change="change"
            />
          </template>
        </CatalogList>
        <template v-else>
          <p class="text-sm text-muted-foreground">{{ messages.list.readOnly }}</p>
          <ul v-if="fields.length > 0" class="divide-y border-y">
            <li v-for="field in fields" :key="field.id" class="py-3">
              <CustomFieldLabel :field="field" />
            </li>
          </ul>
          <p v-else class="text-muted-foreground">{{ messages.list.empty }}</p>
        </template>
      </section>
      <section v-if="canManage" :aria-labelledby="createTitleId" class="space-y-4">
        <div class="space-y-1">
          <h2 :id="createTitleId" class="text-xl font-semibold">{{ messages.create.title }}</h2>
          <p class="text-sm text-muted-foreground">{{ messages.create.hint }}</p>
        </div>
        <CatalogCreation :catalog="catalog" :texts="messages" :explain="explainRefusal">
          <template #fields="{ content, errors, refusal, change }">
            <CustomFieldFields
              :taken-keys="fields.map(({ key }) => key)"
              :content="content"
              :errors="errors"
              :refusal="refusal"
              @change="change"
            />
          </template>
        </CatalogCreation>
      </section>
    </template>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
