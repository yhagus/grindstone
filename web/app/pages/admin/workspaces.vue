<script setup lang="ts">
import { workspaceMessages } from "~/messages/workspaces";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(workspaceMessages);
useHead({ title: () => messages.value.administration.title });

const { $api } = useNuxtApp();
const list = useTemplateRef("list");
const listTitleId = useId();

function load(page: number) {
  return unwrap($api.GET("/api/v1/admin/workspaces", { params: { query: { page } } }));
}
</script>

<template>
  <div class="space-y-10">
    <PageHeading :title="messages.administration.title" :detail="messages.administration.detail" />

    <WorkspaceProvisioningForm @created="list?.showFirstPage()" />

    <section :aria-labelledby="listTitleId" class="space-y-4">
      <h2 :id="listTitleId" class="text-xl font-semibold">
        {{ messages.administration.listTitle }}
      </h2>
      <PagedList
        ref="list"
        v-slot="{ item: workspace }"
        name="installation-workspaces"
        :load="load"
        :empty="messages.administration.empty"
      >
        <div class="grid gap-3 wrap-anywhere sm:grid-cols-2">
          <div>
            <p class="font-medium">{{ workspace.name }}</p>
            <p class="text-sm text-muted-foreground">/{{ workspace.slug }}</p>
          </div>
          <div>
            <p class="text-sm text-muted-foreground">{{ messages.administration.owner }}</p>
            <UserCell :user="workspace.owner" />
          </div>
        </div>
      </PagedList>
    </section>
  </div>
</template>
