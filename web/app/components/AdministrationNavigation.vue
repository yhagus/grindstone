<script setup lang="ts">
import { Menu } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { dashboardMessages } from "~/messages/dashboards";

/** The pages of administration: a column on a wide screen, behind a button on a narrow one. */
const { locale } = useLocale();
const messages = useMessages(dashboardMessages);
const route = useRoute();

const isOpen = ref(false);
const listId = useId();
const toggle = useTemplateRef("toggle");

const sections = computed(() =>
  ADMINISTRATION_SECTIONS.filter(({ pages }) => pages.length > 0).map(({ title, pages }) => ({
    title: title?.[locale.value],
    pages: pages.map(({ path, label }) => ({ path, label: label[locale.value] })),
  })),
);

/** The list may hold the focus while it disappears, so the button takes it. */
function close(): void {
  if (!isOpen.value) return;
  isOpen.value = false;
  toggle.value?.focus();
}

watch(() => route.path, close);
</script>

<template>
  <nav
    :aria-label="messages.administration"
    class="px-5 pt-4 text-sm sm:px-8 lg:w-56 lg:shrink-0 lg:pt-20 lg:pr-0"
    @keydown.esc="close"
  >
    <button
      ref="toggle"
      type="button"
      :aria-expanded="isOpen"
      :aria-controls="listId"
      :class="buttonVariants({ variant: 'outline', class: 'w-full justify-start lg:hidden' })"
      @click="isOpen = !isOpen"
    >
      <Menu aria-hidden="true" />
      {{ messages.menu }}
    </button>

    <div :id="listId" class="space-y-5 pt-4 lg:block lg:pt-0" :class="{ hidden: !isOpen }">
      <div v-for="{ title, pages } in sections" :key="pages[0]?.path" class="space-y-1">
        <p v-if="title" class="px-3 text-xs font-medium text-muted-foreground">{{ title }}</p>
        <ul :aria-label="title" class="space-y-1">
          <li v-for="{ path, label } in pages" :key="path">
            <NuxtLink
              :to="path"
              class="block rounded-md px-3 py-2 font-medium hover:bg-accent aria-[current=page]:bg-accent aria-[current=page]:text-accent-foreground"
            >
              {{ label }}
            </NuxtLink>
          </li>
        </ul>
      </div>
    </div>
  </nav>
</template>
