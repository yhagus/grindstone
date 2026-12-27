<script setup lang="ts" generic="Entry extends CatalogEntry, Content extends CatalogContent">
import type { CatalogTexts } from "~/messages/catalogs";

/** A titled section with everything about one catalog. Without `canManage`, it only shows the entries. */
const props = defineProps<{
  catalog: Catalog<Entry, Content>;
  title: string;
  detail: string;
  texts: CatalogTexts;
  canManage: boolean;
}>();

const titleId = useId();
const createTitleId = useId();
const { entries, failure, reload } = props.catalog;
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-6">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ title }}</h2>
      <p class="max-w-prose text-sm text-muted-foreground">{{ detail }}</p>
    </div>

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!entries" role="status" class="text-muted-foreground">{{ texts.loading }}</p>
    <template v-else-if="canManage">
      <CatalogList :catalog="catalog" :texts="texts" />
      <section :aria-labelledby="createTitleId" class="space-y-4">
        <div class="space-y-1">
          <h3 :id="createTitleId" class="font-semibold">{{ texts.create.title }}</h3>
          <p class="text-sm text-muted-foreground">{{ texts.create.hint }}</p>
        </div>
        <CatalogCreation :catalog="catalog" :texts="texts" />
      </section>
    </template>
    <template v-else>
      <p class="text-sm text-muted-foreground">{{ texts.list.readOnly }}</p>
      <ol v-if="entries.length > 0" class="divide-y border-y">
        <li v-for="entry in entries" :key="entry.id" class="py-3">
          <CatalogLabel :entry="catalog.readContent(entry)" :icon-kind="catalog.iconKind" />
        </li>
      </ol>
      <p v-else class="text-muted-foreground">{{ texts.list.empty }}</p>
    </template>
  </section>
</template>
