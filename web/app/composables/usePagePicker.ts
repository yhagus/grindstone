import { Extension } from "@tiptap/core";
import type { Editor as CoreEditor, Range } from "@tiptap/core";
import { PluginKey, TextSelection } from "@tiptap/pm/state";
import { exitSuggestion, Suggestion } from "@tiptap/suggestion";
import type { Editor } from "@tiptap/vue-3";

/** What the user is choosing beside the cursor. `range` is what they typed for it. */
interface PagePicker {
  kind: "people" | "blocks";
  query: string;
  range: Range;
}

interface PagePickers {
  /** Opens the lists while the user types. */
  extension: Extension;
  picker: Readonly<Ref<PagePicker | undefined>>;
  position: Readonly<Ref<{ left: string; top: string }>>;
  close(): void;
  /** Types the character that opens a list, for a button. */
  start(kind: PagePicker["kind"]): void;
}

const CHARACTERS: Record<PagePicker["kind"], string> = { people: "@", blocks: "/" };
const KEYS: Record<PagePicker["kind"], PluginKey> = {
  people: new PluginKey("pagePeople"),
  blocks: new PluginKey("pageBlocks"),
};
/** What holds only text, so that nothing from a list fits. */
const PLAIN_BLOCKS = ["codeBlock", "diagram", "detailsSummary"];

function isPlain(editor: CoreEditor): boolean {
  return PLAIN_BLOCKS.some((name) => editor.isActive(name));
}

/** The lists of a page beside the cursor: people after `@` and blocks after `/`. */
export function usePagePicker(
  readEditor: () => Editor,
  frame: Readonly<Ref<HTMLElement | null>>,
): PagePickers {
  const picker = shallowRef<PagePicker>();
  const position = ref({ left: "0px", top: "0px" });

  function open(next: PagePicker): void {
    if (!frame.value) return;
    position.value = placeBelowText(readEditor().view, frame.value, next.range.from);
    picker.value = next;
  }

  function listen(kind: PagePicker["kind"], editor: CoreEditor): ReturnType<typeof Suggestion> {
    return Suggestion({
      editor,
      pluginKey: KEYS[kind],
      char: CHARACTERS[kind],
      allowedPrefixes: [" ", "("],
      allow: () => editor.view.hasFocus() && !isPlain(editor),
      render: () => ({
        onStart: ({ range, query }) => open({ kind, range, query }),
        onUpdate: ({ range, query }) => open({ kind, range, query }),
        onExit: () => {
          if (picker.value?.kind === kind) picker.value = undefined;
        },
      }),
    });
  }

  return {
    extension: Extension.create({
      name: "pagePicker",
      addProseMirrorPlugins() {
        return [listen("people", this.editor), listen("blocks", this.editor)];
      },
    }),
    picker,
    position,
    close() {
      if (picker.value) exitSuggestion(readEditor().view, KEYS[picker.value.kind]);
      picker.value = undefined;
    },
    start(kind) {
      const editor = readEditor();
      // The list opens only for somebody who types, so the focus has to be there first.
      editor.view.focus();
      if (isPlain(editor) || !(editor.state.selection instanceof TextSelection)) writeBelow(editor);
      const { $from } = editor.state.selection;
      const isAfterWord = $from.parentOffset > 0 && !/\s$/.test($from.nodeBefore?.text ?? "");
      editor
        .chain()
        .insertContent(isAfterWord ? ` ${CHARACTERS[kind]}` : CHARACTERS[kind])
        .run();
    },
  };
}
