<script setup lang="ts">
import { pageMessages } from "~/messages/pages";
import { pageTemplateMessages } from "~/messages/pageTemplates";

/** The page whose text a template takes over. The model is its ID, or empty for none. */
defineProps<{ label: string }>();
const pageId = defineModel<string>({ required: true });

const messages = useMessages(pageTemplateMessages);
const pageTexts = useMessages(pageMessages);
const { tree } = useWorkspaceTree();
const pages = computed(() => (tree.value ? listOpenPages(tree.value) : []));
</script>

<template>
  <div v-if="tree" class="space-y-3">
    <PagePlacePicker
      v-model="pageId"
      :tree="tree"
      :label="label"
      :places="pages"
      :texts="pageTexts.choice"
    />
    <p class="text-sm text-muted-foreground">{{ messages.source.hint }}</p>
    <Button
      v-if="pageId"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target"
      @click="pageId = ''"
    >
      {{ messages.source.clear }}
    </Button>
  </div>
</template>
