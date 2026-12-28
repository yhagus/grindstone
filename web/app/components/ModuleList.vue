<script setup lang="ts">
import { moduleMessages } from "~/messages/modules";

/**
 * The active or the archived modules of a project, each with its status, its lead, its dates and how far
 * it is. Which ones stays the same as long as the list is there.
 */
const props = defineProps<{
  workspace: { id: string; slug: string };
  project: PlanningProject;
  isArchived: boolean;
  /** Whether the user reaches only a part of the project. */
  isLimited: boolean;
}>();

const messages = useMessages(moduleMessages);
const { describePeriod } = useModulePeriod();
const { modules, failure, reload } = useModules(
  props.workspace.id,
  props.project.id,
  props.isArchived,
);
onScopeDispose(onTabReturn(() => void reload()));

const emptyText = computed(() => {
  const { empty, emptyLimited } = messages.value;
  if (props.isLimited) return emptyLimited;
  return props.isArchived ? empty.archived : empty.active;
});

function describeProgress({ progress }: Module): string {
  if (progress.total === 0) return messages.value.noItems;
  return messages.value.completedOf(progress.completed, countWantedItems(progress));
}
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!modules" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
  <p v-else-if="modules.length === 0" class="text-muted-foreground">{{ emptyText }}</p>
  <ul v-else :aria-label="messages.title" class="max-w-3xl divide-y border-y text-sm">
    <li
      v-for="module in modules"
      :key="module.id"
      class="grid gap-x-8 gap-y-2 py-3 sm:grid-cols-[1fr_14rem]"
    >
      <div class="min-w-0 space-y-1">
        <div class="flex flex-wrap items-center gap-x-2">
          <NuxtLink
            :to="toModulePath(workspace.slug, project, module.id)"
            class="inline-flex touch-target min-w-0 items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
          >
            {{ module.name }}
          </NuxtLink>
          <ModuleStatusMark :status="module.status" />
        </div>
        <p class="wrap-anywhere text-muted-foreground">
          {{ describePeriod(module) }} ·
          {{ messages.ledBy(module.lead?.name ?? messages.nobody) }}
        </p>
      </div>
      <div class="space-y-2 self-center">
        <p class="text-muted-foreground">{{ describeProgress(module) }}</p>
        <ItemProgressBar :progress="module.progress" />
      </div>
    </li>
  </ul>
</template>
