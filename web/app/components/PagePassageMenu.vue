<script setup lang="ts">
import { MessageSquarePlus, MessageSquareText, SquarePen } from "@lucide/vue";
import { TextSelection } from "@tiptap/pm/state";
import type { Editor } from "@tiptap/vue-3";
import { useEventListener } from "@vueuse/core";

import { pagePassageMessages } from "~/messages/pagePassages";
import { isChangeOfOthers, listThreadsAt } from "~/utils/pagePassageMarks";
import { findText, moveChoice, quoteText, toAnchor } from "~/utils/pagePassages";

/**
 * What the user can do with the text that they selected in a page: comment on it, make a work item of it, and open
 * the threads about it. It stands below the selection, because phones put a menu of their own above it. `frame` is
 * the element around the text and this. Somebody who may comment but not edit has no cursor, so the arrow keys
 * choose text for them.
 */
const props = defineProps<{
  editor: Editor;
  frame: HTMLElement | null;
  pageId: string;
  canEdit: boolean;
  /** Whether something else stands beside the cursor now. */
  isCovered: boolean;
  /** Waits a moment for edits that are on their way. Returns whether the API has the whole text. */
  untilSaved: () => Promise<boolean>;
}>();

const messages = useMessages(pagePassageMessages);
const passages = usePagePassages();
const { canComment } = passages;
const { canCreate, openCreation } = useWorkItemCreation();
const menu = useTemplateRef("menu");

const selection = computed(() => {
  const { from, to } = props.editor.state.selection;
  return { from, to };
});
const selected = computed(() => findText(props.editor.state.doc, selection.value));
const canDiscuss = computed(() => canComment.value || canCreate.value);
const threadIds = computed(() => listThreadsAt(props.editor.state, selection.value));

/** Whether the user is at the text, and not in the discussion beside it. */
const isAtText = ref(false);
const isPointing = ref(false);
/** The user closed the menu for this selection, or is writing. */
const isDismissed = ref(false);
const isWaiting = ref(false);
const problem = ref<PassageProblem["reason"]>();

const isShown = computed(
  () =>
    isAtText.value &&
    !isPointing.value &&
    !isDismissed.value &&
    !props.isCovered &&
    ((selected.value !== undefined && canDiscuss.value) || threadIds.value.length > 0),
);

function readIsAtText(): void {
  const { frame, editor } = props;
  if (editor.isDestroyed) return;
  const chosen = document.getSelection();
  // On a phone, somebody can select text that never gets the focus.
  const isChosenHere = chosen?.isCollapsed === false && editor.view.dom.contains(chosen.anchorNode);
  isAtText.value = isChosenHere || (frame?.contains(document.activeElement) ?? false);
}
useEventListener(document, ["selectionchange", "focusin"], readIsAtText);
// The focus is nowhere until this event ends.
useEventListener(document, "focusout", () => void nextTick(readIsAtText));
useEventListener(
  () => props.editor.view.dom,
  "pointerdown",
  () => {
    isPointing.value = true;
  },
);
useEventListener(window, ["pointerup", "pointercancel"], () => {
  isPointing.value = false;
});

props.editor.on("transaction", ({ transaction }) => {
  if (isChangeOfOthers(transaction)) return;
  if (transaction.docChanged) isDismissed.value = true;
  else if (transaction.selectionSet) isDismissed.value = false;
  else return;
  problem.value = undefined;
});

const position = ref({ left: "0px", top: "0px" });
watch(
  [isShown, () => props.editor.state],
  () => {
    if (!isShown.value || !props.frame) return;
    const { to } = selected.value ?? selection.value;
    position.value = placeBelowText(props.editor.view, props.frame, to);
  },
  { flush: "post" },
);

/** Takes the selection as it is now. What the user writes meanwhile does not matter to it. */
function readSelected(): SelectedPassage | undefined {
  const { state } = props.editor;
  const range = selected.value;
  const anchor = range && toAnchor(state, range);
  if (anchor) return { anchor, quote: quoteText(state.doc, range) };
  problem.value = range && "gone";
  return undefined;
}

function comment(): void {
  if (!canComment.value) return;
  const passage = readSelected();
  if (passage) passages.discuss(passage);
}

async function createItem(): Promise<void> {
  if (!canCreate.value || isWaiting.value) return;
  problem.value = undefined;
  const passage = readSelected();
  if (!passage) return;
  isWaiting.value = true;
  try {
    if (!(await props.untilSaved())) {
      problem.value = "unsaved";
      return;
    }
  } finally {
    isWaiting.value = false;
  }
  const { anchor, quote } = passage;
  openCreation({ source: { pageId: props.pageId, passage: anchor, quote } });
}

/** What was just chosen with a key, to read out. */
const spoken = ref("");

