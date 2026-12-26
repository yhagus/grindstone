<script setup lang="ts">
import { dashboardMessages } from "~/messages/dashboards";

const messages = useMessages(dashboardMessages);
</script>

<template>
  <PageFrame :home-path="HOME_PATHS.staff" :dashboard-name="messages.staff.name">
    <slot />
  </PageFrame>
</template>
