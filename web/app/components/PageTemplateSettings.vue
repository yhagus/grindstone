<script setup lang="ts">
import { pageTemplateMessages } from "~/messages/pageTemplates";

/** The page templates of a project, or of the whole workspace without one, for those who manage them. */
const props = defineProps<{ workspaceId: string; projectId?: string }>();

const messages = useMessages(pageTemplateMessages);
const place = computed(() => messages.value[props.projectId ? "project" : "workspace"]);

const catalog = usePageTemplates(props.workspaceId, props.projectId);
useReadOnReturn(() => catalog.reload());

function explainRefusal(error: unknown): string | undefined {
  return rejectedFields(error).includes("pageId") ? messages.value.source.gone : undefined;
}
</script>

<template>
  <CatalogSection
    :catalog="catalog"
    :title="messages.title"
    :detail="place.detail"
    :texts="place.texts"
    can-manage
    :explain="explainRefusal"
  >
    <template #label="{ entry }">
      <span class="block font-medium wrap-anywhere">{{ entry.name }}</span>
      <span
        v-if="entry.description"
        class="block text-sm font-normal wrap-anywhere whitespace-pre-line text-muted-foreground"
      >
        {{ entry.description }}
      </span>
    </template>
    <template #fields="{ content, errors, stored, change, isExisting }">
      <div class="space-y-5">
        <CatalogFields
          :content="content"
          :texts="place.texts"
          :errors="errors"
          :stored="stored"
          @change="change"
        />
        <PageTemplateSource
          :model-value="content.pageId"
          :label="messages.source[isExisting ? 'existing' : 'new']"
          @update:model-value="change({ pageId: $event })"
        />
      </div>
    </template>
  </CatalogSection>
</template>