function choose(event: KeyboardEvent): void {
  const { state, view } = props.editor;
  const isSideways = event.key === "ArrowLeft" || event.key === "ArrowRight";
  const direction = event.key === "ArrowRight" || event.key === "ArrowDown" ? 1 : -1;
  const step = isSideways ? "word" : "block";
  const next = moveChoice(state.doc, state.selection, step, direction, event.shiftKey);
  if (!next) return;
  event.preventDefault();
  view.dispatch(state.tr.setSelection(TextSelection.create(state.doc, next.anchor, next.head)));
  // The editor leaves the selection of the browser alone while nobody can write.
  const start = view.domAtPos(next.anchor);
  const end = view.domAtPos(next.head);
  document.getSelection()?.setBaseAndExtent(start.node, start.offset, end.node, end.offset);
  const element = end.node instanceof Element ? end.node : end.node.parentElement;
  element?.scrollIntoView({ block: "nearest" });
  const { from, to } = view.state.selection;
  spoken.value = quoteText(view.state.doc, { from, to });
}

function isInMenu(): boolean {
  return menu.value?.contains(document.activeElement) ?? false;
}

/** Leads back from the menu. The text still has its selection. */
function focusText(): void {
  const { view } = props.editor;
  if (props.canEdit) view.focus();
  else view.dom.focus();
}

async function enterMenu(): Promise<void> {
  readIsAtText();
  // The menu appears with the next update.
  await nextTick();
  menu.value?.querySelector("button")?.focus();
}

function runAction(action: PassageAction): void {
  if (action === "menu" && isInMenu()) return focusText();
  // The menu says what goes wrong, so it comes back when the user has closed it.
  isDismissed.value = false;
  switch (action) {
    case "comment":
      return comment();
    case "createItem":
      return void createItem();
    case "menu":
      return void enterMenu();
  }
}

function handleKeydown(event: KeyboardEvent): void {
  if (isComposing(event)) return;
  const action = findPassageAction(event);
  if (action) {
    event.preventDefault();
    // A key that is held down counts once.
    if (!event.repeat) runAction(action);
    return;
  }
  const isInText = event.target === props.editor.view.dom;
  if (event.key === "Escape" && isShown.value && (isInText || isInMenu())) {
    event.preventDefault();
    if (isInMenu()) focusText();
    isDismissed.value = true;
    return;
  }
  const hasModifier = event.ctrlKey || event.metaKey;
  const isReading = !props.canEdit && canDiscuss.value && isInText;
  const isSideways = event.key === "ArrowLeft" || event.key === "ArrowRight";
  // Without Shift, these two scroll the page.
  const isExtending = event.shiftKey && (event.key === "ArrowUp" || event.key === "ArrowDown");
  if (isReading && !hasModifier && !event.altKey && (isSideways || isExtending)) choose(event);
}
// Before the editor, which claims every Enter and Escape for itself.
useEventListener(() => props.frame, "keydown", handleKeydown, { capture: true });
</script>

<template>
  <div>
    <p role="status" class="sr-only">{{ canEdit ? "" : spoken }}</p>
    <!-- A press must not take the selection away. -->
    <div
      v-if="isShown"
      ref="menu"
      role="group"
      :aria-label="messages.selection"
      class="absolute z-10 flex w-max max-w-[min(17rem,100%)] flex-wrap items-center gap-1 rounded-2xl border bg-popover p-1 text-popover-foreground shadow-menu"
      :style="position"
      @pointerdown.prevent
      @mousedown.prevent
    >
      <Button
        v-for="(id, index) in threadIds"
        :key="id"
        type="button"
        variant="ghost"
        size="sm"
        class="touch-target"
        @click="passages.openThread(id)"
      >
        <MessageSquareText aria-hidden="true" />
        {{ messages.showThread(threadIds.length > 1 ? index + 1 : undefined) }}
      </Button>
      <template v-if="selected">
        <Button
          v-if="canComment"
          type="button"
          variant="ghost"
          size="sm"
          class="touch-target"
          :title="joinPassageKeys('comment')"
          @click="comment"
        >
          <MessageSquarePlus aria-hidden="true" />
          {{ messages.comment }}
        </Button>
        <Button
          v-if="canCreate"
          type="button"
          variant="ghost"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          aria-haspopup="dialog"
          :title="joinPassageKeys('createItem')"
          :aria-disabled="isWaiting"
          @click="createItem"
        >
          <SquarePen aria-hidden="true" />
          {{ messages.createItem }}
        </Button>
      </template>
      <p
        role="status"
        class="basis-full px-1 text-xs wrap-anywhere empty:hidden"
        :class="{ 'text-destructive': problem }"
      >
        {{ isWaiting ? messages.waiting : problem && messages[problem] }}
      </p>
    </div>
  </div>
</template>
