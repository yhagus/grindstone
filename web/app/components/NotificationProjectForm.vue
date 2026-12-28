<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { notificationSettingsMessages } from "~/messages/notificationSettings";

/** The choices of the user for one project. A group of events without one follows the whole workspace. */
const props = defineProps<{
  name: string;
  /** The stored choices, or none for a project that was just added. */
  events: readonly EventDelivery[];
  settings: NotificationSettings;
  /** Ends once `events` has the state after the change. */
  save: (edits: Partial<ProjectDeliveries>) => Promise<void>;
  remove: () => Promise<void>;
}>();

const messages = useMessages(notificationSettingsMessages);
const { describeApiError } = useApiErrorMessages();
const titleId = useId();

const edit = useRebasedEdit(() => readProjectDeliveries(props.events));
const { content, isEdited, isContested } = edit;
reportUnsavedEdits(isEdited);
const wasSaved = ref(false);

const inherited = computed(() => readDeliveries(props.settings.events));

function change(event: NotificationEventGroup, delivery: Delivery | null): void {
  content.value = { ...content.value, [event]: delivery };
  wasSaved.value = false;
}

function toggleOwn(event: NotificationEventGroup): void {
  // A choice of its own starts from what counted until then.
  change(event, content.value[event] ? null : inherited.value[event]);
}

/** Says how the user hears of an event, over the channels that the installation offers. */
function describeDelivery({ inbox, email, push }: Delivery): string {
  const { channels } = props.settings;
  const texts = messages.value.channels;
  if (!inbox) return texts.muted;
  const parts = [texts.inbox];
  if (channels.push && push === "immediate") parts.push(texts.pushImmediate);
  if (channels.email && email === "immediate") parts.push(texts.emailImmediate);
  if (channels.email && email === "daily") parts.push(texts.emailDaily);
  return parts.join(", ");
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  await edit.save(async (edits) => {
    await props.save(edits);
    await nextTick();
  });
  wasSaved.value = true;
});
const problem = computed(() => (error.value ? describeApiError(error.value) : undefined));

function handleDiscard(): void {
  edit.discard();
  error.value = undefined;
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4 rounded-xl border p-4">
    <div class="flex flex-wrap items-start justify-between gap-2">
      <h3 :id="titleId" class="min-w-0 text-sm font-semibold wrap-anywhere">{{ name }}</h3>
      <RowAction :label="messages.projects.remove" :subject="name" :run="remove" />
    </div>
    <form class="space-y-4" novalidate @submit.prevent="submit">
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
      <Alert v-if="isContested" variant="warning">
        <CircleAlert aria-hidden="true" />
        <AlertDescription class="text-foreground">{{ messages.changedMeanwhile }}</AlertDescription>
      </Alert>
      <div class="border-t">
        <NotificationEventRow v-for="event in NOTIFICATION_EVENTS" :key="event" :event="event">
          <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 text-sm">
            <div v-if="content[event]" class="space-y-2">
              <p class="text-xs font-medium text-theme-text">{{ messages.projects.own }}</p>
              <NotificationChoice
                :model-value="content[event]"
                :channels="settings.channels"
                @update:model-value="change(event, $event)"
              />
            </div>
            <p v-else class="text-muted-foreground">
              {{ messages.projects.inherited(describeDelivery(inherited[event])) }}
            </p>
            <!-- One button for both, so that it keeps the focus. -->
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="touch-target"
              @click="toggleOwn(event)"
            >
              {{ content[event] ? messages.projects.inherit : messages.projects.change }}
            </Button>
          </div>
        </NotificationEventRow>
      </div>
      <EditControls
        is-secondary
        :texts="messages.projects"
        :is-edited="isEdited"
        :was-saved="wasSaved"
        :is-submitting="isSubmitting"
        @discard="handleDiscard"
      />
    </form>
  </section>
</template>
