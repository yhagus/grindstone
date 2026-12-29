<script setup lang="ts">
import { pageVersionMessages } from "~/messages/pageVersions";

/** Explains why a version did not load. One that is gone needs no other attempt. */
const props = defineProps<{ error: unknown }>();
const emit = defineEmits<{ retry: [] }>();

const messages = useMessages(pageVersionMessages);
const isGone = computed(() => isUnavailableAddress(props.error));
</script>

<template>
  <div v-if="isGone" role="status" class="space-y-1">
    <p class="font-semibold">{{ messages.gone.title }}</p>
    <p class="text-sm text-muted-foreground">{{ messages.gone.detail }}</p>
  </div>
  <LoadFailure v-else :error="error" @retry="emit('retry')" />
</template>
