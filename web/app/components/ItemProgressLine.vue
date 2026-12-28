<script setup lang="ts">
import { itemProgressMessages } from "~/messages/itemProgress";

/** How far the work of one entry of a list is: a bar, and what its colors stand for in words. */
defineProps<{ progress: ItemProgress }>();

const messages = useMessages(itemProgressMessages);
</script>

<template>
  <p v-if="progress.total === 0" class="text-muted-foreground">{{ messages.empty }}</p>
  <div v-else class="space-y-2">
    <p class="flex flex-wrap gap-x-4 gap-y-1 text-muted-foreground">
      <span class="flex items-center gap-1">
        <component
          :is="EFFECT_ICONS.completed"
          aria-hidden="true"
          class="size-4 shrink-0 text-success"
        />
        {{ messages.completedOf(progress.completed, countWantedItems(progress)) }}
      </span>
      <span v-if="progress.inProgress > 0" class="flex items-center gap-1">
        <component
          :is="EFFECT_ICONS.in_progress"
          aria-hidden="true"
          class="size-4 shrink-0 text-theme-text"
        />
        {{ messages.inProgress(progress.inProgress) }}
      </span>
    </p>
    <ItemProgressBar :progress="progress" />
  </div>
</template>
