<script setup lang="ts">
import { navigationMessages } from "~/messages/navigation";

/** What `<CreateMenu>` offers, for the drawer: the top bar of a narrow screen has no room for it. */
const props = defineProps<{ identity: DashboardIdentity }>();

const messages = useMessages(navigationMessages);
/** The user goes on in a dialog, which the drawer would cover. */
const emit = defineEmits<{ leave: [] }>();
const { creations } = useNavigation(props.identity);
const { canCreate } = useWorkItemCreation();
const { canCreatePage } = usePageCreation();
const titleId = useId();
</script>

<template>
  <div v-if="creations.length > 0 || canCreate || canCreatePage" class="mb-4 space-y-1 text-sm">
    <p :id="titleId" class="px-2 py-1 text-xs font-medium text-muted-foreground">
      {{ messages.create }}
    </p>
    <CreateWorkItemButton v-if="canCreate" @open="emit('leave')" />
    <CreatePageButton v-if="canCreatePage" @open="emit('leave')" />
    <NavigationLinks v-if="creations.length > 0" :aria-labelledby="titleId" :links="creations" />
  </div>
</template>
