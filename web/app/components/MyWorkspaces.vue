<script setup lang="ts">
import { UsersRound } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { workspaceMessages } from "~/messages/workspaces";

const LIST_NAME = "my-workspaces";

/**
 * The workspaces the Staff user is a member of, and the way to create one with `canCreate`. Someone
 * without any reads what a workspace is and how to get into one.
 */
defineProps<{ canCreate: boolean }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMessages);
const titleId = useId();

function load(page: number) {
  return unwrap($api.GET("/api/v1/workspaces", { params: { query: { page } } }));
}

const { data: loadedList } = useNuxtData<Awaited<ReturnType<typeof load>>>(LIST_NAME);
const hasNoWorkspaces = computed(() => loadedList.value?.total === 0);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.mine.title }}</h2>
      <NuxtLink
        v-if="canCreate && !hasNoWorkspaces"
        to="/workspaces/new"
        :class="buttonVariants({ variant: 'outline', size: 'sm' })"
      >
        {{ messages.create.submit }}
      </NuxtLink>
    </div>
    <PagedList :name="LIST_NAME" :load="load" :empty="messages.mine.empty" refresh-on-return>
      <template #empty>
        <div class="space-y-4 rounded-lg border bg-card p-6 text-card-foreground">
          <UsersRound aria-hidden="true" class="size-8 text-primary" />
          <div class="space-y-2">
            <p role="status" class="font-medium">{{ messages.mine.empty }}</p>
            <p class="text-muted-foreground">{{ messages.mine.whatItIs }}</p>
            <p class="text-muted-foreground">{{ messages.mine.howToJoin }}</p>
          </div>
          <div v-if="canCreate" class="space-y-3">
            <p class="text-muted-foreground">{{ messages.mine.howToCreate }}</p>
            <NuxtLink to="/workspaces/new" :class="buttonVariants()">
              {{ messages.create.submit }}
            </NuxtLink>
          </div>
        </div>
      </template>
      <template #default="{ item: workspace }">
        <NuxtLink
          :to="`/${workspace.slug}`"
          class="rounded-sm font-medium wrap-anywhere underline underline-offset-4"
        >
          {{ workspace.name }}
        </NuxtLink>
      </template>
    </PagedList>
  </section>
</template>
