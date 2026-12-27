<script setup lang="ts">
/** Buttons for what the user can do with an entry of the tree. Absent when that is nothing. */
const props = defineProps<{ entry: TreeEntry }>();

const { listActions } = useTreeActions();
const actions = computed(() => listActions(props.entry));
</script>

<template>
  <div v-if="actions.length > 0" class="flex flex-wrap gap-2">
    <Button
      v-for="{ id, label, icon, run } in actions"
      :key="id"
      variant="outline"
      size="sm"
      class="touch-target"
      aria-haspopup="dialog"
      @click="run"
    >
      <component :is="icon" aria-hidden="true" />
      {{ label }}
    </Button>
  </div>
</template>
