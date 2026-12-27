<script setup lang="ts">
import { commonMessages } from "~/messages/common";

/** Leads keyboard users past the header to the element `#main-content`. Put it first on the page. */
const messages = useMessages(commonMessages);
</script>

<template>
  <a
    href="#main-content"
    class="sr-only rounded-md bg-primary text-sm font-medium text-primary-foreground focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:z-30 focus:px-4 focus:py-2"
  >
    {{ messages.skipToContent }}
  </a>
</template>
