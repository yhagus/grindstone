<script setup lang="ts">
import { projectMessages } from "~/messages/projects";

/** Archives, unarchives and deletes `project`, as far as the user may. Absent when they may do nothing. */
const props = defineProps<{ project: ReachedEntry }>();

const messages = useMessages(projectMessages);
const { listActions } = useTreeActions();
const titleId = useId();

const actions = computed(() =>
  listActions(props.project).filter(({ group }) => group === "lifecycle"),
);
</script>

<template>
  <section v-if="actions.length > 0" :aria-labelledby="titleId" class="max-w-xl space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.settings.lifecycle }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.settings.lifecycleDetail }}</p>
    </div>
    <div class="flex flex-wrap gap-2">
      <Button
        v-for="{ id, label, icon, run } in actions"
        :key="id"
        variant="outline"
        class="touch-target"
        aria-haspopup="dialog"
        @click="run"
      >
        <component :is="icon" aria-hidden="true" />
        {{ label }}
      </Button>
    </div>
  </section>
</template>
