<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { commonMessages } from "~/messages/common";
import { dashboardMessages } from "~/messages/dashboards";

const { locale } = useLocale();
const common = useMessages(commonMessages);
const messages = useMessages(dashboardMessages);
const { describeApiError } = useApiErrorMessages();
const { data: profile, error, refresh } = useProfile();
const headingId = useId();

const details = computed(() => {
  if (!profile.value) return [];
  const { name, email, emailVerified, roles, createdAt } = profile.value;
  const text = messages.value.profile;

  return [
    { term: text.name, description: name },
    { term: text.email, description: email },
    { term: text.emailVerified, description: emailVerified ? text.yes : text.no },
    { term: text.roles, description: roles.map((role) => role.name).join(", ") || text.noRoles },
    {
      term: text.memberSince,
      description: new Date(createdAt).toLocaleDateString(locale.value, { dateStyle: "long" }),
    },
  ];
});
</script>

<template>
  <section :aria-labelledby="headingId" class="space-y-4">
    <h2 :id="headingId" class="text-xl font-semibold">{{ messages.profile.title }}</h2>

    <template v-if="error">
      <Alert variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ describeApiError(error.cause) }}</AlertDescription>
      </Alert>
      <Button @click="refresh()">{{ common.tryAgain }}</Button>
    </template>

    <dl v-else-if="profile" class="divide-y border-y">
      <div
        v-for="{ term, description } in details"
        :key="term"
        class="grid gap-1 py-4 sm:grid-cols-[12rem_1fr] sm:gap-6"
      >
        <dt class="text-muted-foreground">{{ term }}</dt>
        <dd class="font-medium wrap-anywhere">{{ description }}</dd>
      </div>
    </dl>

    <p v-else role="status" class="text-muted-foreground">{{ messages.profile.loading }}</p>
  </section>
</template>
