<script setup lang="ts">
import { ArrowLeftRight, BellRing, CircleUser, KeyRound, Keyboard, Settings2 } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { commandMessages } from "~/messages/commands";
import { dashboardMessages } from "~/messages/dashboards";
import { navigationMessages } from "~/messages/navigation";
import { notificationSettingsMessages } from "~/messages/notificationSettings";
import { personalTokenMessages } from "~/messages/personalTokens";
import { preferenceMessages } from "~/messages/preferences";

/** What belongs to the signed-in user in the dashboard of `identity`, and the way to their other one. */
const props = defineProps<{ identity: DashboardIdentity }>();

const ITEM_CLASS = "touch-target w-full justify-start";

const { availableIdentities } = useNuxtApp().$session;
const { isSelecting, problem, selectIdentity } = useIdentitySelection();
const profile = useLoadedProfile();
const dashboards = useMessages(dashboardMessages);
const messages = useMessages(navigationMessages);
const preferences = useMessages(preferenceMessages);
const notifications = useMessages(notificationSettingsMessages);
const tokens = useMessages(personalTokenMessages);
const commands = useMessages(commandMessages);
const openWorkspace = useOpenWorkspace();
const { showDialog, useDialogModel } = useFrameDialogs();
const isPreferencesOpen = useDialogModel("preferences");

const contentId = useId();
const menu = useTemplateRef("menu");
const toggle = useTemplateRef("toggle");
const { isExpanded, close, handleEscape, handleFocusOut } = useDropdown(menu, toggle);

const otherIdentity = computed(() =>
  availableIdentities.value.find((identity) => identity !== props.identity),
);

watch(problem, (reason) => {
  if (reason) close();
});
</script>

<template>
  <div ref="menu" class="relative" @keydown.esc="handleEscape" @focusout="handleFocusOut">
    <button
      ref="toggle"
      type="button"
      :aria-expanded="isExpanded"
      :aria-controls="contentId"
      :class="buttonVariants({ variant: 'ghost', size: 'icon', class: 'touch-target' })"
      @click="isExpanded = !isExpanded"
    >
      <span
        v-if="profile?.name"
        aria-hidden="true"
        class="grid size-7 place-items-center rounded-full bg-foreground text-xs font-semibold text-background"
        >{{
          profile.name
            .trim()
            .split(/\s+/u)
            .slice(0, 2)
            .map((part) => part[0])
            .join("")
            .toUpperCase()
        }}</span><CircleUser v-else aria-hidden="true" />
      <span class="sr-only">{{ messages.account }}</span>
      <span class="sr-only">{{ profile?.name }}</span>
    </button>

    <div
      :id="contentId"
      class="menu-surface absolute right-0 z-10 mt-2 w-64 space-y-1 rounded-2xl bg-popover p-2 text-popover-foreground shadow-menu"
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
      <!-- They belong to a workspace, unlike the preferences. -->
      <NuxtLink
        v-if="openWorkspace"
        :to="`/${openWorkspace.slug}/notification-settings`"
        :class="buttonVariants({ variant: 'ghost', class: ITEM_CLASS })"
        @click="close"
      >
        <BellRing aria-hidden="true" />
        {{ notifications.title }}
      </NuxtLink>
      <NuxtLink
        v-if="openWorkspace"
        :to="`/${openWorkspace.slug}/personal-tokens`"
        :class="buttonVariants({ variant: 'ghost', class: ITEM_CLASS })"
        @click="close"
      >
        <KeyRound aria-hidden="true" />
        {{ tokens.title }}
      </NuxtLink>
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
