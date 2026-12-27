<script setup lang="ts">
import { ArrowLeftRight, CircleUser, Keyboard, Settings2 } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { commandMessages } from "~/messages/commands";
import { dashboardMessages } from "~/messages/dashboards";
import { navigationMessages } from "~/messages/navigation";
import { preferenceMessages } from "~/messages/preferences";

/** What belongs to the signed-in user in the dashboard of `identity`, and the way to their other one. */
const props = defineProps<{ identity: DashboardIdentity }>();
/** Why the other dashboard did not open. `undefined` once the user tries again. */
const emit = defineEmits<{ problem: [problem: string | undefined] }>();

const ITEM_CLASS = "touch-target w-full justify-start";

const { availableIdentities } = useNuxtApp().$session;
const { isSelecting, problem, selectIdentity } = useIdentitySelection();
const profile = useLoadedProfile();
const dashboards = useMessages(dashboardMessages);
const messages = useMessages(navigationMessages);
const preferences = useMessages(preferenceMessages);
const commands = useMessages(commandMessages);
const { showDialog, useDialogModel } = useFrameDialogs();
const isPreferencesOpen = useDialogModel("preferences");

const contentId = useId();
const menu = useTemplateRef("menu");
const toggle = useTemplateRef("toggle");
const { isExpanded, close, handleFocusOut } = useDropdown(menu, toggle);

const otherIdentity = computed(() =>
  availableIdentities.value.find((identity) => identity !== props.identity),
);

watch(problem, (reason) => {
  emit("problem", reason);
  if (reason) close();
});
</script>

<template>
  <div ref="menu" class="relative" @keydown.esc="close" @focusout="handleFocusOut">
    <button
      ref="toggle"
      type="button"
      :aria-expanded="isExpanded"
      :aria-controls="contentId"
      :class="buttonVariants({ variant: 'ghost', size: 'sm', class: 'touch-target' })"
      @click="isExpanded = !isExpanded"
    >
      <CircleUser aria-hidden="true" />
      <span class="sr-only">{{ messages.account }}</span>
      <span class="max-w-40 truncate max-md:sr-only">{{ profile?.name }}</span>
    </button>

    <div
      :id="contentId"
      class="absolute right-0 z-10 mt-2 w-64 space-y-1 rounded-md border bg-popover p-2 text-popover-foreground shadow-md"
      :class="{ hidden: !isExpanded }"
    >
      <p class="px-3 py-1.5 text-sm font-medium wrap-anywhere">{{ profile?.name }}</p>
      <LanguageSwitcher class="px-3 py-1 md:hidden" />
      <Button
        v-if="otherIdentity"
        variant="ghost"
        :class="ITEM_CLASS"
        class="aria-disabled:opacity-50"
        :aria-disabled="isSelecting"
        @click="selectIdentity(otherIdentity)"
      >
        <ArrowLeftRight aria-hidden="true" />
        {{ dashboards[otherIdentity].switchTo }}
      </Button>
      <PreferencesDialog v-model:open="isPreferencesOpen">
        <Button variant="ghost" :class="ITEM_CLASS">
          <Settings2 aria-hidden="true" />
          {{ preferences.title }}
        </Button>
      </PreferencesDialog>
      <Button
        variant="ghost"
        :class="ITEM_CLASS"
        aria-haspopup="dialog"
        @click="showDialog('shortcuts')"
      >
        <Keyboard aria-hidden="true" />
        {{ commands.shortcuts.title }}
      </Button>
      <SignOutButton variant="ghost" :class="ITEM_CLASS" />
    </div>
  </div>
</template>
