<script setup lang="ts" generic="Item extends { id: string }">
import { CircleAlert } from "@lucide/vue";

import { accessManagementMessages } from "~/messages/accessManagement";
import { commonMessages } from "~/messages/common";

/**
 * A list that the API hands out in pages. Another `load`, for example with another filter, starts at
 * the first page again. `name` is the key of the loaded data. `empty` is shown when nothing matches,
 * unless the slot of that name says more. With `refreshOnReturn`, the list is loaded again each time
 * the user comes back to the tab.
 */
const props = defineProps<{
  name: string;
  load: (page: number) => Promise<{ items: Item[]; total: number; page: number; limit: number }>;
  empty: string;
  refreshOnReturn?: boolean;
}>();
/** The page to show. Bind it to keep it elsewhere, for example in the address. */
const requestedPage = defineModel<number>("page", { default: 1 });
/** Sent whenever the list shows other items. */
const emit = defineEmits<{ shown: [items: Item[]] }>();
/** Call `reload` after a change, so that the list shows what the API reports. */
defineSlots<{
  default(row: { item: Item; reload: () => Promise<void> }): unknown;
  /** Stands above the rows. `total` counts those of every page. */
  summary?(list: { total: number }): unknown;
  empty?(): unknown;
}>();

const common = useMessages(commonMessages);
const messages = useMessages(accessManagementMessages);
const { describeApiError } = useApiErrorMessages();

watch(
  () => props.load,
  () => {
    requestedPage.value = 1;
  },
);

const {
  data: list,
  error,
  refresh,
} = useAsyncData(props.name, loadRequestedPage, { watch: [requestedPage, () => props.load] });

watch(list, (current) => emit("shown", current?.items ?? []), { immediate: true });

const pages = computed(() => (list.value ? countPages(list.value) : 1));

async function loadRequestedPage() {
  const answer = await props.load(requestedPage.value);
  // The last page disappears with its last row.
  const lastPage = countPages(answer);
  return answer.page > lastPage ? props.load(lastPage) : answer;
}

function countPages({ total, limit }: { total: number; limit: number }): number {
  return Math.max(1, Math.ceil(total / limit));
}

function goToPage(page: number): void {
  if (page >= 1 && page <= pages.value) requestedPage.value = page;
}

async function reload(): Promise<void> {
  await refresh();
}

/** Loads the list again from the start, where a new item appears when the newest come first. */
async function showFirstPage(): Promise<void> {
  if (requestedPage.value === 1) await reload();
  else requestedPage.value = 1;
}

let lastCheck = 0;

/** Unlike `reload`, this leaves the list as it is when the API cannot say what is there now. */
async function checkAgain(): Promise<void> {
  if (error.value) return reload();
  const shown = list.value;
  if (!shown) return;
  const check = ++lastCheck;
  try {
    const current = await loadRequestedPage();
    // A later check, or something the user did meanwhile, may have loaded a newer list.
    if (check === lastCheck && list.value === shown) list.value = current;
  } catch {
    // The next check asks again.
  }
}

if (props.refreshOnReturn) onScopeDispose(onTabReturn(() => void checkAgain()));

defineExpose({ showFirstPage, checkAgain });
</script>

<template>
  <div v-if="error" class="space-y-4">
    <Alert variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ describeApiError(error.cause) }}</AlertDescription>
    </Alert>
    <Button @click="refresh()">{{ common.tryAgain }}</Button>
  </div>

  <div v-else-if="list" class="space-y-4">
    <slot name="summary" :total="list.total" />
    <nav
      v-if="pages > 1"
      :aria-label="messages.paging.name"
      class="flex flex-wrap items-center gap-3 text-sm"
    >
      <Button
        variant="outline"
        size="sm"
        class="aria-disabled:opacity-50"
        :aria-disabled="list.page === 1"
        @click="goToPage(list.page - 1)"
      >
        {{ messages.paging.previous }}
      </Button>
      <p role="status">{{ messages.paging.position(list.page, pages) }}</p>
      <Button
        variant="outline"
        size="sm"
        class="aria-disabled:opacity-50"
        :aria-disabled="list.page === pages"
        @click="goToPage(list.page + 1)"
      >
        {{ messages.paging.next }}
      </Button>
    </nav>

    <slot v-if="list.items.length === 0" name="empty">
      <p role="status" class="text-muted-foreground">{{ empty }}</p>
    </slot>
    <ul v-else class="divide-y border-y">
      <li v-for="item in list.items" :key="item.id" class="space-y-3 py-4">
        <slot :item="item" :reload="reload" />
      </li>
    </ul>
  </div>

  <p v-else role="status" class="text-muted-foreground">{{ messages.loading }}</p>
</template>
