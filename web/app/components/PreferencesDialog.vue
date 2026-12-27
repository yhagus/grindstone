<script setup lang="ts">
import { Settings2 } from "@lucide/vue";

import { preferenceMessages } from "~/messages/preferences";

/**
 * The button that opens the preferences of the user, and the dialog with them. A visitor who is not
 * signed in can change only how the interface looks. The slot replaces the button, and `open` opens it
 * from elsewhere.
 */
const isOpen = defineModel<boolean>("open", { default: false });
defineSlots<{ default?(): unknown }>();

const { isSignedIn } = useNuxtApp().$session;
const { preferences, setPreferences } = usePreferences();
const messages = useMessages(preferenceMessages);
const { returnFocus } = useFrameDialogs();
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogTrigger as-child>
      <slot>
        <Button variant="outline" size="icon-sm" class="touch-target" :aria-label="messages.title">
          <Settings2 aria-hidden="true" />
        </Button>
      </slot>
    </DialogTrigger>
    <DialogContent @close-auto-focus="returnFocus">
      <div class="space-y-2">
        <DialogTitle>{{ messages.title }}</DialogTitle>
        <DialogDescription>
          {{ isSignedIn ? messages.accountDetail : messages.deviceDetail }}
        </DialogDescription>
      </div>
      <UnsavedNotice is-inline />

      <PreferenceSection :title="messages.appearance">
        <ChoiceGroup
          v-bind="messages.theme"
          :model-value="preferences.theme"
          @update:model-value="setPreferences({ theme: $event })"
        />
        <ChoiceGroup
          v-slot="{ value }"
          v-bind="messages.accent"
          :model-value="preferences.accent"
          @update:model-value="setPreferences({ accent: $event })"
        >
          <span :data-accent="value" aria-hidden="true" class="size-3 rounded-full bg-primary" />
        </ChoiceGroup>
        <ChoiceGroup
          v-bind="messages.density"
          :model-value="preferences.density"
          @update:model-value="setPreferences({ density: $event })"
        />
        <ChoiceGroup
          v-bind="messages.fontSize"
          :model-value="preferences.fontSize"
          @update:model-value="setPreferences({ fontSize: $event })"
        />
        <ChoiceGroup
          v-bind="messages.motion"
          :model-value="preferences.motion"
          @update:model-value="setPreferences({ motion: $event })"
        />
        <ChoiceGroup
          v-if="isSignedIn"
          v-bind="messages.sidebarAppearance"
          :model-value="preferences.sidebarAppearance"
          @update:model-value="setPreferences({ sidebarAppearance: $event })"
        />
      </PreferenceSection>

      <template v-if="isSignedIn">
        <PreferenceSection :title="messages.datesAndTimes">
          <TimeZoneField
            :model-value="preferences.timeZone"
            @update:model-value="setPreferences({ timeZone: $event })"
          />
          <SelectField
            v-bind="messages.dateFormat"
            :model-value="preferences.dateFormat"
            @update:model-value="setPreferences({ dateFormat: $event })"
          />
          <ChoiceGroup
            v-bind="messages.timeFormat"
            :model-value="preferences.timeFormat"
            @update:model-value="setPreferences({ timeFormat: $event })"
          />
          <ChoiceGroup
            v-bind="messages.firstWeekday"
            :model-value="preferences.firstWeekday"
            @update:model-value="setPreferences({ firstWeekday: $event })"
          />
        </PreferenceSection>

        <PreferenceSection :title="messages.keyboard">
          <ChoiceGroup
            v-bind="messages.singleKeyShortcuts"
            :model-value="preferences.singleKeyShortcuts ? 'on' : 'off'"
            @update:model-value="setPreferences({ singleKeyShortcuts: $event === 'on' })"
          />
        </PreferenceSection>
      </template>
    </DialogContent>
  </Dialog>
</template>
