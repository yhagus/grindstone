<script setup lang="ts">
import type { components } from "~/generated/api";
import { accessManagementMessages } from "~/messages/accessManagement";
import { dashboardMessages } from "~/messages/dashboards";

/** Whether `user` has the identity, and the button that enables or disables it. */
const props = defineProps<{
  user: components["schemas"]["v1UserView"];
  identityType: DashboardIdentity;
  /** Loads the list again after a change. */
  reload: () => Promise<void>;
}>();

const { $api, $session } = useNuxtApp();
const messages = useMessages(accessManagementMessages);
const dashboards = useMessages(dashboardMessages);

const identity = computed(() =>
  props.user.identities.find(({ identityType }) => identityType === props.identityType),
);
const isEnabled = computed(() => identity.value?.enabled ?? false);
const name = computed(() => dashboards.value[props.identityType].name);

const status = computed(() => {
  const { enabled, disabled, missing } = messages.value.identity;
  if (!identity.value) return missing;
  return identity.value.enabled ? enabled : disabled;
});
const roles = computed(() => {
  const names = identity.value?.roles.map((role) => role.name).join(", ");
  return names ? messages.value.identity.roles(names) : messages.value.identity.noRoles;
});

const label = computed(() => {
  const { enable, disable } = messages.value.identity;
  return isEnabled.value ? disable(name.value) : enable(name.value);
});
const question = computed(() => {
  if (!isEnabled.value) return undefined;
  const { disableQuestion, disableLastQuestion } = messages.value.identity;
  const hasOther = props.user.identities.some(
    ({ identityType, enabled }) => enabled && identityType !== props.identityType,
  );
  return hasOther
    ? disableQuestion(props.user.email, name.value)
    : disableLastQuestion(props.user.email);
});

async function toggle(): Promise<void> {
  await unwrap(
    $api.PUT("/api/v1/users/{id}/identities/{identityType}", {
      params: { path: { id: props.user.id, identityType: props.identityType } },
      body: { enabled: !isEnabled.value },
    }),
  );
  await props.reload();
  // The user may be the one who is signed in, and the header offers their other dashboard. The row is
  // up to date already, so its next action does not wait for this.
  void $session.check();
}
</script>

<template>
  <div class="space-y-2">
    <p class="text-sm">
      <span class="font-medium">{{ name }}: {{ status }}</span>
      <span class="text-muted-foreground"> ({{ roles }})</span>
    </p>
    <RowAction :label="label" :subject="user.email" :question="question" :run="toggle" />
  </div>
</template>
