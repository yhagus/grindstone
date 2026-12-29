<script setup lang="ts">
import { TriangleAlert } from "@lucide/vue";

import { pageTextMessages } from "~/messages/pageText";

/** Stands in the place of a text with something that only a later version of the application knows. */
const messages = useMessages(pageTextMessages);

function reloadApplication(): void {
  window.location.reload();
}
</script>

<template>
  <Alert variant="warning">
    <TriangleAlert aria-hidden="true" />
    <AlertTitle>{{ messages.outdated.title }}</AlertTitle>
    <AlertDescription>
      <p>{{ messages.outdated.detail }}</p>
      <Button variant="outline" class="mt-2 touch-target" @click="reloadApplication">
        {{ messages.outdated.reload }}
      </Button>
    </AlertDescription>
  </Alert>
</template>
