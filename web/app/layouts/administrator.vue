<script setup lang="ts">
import { dashboardMessages } from "~/messages/dashboards";

const messages = useMessages(dashboardMessages);
</script>

<template>
  <PageFrame :home-path="HOME_PATHS.administrator" :dashboard-name="messages.administrator.name">
    <slot />
  </PageFrame>
</template>
