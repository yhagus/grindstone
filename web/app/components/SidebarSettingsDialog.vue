<script setup lang="ts">
import { navigationMessages } from "~/messages/navigation";

/** The arrangement of the sidebar of a workspace. Open it with `showDialog("sidebar")`. */
const props = defineProps<{ identity: DashboardIdentity }>();

const messages = useMessages(navigationMessages);
const {
  arrangeable,
  favorites,
  isHidden,
  toggleHidden,
  toggleFavorite,
  moveSection,
  moveFavorite,
} = useSidebarSections(props.identity);
const { useDialogModel, returnFocus } = useFrameDialogs();

const isOpen = useDialogModel("sidebar");
const sectionItems = computed(() =>
  arrangeable.value.map(({ id, title = "" }) => ({ id, label: title })),
);
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent @close-auto-focus="returnFocus">
      <div class="space-y-2">
        <DialogTitle>{{ messages.customize.title }}</DialogTitle>
        <DialogDescription>{{ messages.customize.detail }}</DialogDescription>
      </div>
      <UnsavedNotice is-inline />

      <ArrangeableList
        v-slot="{ item }"
        :title="messages.customize.sections"
        :items="sectionItems"
        @move="moveSection"
      >
        <Button
          variant="outline"
          size="sm"
          class="touch-target min-w-20"
          :aria-label="
            isHidden(item.id)
              ? messages.customize.showSection(item.label)
              : messages.customize.hideSection(item.label)
          "
          @click="toggleHidden(item.id)"
        >
          {{ isHidden(item.id) ? messages.customize.show : messages.customize.hide }}
        </Button>
      </ArrangeableList>

      <ArrangeableList
        v-slot="{ item }"
        :title="messages.favorites.title"
        :items="favorites"
        :empty="messages.favorites.empty"
        @move="moveFavorite"
      >
        <Button
          variant="outline"
          size="sm"
          class="touch-target min-w-20"
          :aria-label="messages.favorites.remove(item.label)"
          @click="toggleFavorite(item.id)"
        >
          {{ messages.customize.remove }}
        </Button>
      </ArrangeableList>
    </DialogContent>
  </Dialog>
</template>
