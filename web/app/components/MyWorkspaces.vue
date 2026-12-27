<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { workspaceMessages } from "~/messages/workspaces";

/** The workspaces the Staff user is a member of, and the way to create one for those who may. */
const { $api } = useNuxtApp();
const messages = useMessages(workspaceMessages);
const { data: profile } = useProfile();
const titleId = useId();

const canCreate = computed(() => profile.value?.permissions.includes("workspaces:create"));

function load(page: number) {
  return unwrap($api.GET("/api/v1/workspaces", { params: { query: { page } } }));
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.mine.title }}</h2>
      <NuxtLink
        v-if="canCreate"
        to="/workspaces/new"
        :class="buttonVariants({ variant: 'outline', size: 'sm' })"
      >
        {{ messages.create.submit }}
      </NuxtLink>
    </div>
    <PagedList
      v-slot="{ item: workspace }"
      name="my-workspaces"
      :load="load"
      :empty="messages.mine.empty"
    >
      <NuxtLink
        :to="`/${workspace.slug}`"
        class="rounded-sm font-medium wrap-anywhere underline underline-offset-4"
      >
        {{ workspace.name }}
      </NuxtLink>
    </PagedList>
  </section>
</template>
