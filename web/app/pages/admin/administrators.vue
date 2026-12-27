<script setup lang="ts">
import { accessManagementMessages } from "~/messages/accessManagement";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(accessManagementMessages);
useHead({ title: () => messages.value.administrators.title });

const { search, load } = useUserSearch(() => "administrator");
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.administrators.title" :detail="messages.administrators.detail" />
    <UserSearch v-model="search" />
    <PagedList
      v-slot="{ item: user, reload }"
      name="administrators"
      :load="load"
      :empty="messages.noUsers"
    >
      <UserCell :user="user" />
      <IdentityControl :user="user" identity-type="administrator" :reload="reload" />
    </PagedList>
  </div>
</template>
