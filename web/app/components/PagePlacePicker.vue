<script setup lang="ts">
import { pageMessages } from "~/messages/pages";

interface PagePlaceTexts {
  chosen: (place: string) => string;
  none: string;
  search: string;
  results: string;
  choose: (place: string) => string;
  noMatch: string;
  more: (shown: number, total: number) => string;
}

/**
 * Chooses the project, folder or page that holds a page, by a part of its name. The model is the ID of one of
 * `places`, or empty. `texts` are for a choice of something else in the tree.
 */
const props = defineProps<{
  tree: WorkspaceTree;
  label: string;
  places: readonly TreeEntry[];
  error?: string;
  texts?: PagePlaceTexts;
}>();
const placeId = defineModel<string>({ required: true });

/** To find any other place, the user types more of its name. */
const MOST_SHOWN = 6;

const messages = useMessages(pageMessages);
const place = computed(() => props.texts ?? messages.value.place);
const { nameEntry, namePlace } = useTreeNames();
const frame = useTemplateRef("frame");
const text = ref("");

const chosen = computed(() => props.places.find(({ id }) => id === placeId.value));
const matches = computed(() => {
  const search = text.value.trim().toLocaleLowerCase();
  return props.places.filter(
    (entry) => entry.id !== placeId.value && nameEntry(entry).toLocaleLowerCase().includes(search),
  );
});
const shown = computed(() => matches.value.slice(0, MOST_SHOWN));
const outcome = computed(() => {
  const { noMatch, more } = place.value;
  if (matches.value.length === 0) return text.value.trim() ? noMatch : "";
  return matches.value.length > MOST_SHOWN ? more(MOST_SHOWN, matches.value.length) : "";
});

async function choose({ id }: TreeEntry): Promise<void> {
  placeId.value = id;
  text.value = "";
  // The button had the focus and is gone.
  await nextTick();
  frame.value?.querySelector("input")?.focus();
}
</script>

<template>
  <fieldset ref="frame" class="min-w-0 space-y-3 text-sm">
    <legend class="font-medium">{{ label }}</legend>
    <p role="status" class="flex items-center gap-2 wrap-anywhere">
      <template v-if="chosen">
        <component
          :is="findEntryIcon(chosen)"
          aria-hidden="true"
          class="size-4 shrink-0 text-muted-foreground"
        />
        <span class="min-w-0">{{ place.chosen(namePlace(tree, chosen)) }}</span>
      </template>
      <template v-else>{{ place.none }}</template>
    </p>
    <TextField
      v-model="text"
      type="search"
      :label="place.search"
      :error="error"
      autocomplete="off"
      autocapitalize="none"
      spellcheck="false"
      @keydown.enter.prevent
    />
    <p role="status" :class="outcome ? 'text-muted-foreground' : 'sr-only'">{{ outcome }}</p>
    <ul v-if="shown.length > 0" :aria-label="place.results" class="space-y-1">
      <li v-for="entry in shown" :key="entry.id">
        <Button
          type="button"
          variant="outline"
          class="h-auto touch-target min-h-9 w-full justify-start text-left font-normal wrap-anywhere whitespace-normal"
          :aria-label="place.choose(namePlace(tree, entry))"
          @click="choose(entry)"
        >
          <component :is="findEntryIcon(entry)" aria-hidden="true" class="shrink-0" />
          {{ namePlace(tree, entry) }}
        </Button>
      </li>
    </ul>
  </fieldset>
</template>
