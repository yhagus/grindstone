import type { Extensions } from "@tiptap/core";
import { Code } from "@tiptap/extension-code";
import { Link } from "@tiptap/extension-link";
import { ListItem } from "@tiptap/extension-list";
import type { Schema } from "@tiptap/pm/model";
import { StarterKit } from "@tiptap/starter-kit";
import * as Y from "yjs";

import { listPageNodes } from "./pageNodes.ts";
import type { PageNodeTexts } from "./pageNodes.ts";
import { isLinkAddress } from "./richText.ts";

/** Where the text stands in the Yjs document of a page. The API reads it there. */
export const PAGE_FIELD = "default";

/**
 * A pasted link can bring a class or a target of its own. The API keeps both, but no text of a page may
 * change how the application looks, so neither is taken over or shown.
 */
const PageLink = Link.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      class: { default: null, parseHTML: () => null, renderHTML: () => ({}) },
      target: { default: null, parseHTML: () => null, renderHTML: () => ({ target: "_blank" }) },
      rel: {
        default: null,
        parseHTML: () => null,
        renderHTML: () => ({ rel: "noopener noreferrer nofollow" }),
      },
    };
  },
});

const ENGLISH_TEXTS: PageNodeTexts = {
  describeTask: (text) => text || "Empty task",
  describeToggle: (isOpen) => (isOpen ? "Close the section" : "Open the section"),
};

/**
 * Everything that a page can contain, with the keys and the Markdown to type for it. `pageNodes` and
 * `pageMarks` in `internal/biz/page_schema.go` have to allow it first: the API refuses anything else. Node.js
 * can import this file, so it uses nothing from Vue or Nuxt: `<PageTextEditor>` adds what draws the nodes.
 * `texts` matter only to an editor that somebody sees.
 */
export function listPageExtensions(texts: PageNodeTexts = ENGLISH_TEXTS): Extensions {
  return [
    StarterKit.configure({
      // Yjs has a history of its own, which leaves the edits of others alone.
      undoRedo: false,
      // Every participant would add one.
      trailingNode: false,
      code: false,
      link: false,
      listItem: false,
    }),
    PageLink.configure({
      openOnClick: false,
      defaultProtocol: "https",
      // "readme.md" is no address.
      shouldAutoLink: isLinkAddress,
    }),
    // Code can be bold or a link. Without `excludes: "code"`, Yjs would store the mark under another name.
    Code.extend({ excludes: "code", priority: 50 }),
    // Edits that come together can leave an item that starts with something else than a paragraph.
    ListItem.extend({ content: "block+" }),
    ...listPageNodes(texts),
  ];
}

/** Yjs adds this to the name of a mark that can cover the same text more than once. */
const REPEATED_MARK = /--[a-zA-Z0-9+/=]{8}$/;

/**
 * Whether `parent` has something that `schema` does not know, which a later version of the application wrote.
 * An editor with this schema would delete it for everybody.
 */
export function hasUnknownContent(parent: Y.XmlFragment, schema: Schema): boolean {
  return parent.toArray().some((child) => {
    if (child instanceof Y.XmlElement) {
      return !(child.nodeName in schema.nodes) || hasUnknownContent(child, schema);
    }
    return child instanceof Y.XmlText && listMarks(child).some((name) => !(name in schema.marks));
  });
}

function listMarks(text: Y.XmlText): string[] {
  const runs: { attributes?: Record<string, unknown> }[] = text.toDelta();
  return runs.flatMap(({ attributes = {} }) =>
    Object.keys(attributes).map((name) => name.replace(REPEATED_MARK, "")),
  );
}
