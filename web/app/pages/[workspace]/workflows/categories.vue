<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { statusCategoryMessages } from "~/messages/statusCategories";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(statusCategoryMessages);
const common = useMessages(commonMessages);
const listTitleId = useId();
const createTitleId = useId();
useHead({ title: () => messages.value.title });
announceBreadcrumbs(() => [{ label: messages.value.title, path: route.path }]);
const hasUnsavedEdits = collectUnsavedEdits();

const {
  can,
  isLoaded: arePermissionsLoaded,
  failure: permissionsFailure,
  reload: reloadPermissions,
} = useWorkspacePermissions(() => props.workspace);
const catalog = useStatusCategories(props.workspace.id);
const { entries: categories, failure: categoriesFailure, reload: reloadCategories } = catalog;
const failure = computed(() => categoriesFailure.value ?? permissionsFailure.value);
const canManage = computed(() => can("workflow.manage"));

onScopeDispose(onTabReturn(() => void reloadCategories()));

async function retry(): Promise<void> {
  await Promise.all([reloadCategories(), reloadPermissions()]);
}

/** The API takes the effect as three flags, of which it accepts only one. */
function explainEffect(error: unknown): string | undefined {
  const isAmbiguous = ["isStarted", "isCompleted", "isCancelled"].some((flag) =>
    rejectedFields(error).includes(flag),
  );
  return isAmbiguous ? messages.value.fields.effectInvalid : undefined;
}
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-4">
      <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
      <WorkspaceAccessNotice :workspace="workspace" />
    </div>

    <LoadFailure v-if="failure" :error="failure" @retry="retry" />
    <p v-else-if="!categories || !arePermissionsLoaded" role="status" class="text-muted-foreground">
      {{ messages.loading }}
    </p>
    <template v-else>
      <section :aria-labelledby="listTitleId" class="space-y-4">
        <h2 :id="listTitleId" class="text-xl font-semibold">{{ messages.list.title }}</h2>
        <CatalogList v-if="canManage" :catalog="catalog" :texts="messages" :explain="explainEffect">
          <template #label="{ entry }"><StatusCategoryLabel :category="entry" /></template>
          <template #fields="{ content, errors, stored, change }">
            <StatusCategoryFields
              :content="content"
              :errors="errors"
              :stored="stored"
              @change="change"
            />
          </template>
        </CatalogList>
        <template v-else>
          <p class="text-sm text-muted-foreground">{{ messages.list.readOnly }}</p>
          <ol v-if="categories.length > 0" class="divide-y border-y">
            <li v-for="category in categories" :key="category.id" class="py-3">
              <StatusCategoryLabel :category="category" />
            </li>
          </ol>
          <p v-else class="text-muted-foreground">{{ messages.list.empty }}</p>
        </template>
      </section>
      <section v-if="canManage" :aria-labelledby="createTitleId" class="space-y-4">
        <div class="space-y-1">
          <h2 :id="createTitleId" class="text-xl font-semibold">{{ messages.create.title }}</h2>
          <p class="text-sm text-muted-foreground">{{ messages.create.hint }}</p>
        </div>
        <CatalogCreation :catalog="catalog" :texts="messages" :explain="explainEffect">
          <template #fields="{ content, errors, change }">
            <StatusCategoryFields :content="content" :errors="errors" @change="change" />
          </template>
        </CatalogCreation>
      </section>
    </template>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
