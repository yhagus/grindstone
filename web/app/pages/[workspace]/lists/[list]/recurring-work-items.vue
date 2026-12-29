<script setup lang="ts">
import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(recurringWorkItemMessages);
const titleId = useId();
</script>

<template>
  <div>
    <TreeNodePage
      v-slot="{ tree, node }"
      kind="list"
      :node-id="String(route.params.list)"
      :workspace-slug="workspace.slug"
      :subpage="{ label: messages.title, path: '/recurring-work-items' }"
    >
      <ListNavigation :workspace-slug="workspace.slug" :list-id="node.id" />
      <section :aria-labelledby="titleId" class="space-y-4">
        <div class="space-y-1">
          <h2 :id="titleId" class="text-xl font-semibold">{{ messages.title }}</h2>
          <p class="text-sm text-muted-foreground">{{ messages.listDetail }}</p>
        </div>
        <RecurringWorkItemList
          v-if="node.permissions.includes(MANAGE_RECURRING_WORK_ITEMS)"
          :key="node.id"
          :workspace="workspace"
          :tree="tree"
          :list-id="node.id"
        />
        <p v-else>{{ messages.notPermitted }}</p>
      </section>
    </TreeNodePage>
  </div>
</template>
