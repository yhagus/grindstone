<script setup lang="ts">
import { CircleAlert, LoaderCircle } from "@lucide/vue";
import {
  ListboxContent,
  ListboxFilter,
  ListboxGroup,
  ListboxGroupLabel,
  ListboxItem,
  ListboxRoot,
} from "reka-ui";
import type { AcceptableValue } from "reka-ui";

import { commandMessages } from "~/messages/commands";
import { workspaceSearchMessages } from "~/messages/workspaceSearch";

/** The list of commands with a search. `refusedLabel` names the command that the user has just lost. */
const props = defineProps<{
  groups: CommandGroup[];
  /** The command that waits until the access of the user is checked. */
  checkingId?: string;
  refusedLabel?: string;
  workspacesStatus: "loading" | "failed" | "ready";
}>();
const emit = defineEmits<{ run: [command: Command]; dismiss: [] }>();

const messages = useMessages(commandMessages);
const { openDialog, returnFocus } = useFrameDialogs();

const listId = useId();
const listbox = useTemplateRef("listbox");
const query = ref("");
const highlighted = shallowRef<{ value: AcceptableValue }>();

const isOpen = computed(() => openDialog.value === "commands");
const words = computed(() => query.value.toLocaleLowerCase().split(/\s+/).filter(Boolean));
const searchMessages = useMessages(workspaceSearchMessages);
const { group: searchGroup, workspaceId, pending, failed } = useWorkspaceSearch(query, isOpen);
const local = computed(() =>
  props.groups
    .filter(({ isSearchOnly }) => !isSearchOnly || words.value.length > 0)
    .map((group) => ({ ...group, commands: group.commands.filter(isMatch) }))
    .filter(({ commands }) => commands.length > 0),
);
const matches = computed(() =>
  searchGroup.value ? [searchGroup.value, ...local.value] : local.value,
);
const matchCount = computed(() =>
  matches.value.reduce((count, { commands }) => count + commands.length, 0),
);

function isMatch({ label }: Command): boolean {
  const text = label.toLocaleLowerCase();
  return words.value.every((word) => text.includes(word));
}

// After a refusal, the user sees what else there is.
watch([isOpen, () => props.refusedLabel], () => {
  query.value = "";
});

/**
 * Gives Enter a command to run. Reka UI drops the highlight with its option, and when the pointer
 * leaves the list, which also happens when the list shrinks below a pointer that rests on it.
 */
async function keepHighlight(): Promise<void> {
  await nextTick();
  const list = listbox.value;
  if (!list || list.highlightedElement) return;
  if (highlighted.value) list.highlightItem(highlighted.value.value, { focus: false });
  if (!list.highlightedElement) list.highlightFirstItem();
}
watch(matches, keepHighlight);
watch(searchGroup, async (found) => {
  if (!found || query.value.trim()) return;
  await nextTick();
  listbox.value?.highlightFirstItem();
});
</script>

<template>
  <Dialog :open="isOpen" @update:open="emit('dismiss')">
    <DialogContent
      class="top-4 translate-y-0 md:top-[12dvh] md:max-h-[84dvh]"
      @close-auto-focus="returnFocus"
    >
      <DialogTitle>{{ messages.title }}</DialogTitle>
      <Alert v-if="refusedLabel" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ messages.refused(refusedLabel) }}</AlertDescription>
      </Alert>

      <ListboxRoot
        ref="listbox"
        loop
        highlight-on-hover
        class="grid min-w-0 gap-3"
        @highlight="highlighted = $event"
        @leave="keepHighlight"
      >
        <ListboxFilter v-model="query" auto-focus as-child>
          <Input
            v-model="query"
            role="combobox"
            autocomplete="off"
            autocapitalize="off"
            spellcheck="false"
            aria-expanded="true"
            aria-autocomplete="list"
            class="touch-target"
            :aria-controls="listId"
            :aria-label="messages.search"
            :placeholder="workspaceId ? searchMessages.placeholder : messages.search"
            maxlength="200"
          />
        </ListboxFilter>
        <p role="status" class="sr-only">
          {{ checkingId ? messages.checking : (searchGroup?.title ?? messages.found(matchCount)) }}
        </p>
        <p v-if="failed" class="px-2 text-sm text-destructive">{{ searchMessages.unavailable }}</p>
        <p v-else-if="pending && !matchCount" class="px-2 text-sm text-muted-foreground">
          {{ searchMessages.searching }}
        </p>
        <p v-else-if="matchCount === 0" class="px-2 text-sm wrap-anywhere text-muted-foreground">
          {{ messages.nothing(query.trim()) }}
        </p>

        <ListboxContent
          :id="listId"
          :aria-label="messages.title"
          class="space-y-3 overflow-y-auto text-sm"
          :class="refusedLabel ? 'max-h-[40dvh]' : 'max-h-[min(30rem,60dvh)]'"
        >
          <ListboxGroup v-for="group in matches" :key="group.id">
            <ListboxGroupLabel
              data-slot="command-group-title"
              class="px-2 py-1 text-xs font-medium text-muted-foreground"
            >
              {{ group.title }}
            </ListboxGroupLabel>
            <!-- Reka UI draws an option again only when an attribute changes, so the key holds the label. -->
            <ListboxItem
              v-for="command in group.commands"
              :key="`${command.id} ${command.label} ${command.snippet ?? ''}`"
              :value="command.id"
              :disabled="command.isCurrent"
              :aria-busy="command.id === checkingId"
              class="flex touch-target cursor-pointer items-center gap-2.5 rounded-md px-2 py-1.5 outline-none aria-disabled:cursor-default aria-disabled:opacity-60 data-highlighted:bg-theme-subtle data-highlighted:text-theme-text"
              @select.prevent="emit('run', command)"
            >
              <LoaderCircle
                v-if="command.id === checkingId"
                aria-hidden="true"
                class="size-4 shrink-0 animate-spin"
              />
              <component
                :is="command.icon"
                v-else
                aria-hidden="true"
                class="size-4 shrink-0 text-muted-foreground"
              />
              <span class="min-w-0 flex-1 wrap-anywhere">
                <span data-slot="command-label" class="line-clamp-2">{{ command.label }}</span>
                <span
                  v-if="command.snippet"
                  class="mt-0.5 line-clamp-2 text-xs text-muted-foreground"
                  >{{ command.snippet }}</span
                >
              </span>
              <span
                v-if="command.isCurrent || command.hint"
                class="shrink-0 text-xs text-muted-foreground"
              >
                {{ command.isCurrent ? messages.current : command.hint }}
              </span>
              <KeyNames
                v-if="command.singleKey || command.modifiedKey"
                :keys="nameKeys(command)"
                class="max-md:hidden"
              />
            </ListboxItem>
          </ListboxGroup>
        </ListboxContent>

        <p v-if="workspacesStatus === 'loading'" class="px-2 text-sm text-muted-foreground">
          {{ messages.loadingWorkspaces }}
        </p>
        <p v-else-if="workspacesStatus === 'failed'" class="px-2 text-sm text-destructive">
          {{ messages.workspacesFailed }}
        </p>
      </ListboxRoot>
    </DialogContent>
  </Dialog>
</template>
