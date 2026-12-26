<script setup lang="ts">
import { accessManagementMessages } from "~/messages/accessManagement";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const IDENTITIES: DashboardIdentity[] = ["administrator", "staff"];

const messages = useMessages(accessManagementMessages);
useHead({ title: () => messages.value.identities.title });

const filterId = useId();
const identity = ref<DashboardIdentity | "">("");
const { search, load } = useUserSearch(() => identity.value || undefined);
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-2">
      <h1 class="text-3xl font-semibold tracking-tight">{{ messages.identities.title }}</h1>
      <p class="text-muted-foreground">{{ messages.identities.detail }}</p>
      <p class="text-muted-foreground">{{ messages.identities.bothDisabled }}</p>
    </div>
    <div class="flex flex-wrap items-end gap-x-6 gap-y-4">
      <UserSearch v-model="search" />
      <div class="w-full space-y-2 sm:w-auto">
        <Label :for="filterId">{{ messages.identities.filter }}</Label>
        <select
          :id="filterId"
          v-model="identity"
          class="h-9 w-full rounded-md border bg-background px-2 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          <option value="">{{ messages.identities.everyone }}</option>
          <option v-for="option in IDENTITIES" :key="option" :value="option">
            {{ messages.identities.holders[option] }}
          </option>
        </select>
      </div>
    </div>
    <PagedList
      v-slot="{ item: user, reload }"
      name="identities"
      :load="load"
      :empty="messages.noUsers"
    >
      <UserCell :user="user" />
      <div class="grid gap-4 sm:grid-cols-2">
        <IdentityControl
          v-for="option in IDENTITIES"
          :key="option"
          :user="user"
          :identity-type="option"
          :reload="reload"
        />
      </div>
    </PagedList>
  </div>
</template>
