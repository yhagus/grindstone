<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/**
 * Finds the schedule at the address for the pages in the directory [schedule]. Each receives it as the
 * property `schedule`, beside `workspace` and `tree`, with `show` to show what a change left and `reload`.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
}>();

const messages = useMessages(recurringWorkItemMessages);
const { schedule, isUnavailable, failure, reload, show } = useRecurringWorkItem(
  props.workspace.id,
  String(useRoute().params.schedule),
);
useReadOnReturn(reload);
useHead({
  title: () => (isUnavailable.value ? messages.value.page.unavailable.title : schedule.value?.name),
});
</script>

<template>
  <NuxtPage
    v-if="schedule"
    :workspace="workspace"
    :tree="tree"
    :schedule="schedule"
    :show="show"
    :reload="reload"
    :page-key="({ name }) => String(name)"
  />
  <div v-else-if="isUnavailable" class="space-y-4">
    <h1 class="text-3xl font-semibold tracking-tight">{{ messages.page.unavailable.title }}</h1>
    <p class="text-lg text-muted-foreground">{{ messages.page.unavailable.detail }}</p>
    <NuxtLink
      :to="toRecurringWorkItemsPath(workspace.slug)"
      :class="buttonVariants({ size: 'lg', class: 'mt-2 touch-target' })"
    >
      {{ messages.page.unavailable.back }}
    </NuxtLink>
  </div>
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-muted-foreground">{{ messages.page.loading }}</p>
</template>
