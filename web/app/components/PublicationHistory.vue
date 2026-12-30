<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";

/** Who published and withdrew something, the latest first. Another `state` reads it again. */
const props = defineProps<{
  state: PublicationState;
  load: () => Promise<PublicationEntry[]>;
}>();

const messages = useMessages(publicationMessages);
const { formatDateTime } = useDates();
const id = useId();

const entries = shallowRef<PublicationEntry[]>();
const failure = shallowRef<unknown>();

async function read(): Promise<void> {
  try {
    entries.value = await props.load();
    failure.value = undefined;
  } catch (error) {
    failure.value = error;
  }
}
void read();
watch(
  () => props.state.publishedAt,
  () => void read(),
);

function describeEntry({ action, by }: PublicationEntry): string {
  const { history } = messages.value;
  return history[action](by?.name ?? history.somebody);
}
</script>

<template>
  <section :aria-labelledby="id" class="space-y-2 border-t pt-4">
    <h3 :id="id" class="text-sm font-semibold">{{ messages.history.title }}</h3>
    <LoadFailure v-if="failure" :error="failure" @retry="read" />
    <p v-else-if="!entries" role="status" class="text-sm text-muted-foreground">
      {{ messages.history.loading }}
    </p>
    <p v-else-if="entries.length === 0" class="text-sm text-muted-foreground">
      {{ messages.history.empty }}
    </p>
    <ol v-else class="space-y-2 text-sm">
      <li
        v-for="entry in entries"
        :key="`${entry.action} ${entry.at}`"
        class="flex flex-wrap justify-between gap-x-4"
      >
        <span class="min-w-0 wrap-anywhere">{{ describeEntry(entry) }}</span>
        <time :datetime="entry.at" class="text-muted-foreground">
          {{ formatDateTime(entry.at) }}
        </time>
      </li>
    </ol>
  </section>
</template>
