<script setup lang="ts">
import { navigationMessages } from "~/messages/navigation";

/** What `<CreateMenu>` offers, for the drawer: the top bar of a narrow screen has no room for it. */
const props = defineProps<{ identity: DashboardIdentity }>();

const messages = useMessages(navigationMessages);
const { creations } = useNavigation(props.identity);
const titleId = useId();
</script>

<template>
  <div v-if="creations.length > 0" class="mb-4 space-y-1 text-sm">
    <p :id="titleId" class="px-2 py-1 text-xs font-medium text-muted-foreground">
      {{ messages.create }}
    </p>
    <NavigationLinks :aria-labelledby="titleId" :links="creations" />
  </div>
</template>
