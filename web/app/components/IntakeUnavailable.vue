<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { intakeMessages } from "~/messages/intake";

/** Stands in the place of a form or request that the user does not find, or may not use as they want to. */
defineProps<{ title: string; detail: string; intakePath: string }>();

const messages = useMessages(intakeMessages);
</script>

<template>
  <div class="space-y-4">
    <h1 class="text-3xl font-semibold tracking-tight">{{ title }}</h1>
    <p class="max-w-3xl text-muted-foreground">{{ detail }}</p>
    <NuxtLink :to="intakePath" :class="buttonVariants({ class: 'touch-target' })">
      {{ messages.back }}
    </NuxtLink>
  </div>
</template>
