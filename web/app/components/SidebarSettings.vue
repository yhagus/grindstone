<script setup lang="ts">
import { SlidersHorizontal } from "@lucide/vue";

import { navigationMessages } from "~/messages/navigation";

/** The button that opens the arrangement of the sidebar of a workspace, and the dialog with it. */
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

const hiddenCount = computed(() => arrangeable.value.filter(({ id }) => isHidden(id)).length);
const sectionItems = computed(() =>
  arrangeable.value.map(({ id, title = "" }) => ({ id, label: title })),
);
</script>

<template>
  <Dialog>
    <DialogTrigger as-child>
      <Button
        variant="ghost"
        size="sm"
        class="h-auto touch-target min-h-8 w-full justify-start px-2 py-1 text-muted-foreground has-[>svg]:px-2"
      >
        <SlidersHorizontal aria-hidden="true" />
        <span class="min-w-0 text-left whitespace-normal">
          {{ messages.customize.title }}
          <span v-if="hiddenCount > 0" class="block text-xs font-normal">
            {{ messages.customize.hiddenCount(hiddenCount) }}
          </span>
        </span>
      </Button>
    </DialogTrigger>
    <DialogContent>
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
