<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { notificationSettingsMessages } from "~/messages/notificationSettings";

/** The choices of the user for the whole workspace, with the times of what leaves the application. */
const props = defineProps<{
  settings: NotificationSettings;
  /** Ends once `settings` has the state after the change. */
  save: (edit: AppliedEdit<WorkspaceChoices>) => Promise<void>;
}>();

const messages = useMessages(notificationSettingsMessages);
const { describeApiError } = useApiErrorMessages();
const titleId = useId();
const timingId = useId();
const quietId = useId();
const quietErrorId = `${quietId}-error`;

const edit = useRebasedEdit(() => readWorkspaceChoices(props.settings), rebaseWorkspaceChoices);
const { content, isEdited, isContested } = edit;
reportUnsavedEdits(isEdited);
const wasSaved = ref(false);

function change(changes: Partial<WorkspaceChoices>): void {
  content.value = { ...content.value, ...changes };
  wasSaved.value = false;
}

function changeQuietHours(changes: Partial<QuietHours>): void {
  change({ quietHours: { ...content.value.quietHours, ...changes } });
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  await edit.save(async (_edits, applyEdit) => {
    await props.save(applyEdit);
    await nextTick();
  });
  wasSaved.value = true;
});
const quietError = computed(() =>
  rejectedFields(error.value).some((field) => field.startsWith("quietHours"))
    ? messages.value.timing.quietInvalid
    : undefined,
);
const problem = computed(() =>
  error.value && !quietError.value ? describeApiError(error.value) : undefined,
);

function handleDiscard(): void {
  edit.discard();
  error.value = undefined;
}

const missingChannels = computed(() => {
  const { email, push } = props.settings.channels;
  const { noneOffered, noEmail, noPush } = messages.value.channels;
  if (!email && !push) return noneOffered;
  if (!email) return noEmail;
  return push ? undefined : noPush;
});
/** Without a channel that leaves the application, no message has a time to wait for. */
const hasTimes = computed(() => props.settings.channels.email || props.settings.channels.push);

const { locale } = useLocale();
const { preferences } = usePreferences();
const HOURS_PER_DAY = 24;
const hourOptions = computed(() =>
  Object.fromEntries(
    Array.from({ length: HOURS_PER_DAY }, (_, hour) => {
      const moment = new Date(Date.UTC(2000, 0, 1, hour));
      return [String(hour), formatTime(moment, locale.value, preferences.value.timeFormat, "UTC")];
    }),
  ),
);
const zones = computed(() => {
  const { zone, nextZone } = messages.value.timing;
  const current = preferences.value.timeZone || props.settings.timeZone;
  const next = preferences.value.timeZone || readDeviceTimeZone();
  const text = zone(nameTimeZone(current));
  return next === current ? text : `${text} ${nextZone(nameTimeZone(next))}`;
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-base font-semibold">{{ messages.workspace.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.workspace.detail }}</p>
    </div>
    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form class="space-y-5" novalidate @submit.prevent="submit">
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
          <NotificationChoice
            :model-value="content[event]"
            :channels="settings.channels"
            @update:model-value="change({ [event]: $event })"
          />
        </NotificationEventRow>
      </div>
      <div class="space-y-1 text-sm text-muted-foreground">
        <p v-if="hasTimes">{{ messages.channels.inboxNeeded }}</p>
        <p v-if="missingChannels">{{ missingChannels }}</p>
      </div>

      <div v-if="hasTimes" role="group" :aria-labelledby="timingId" class="space-y-4">
        <h3 :id="timingId" class="text-sm font-semibold">{{ messages.timing.title }}</h3>
        <div class="space-y-2">
          <div class="flex items-center gap-2">
            <Checkbox
              :id="quietId"
              :model-value="content.quietHours.isOn"
              :aria-describedby="`${quietId}-detail`"
              @update:model-value="changeQuietHours({ isOn: $event })"
            />
            <Label :for="quietId" class="touch-target">{{ messages.timing.quiet }}</Label>
          </div>
          <p :id="`${quietId}-detail`" class="max-w-prose text-sm text-muted-foreground">
            {{ messages.timing.quietDetail }}
          </p>
          <template v-if="content.quietHours.isOn">
            <div class="flex flex-wrap gap-4">
              <TextField
                type="time"
                :label="messages.timing.from"
                :model-value="content.quietHours.from"
                :problem-id="quietError && quietErrorId"
                @update:model-value="changeQuietHours({ from: $event })"
              />
              <TextField
                type="time"
                :label="messages.timing.until"
                :model-value="content.quietHours.until"
                :problem-id="quietError && quietErrorId"
                @update:model-value="changeQuietHours({ until: $event })"
              />
            </div>
            <p v-if="quietError" :id="quietErrorId" class="text-sm text-destructive">
              {{ quietError }}
            </p>
          </template>
        </div>
        <SelectField
          v-if="settings.channels.email"
          class="max-w-48"
          :name="messages.timing.digestHour"
          :options="hourOptions"
          :model-value="content.digestHour"
          @update:model-value="change({ digestHour: $event })"
        />
        <p class="text-sm text-muted-foreground">{{ zones }}</p>
      </div>

      <EditControls
        :texts="messages.workspace"
        :is-edited="isEdited"
        :was-saved="wasSaved"
        :is-submitting="isSubmitting"
        @discard="handleDiscard"
      />
    </form>
  </section>
</template>
