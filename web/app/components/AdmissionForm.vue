<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { authenticationMessages } from "~/messages/authentication";

type AdmissionSettings = components["schemas"]["v1AdmissionSettings"];

/** Changes the admission policy. `settings` is what the form starts with. */
const props = defineProps<{ settings: AdmissionSettings }>();

const MODES: AdmissionSettings["registrationMode"][] = [
  "invitation_only",
  "open",
  "approved_domains",
];

const { $api } = useNuxtApp();
const messages = useMessages(authenticationMessages);
const { describeApiError } = useApiErrorMessages();
const id = useId();

const registrationMode = ref(props.settings.registrationMode);
const domainLines = ref(props.settings.approvedDomains.join("\n"));
const localSignInEnabled = ref(props.settings.localSignInEnabled);
const isSaved = ref(false);

/** What the last answer is about. The fields may have changed since. */
const submitted = shallowRef(props.settings);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  isSaved.value = false;
  submitted.value = {
    registrationMode: registrationMode.value,
    approvedDomains: parseDomains(domainLines.value),
    localSignInEnabled: localSignInEnabled.value,
  };
  await unwrap($api.PUT("/api/v1/settings/admission", { body: submitted.value }));
  isSaved.value = true;
});

const modeError = computed(() =>
  isRefusal(error.value, "REGISTRATION_MODE_UNAVAILABLE")
    ? messages.value.registration.modes[submitted.value.registrationMode].unavailable
    : undefined,
);
const domainsError = computed(() => {
  if (!rejectedFields(error.value).includes("approvedDomains")) return undefined;
  const { missing, invalid } = messages.value.domains;
  return submitted.value.approvedDomains.length === 0 ? missing : invalid;
});
const signInError = computed(() =>
  isRefusal(error.value, "SIGN_IN_PROVIDER_REQUIRED")
    ? messages.value.signIn.providerRequired
    : undefined,
);
const problem = computed(() => {
  const hasFieldError = modeError.value || domainsError.value || signInError.value;
  return error.value && !hasFieldError ? describeApiError(error.value) : undefined;
});

function parseDomains(lines: string): string[] {
  return lines
    .split(/[\n,]/)
    .map((domain) => domain.trim())
    .filter((domain) => domain !== "");
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-8" novalidate @input="isSaved = false" @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <!-- It can take the focus, because it is the group that the API refuses and not one option. -->
    <fieldset
      role="radiogroup"
      tabindex="-1"
      class="space-y-4 outline-none"
      :aria-invalid="Boolean(modeError)"
      :aria-describedby="modeError ? `${id}-mode-error` : undefined"
    >
      <legend class="text-xl font-semibold">{{ messages.registration.title }}</legend>
      <div v-for="mode in MODES" :key="mode" class="flex items-start gap-3">
        <input
          :id="`${id}-${mode}`"
          v-model="registrationMode"
          type="radio"
          name="registration-mode"
          :value="mode"
          :aria-describedby="`${id}-${mode}-detail`"
          class="mt-0.5 size-4 shrink-0 accent-primary"
        />
        <div class="space-y-1">
          <Label :for="`${id}-${mode}`">{{ messages.registration.modes[mode].name }}</Label>
          <p :id="`${id}-${mode}-detail`" class="text-sm text-muted-foreground">
            {{ messages.registration.modes[mode].detail }}
          </p>
        </div>
      </div>
      <p v-if="modeError" :id="`${id}-mode-error`" class="text-sm text-destructive">
        {{ modeError }}
      </p>
    </fieldset>

    <div class="space-y-2">
      <Label :for="`${id}-domains`">{{ messages.domains.label }}</Label>
      <Textarea
        :id="`${id}-domains`"
        v-model="domainLines"
        name="approved-domains"
        autocapitalize="none"
        spellcheck="false"
        :aria-invalid="Boolean(domainsError)"
        :aria-describedby="`${id}-domains-description`"
      />
      <p
        :id="`${id}-domains-description`"
        class="text-sm"
        :class="domainsError ? 'text-destructive' : 'text-muted-foreground'"
      >
        {{ domainsError ?? messages.domains.hint }}
      </p>
    </div>

    <fieldset>
      <legend class="mb-4 text-xl font-semibold">{{ messages.signIn.title }}</legend>
      <div class="flex items-start gap-3">
        <input
          :id="`${id}-local`"
          v-model="localSignInEnabled"
          type="checkbox"
          name="local-sign-in"
          :aria-invalid="Boolean(signInError)"
          :aria-describedby="`${id}-local-description`"
          class="mt-0.5 size-4 shrink-0 accent-primary"
        />
        <div class="space-y-1">
          <Label :for="`${id}-local`">{{ messages.signIn.local }}</Label>
          <p
            :id="`${id}-local-description`"
            class="text-sm"
            :class="signInError ? 'text-destructive' : 'text-muted-foreground'"
          >
            {{ signInError ?? messages.signIn.hint }}
          </p>
        </div>
      </div>
    </fieldset>

    <div class="flex flex-wrap items-center gap-4">
      <Button type="submit" class="aria-disabled:opacity-50" :aria-disabled="isSubmitting">
        {{ isSubmitting ? messages.saving : messages.save }}
      </Button>
      <p v-if="isSaved" role="status" class="text-sm text-success">{{ messages.saved }}</p>
    </div>
  </form>
</template>
