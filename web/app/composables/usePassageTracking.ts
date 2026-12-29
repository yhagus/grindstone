import type { Editor } from "@tiptap/vue-3";

import { pageContentMessages } from "~/messages/pageContent";
import {
  countOutdated,
  readAnchor,
  readPassages,
  showPassageMarks,
} from "~/utils/pagePassageMarks";

/**
 * Shows the passages of the open page in its text, and leads to them. The editor needs `PagePassageMarks`.
 * `untilSaved` waits a moment for edits that are on their way, and returns whether the API has the whole text.
 */
export function usePassageTracking(editor: Editor, untilSaved: () => Promise<boolean>): void {
  const contentTexts = useMessages(pageContentMessages);
  const { marks, lostIds, outdated, request, takeDraft } = usePagePassages();

  function readLost(): void {
    const found = readPassages(editor.state);
    const lost = marks.value.flatMap(({ id }) => (found.has(id) ? [] : [id]));
    if (lost.join() !== [...lostIds.value].join()) lostIds.value = new Set(lost);
  }

  function showMarks(): void {
    if (editor.isDestroyed) return;
    showPassageMarks(editor.view, marks.value);
    readLost();
    // The threads can load after the text, so a request can come before its passage.
    followRequest();
  }

  function followRequest(): void {
    const { value: wanted } = request;
    if (!wanted || editor.isDestroyed || !marks.value.some(({ id }) => id === wanted.id)) return;
    request.value = undefined;
    const range = readPassages(editor.state).get(wanted.id);
    if (range) leadTo(wanted.id, range.from, wanted.takesFocus);
  }

  function leadTo(id: string, position: number, takesFocus: boolean): void {
    const { view } = editor;
    const mark = view.dom.querySelector<HTMLElement>(`[data-passage="${CSS.escape(id)}"]`);
    if (!mark) return;
    openSectionsAround(mark, contentTexts.value.section.close);
    mark.scrollIntoView({ block: "center" });
    if (!takesFocus) return;
    editor.commands.setTextSelection(position);
    // On a phone, the focus would bring up the keyboard over the text.
    if (editor.isEditable && window.matchMedia("(pointer: coarse)").matches) return;
    view.dom.focus({ preventScroll: true });
  }

  onMounted(() => {
    showMarks();
    let outdatedBefore = countOutdated(editor.state);
    editor.on("transaction", ({ transaction }) => {
      if (!transaction.docChanged) return;
      readLost();
      const outdatedNow = countOutdated(editor.state);
      if (outdatedNow > outdatedBefore) outdated.value += 1;
      outdatedBefore = outdatedNow;
    });
  });
  watch(marks, showMarks);
  watch(request, followRequest);

  async function takeAnchor(): Promise<PassageAnchor> {
    if (!(await untilSaved())) throw new PassageProblem("unsaved");
    const anchor = editor.isDestroyed ? undefined : readAnchor(editor.state, DRAFT_PASSAGE);
    if (!anchor) throw new PassageProblem("gone");
    return anchor;
  }
  takeDraft.value = takeAnchor;
  onScopeDispose(() => {
    // Another editor may have taken its place.
    if (takeDraft.value !== takeAnchor) return;
    takeDraft.value = undefined;
    lostIds.value = new Set();
  });
}
