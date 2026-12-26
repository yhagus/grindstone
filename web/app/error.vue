<script setup lang="ts">
import type { NuxtError } from "#app";
import { commonMessages } from "~/messages/common";

const props = defineProps<{ error: NuxtError }>();

const NOT_FOUND = 404;

const messages = useMessages(commonMessages);
const message = computed(() =>
  props.error.status === NOT_FOUND ? messages.value.pageNotFound : messages.value.pageFailed,
);

useHead({ title: () => message.value.title });

function handleReturnToStart(): void {
  void clearError({ redirect: "/" });
}
</script>

<template>
  <NuxtLayout>
    <div class="space-y-4">
      <h1 class="text-3xl font-semibold tracking-tight">{{ message.title }}</h1>
      <p class="text-lg text-muted-foreground">{{ message.detail }}</p>
      <Button size="lg" class="mt-2" @click="handleReturnToStart">{{ messages.goToStart }}</Button>
    </div>
  </NuxtLayout>
</template>
