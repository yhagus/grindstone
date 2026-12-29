import { Extension } from "@tiptap/core";
import type { Node } from "@tiptap/pm/model";
import { Plugin, PluginKey } from "@tiptap/pm/state";
import { Decoration, DecorationSet } from "@tiptap/pm/view";
import type { createLowlight } from "lowlight";

type Highlighter = ReturnType<typeof createLowlight>;
type HighlightedCode = ReturnType<Highlighter["highlight"]>["children"];

/** A piece of code with the class that gives it its color. The positions count from the start of the code. */
interface ColoredPart {
  from: number;
  to: number;
  className: string;
}

/** Longer code stays plain, because each key in it would take too long. */
const LONGEST_CODE = 20_000;

const HIGHLIGHTING = new PluginKey<DecorationSet>("pageHighlighting");

/** The languages that a code block offers, under the names that the highlighter has for them. */
export const CODE_LANGUAGES: Readonly<Record<string, string>> = {
  bash: "Bash",
  c: "C",
  cpp: "C++",
  csharp: "C#",
  css: "CSS",
  diff: "Diff",
  go: "Go",
  graphql: "GraphQL",
  xml: "HTML, XML",
  ini: "INI, TOML",
  java: "Java",
  javascript: "JavaScript",
  json: "JSON",
  kotlin: "Kotlin",
  less: "Less",
  lua: "Lua",
  makefile: "Makefile",
  markdown: "Markdown",
  objectivec: "Objective-C",
  perl: "Perl",
  php: "PHP",
  python: "Python",
  r: "R",
  ruby: "Ruby",
  rust: "Rust",
  scss: "SCSS",
  sql: "SQL",
  swift: "Swift",
  typescript: "TypeScript",
  yaml: "YAML",
};

/** Turns the tree of the highlighter into the parts that have a color. */
function listParts(code: HighlightedCode): ColoredPart[] {
  const parts: ColoredPart[] = [];
  let position = 0;
  function visit(nodes: HighlightedCode, classes: readonly string[]): void {
    for (const node of nodes) {
      if (node.type === "text") {
        const from = position;
        position += node.value.length;
        if (classes.length > 0) parts.push({ from, to: position, className: classes.join(" ") });
      } else if (node.type === "element") {
        const { className } = node.properties;
        const own = Array.isArray(className) ? className.map(String) : [];
        visit(node.children, [...classes, ...own]);
      }
    }
  }
  visit(code, []);
  return parts;
}

function hasLanguage(node: Node): boolean {
  return node.type.name === "codeBlock" && Boolean(node.attrs.language);
}

/** Whether there is anything to color, so that nobody loads the highlighter for nothing. */
function needsHighlighter(text: Node): boolean {
  let isNeeded = false;
  text.descendants((node) => {
    isNeeded ||= hasLanguage(node);
    return !isNeeded;
  });
  return isNeeded;
}

/**
 * Colors the code whose block has a language. The highlighter is loaded with the first such block. The colors are
 * only on the screen and never in the document.
 */
export const PageHighlighting = Extension.create({
  name: "pageHighlighting",
  addProseMirrorPlugins() {
    let highlighter: Highlighter | undefined;
    let isLoading = false;
    /** A node of the document never changes, so its colors do not either. */
    const known = new WeakMap<Node, ColoredPart[]>();

    function colorBlock(block: Node): ColoredPart[] {
      const language = String(block.attrs.language);
      if (!highlighter?.registered(language) || block.content.size > LONGEST_CODE) return [];
      const parts =
        known.get(block) ?? listParts(highlighter.highlight(language, block.textContent).children);
      known.set(block, parts);
      return parts;
    }

    function colorText(text: Node): DecorationSet {
      const decorations: Decoration[] = [];
      text.descendants((node, position) => {
        if (!hasLanguage(node)) return;
        const start = position + 1;
        for (const { from, to, className } of colorBlock(node)) {
          decorations.push(Decoration.inline(start + from, start + to, { class: className }));
        }
      });
      return DecorationSet.create(text, decorations);
    }

    return [
      new Plugin({
        key: HIGHLIGHTING,
        state: {
          init: (_config, { doc }) => colorText(doc),
          apply: (transaction, colors) =>
            transaction.docChanged || transaction.getMeta(HIGHLIGHTING)
              ? colorText(transaction.doc)
              : colors,
        },
        props: { decorations: (state) => HIGHLIGHTING.getState(state) },
        view(view) {
          async function load(): Promise<void> {
            if (highlighter || isLoading || !needsHighlighter(view.state.doc)) return;
            isLoading = true;
            try {
              const { common, createLowlight } = await import("lowlight");
              highlighter = createLowlight(common);
              if (!view.isDestroyed) view.dispatch(view.state.tr.setMeta(HIGHLIGHTING, true));
            } catch {
              // The code stays plain until the next change of the text, which tries again.
            } finally {
              isLoading = false;
            }
          }
          void load();
          return {
            update(_view, before) {
              if (before.doc !== view.state.doc) void load();
            },
          };
        },
      }),
    ];
  },
});
