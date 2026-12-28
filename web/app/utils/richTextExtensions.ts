import { mergeAttributes, Node } from "@tiptap/core";
import type { Extensions } from "@tiptap/core";
import { Code } from "@tiptap/extension-code";
import { ListItem, TaskItem, TaskList } from "@tiptap/extension-list";
import { StarterKit } from "@tiptap/starter-kit";
import { VueNodeViewRenderer } from "@tiptap/vue-3";

import RichTextReferenceView from "../components/RichTextReferenceView.vue";
import { HEADING_LEVELS, isLinkAddress } from "./richText";
import type { RichTextSurface } from "./richText";

/** A node that stands for a person or a file. `idField` is the attribute with its ID. */
function createReference(name: "mention" | "attachment", idField: string): Node {
  const idAttribute = `data-${name}-id`;
  return Node.create({
    name,
    group: "inline",
    inline: true,
    atom: true,
    addAttributes: () => ({
      [idField]: {
        default: "",
        parseHTML: (element) => element.getAttribute(idAttribute),
        renderHTML: (attributes) => ({ [idAttribute]: attributes[idField] }),
      },
      label: {
        default: "",
        parseHTML: (element) => element.getAttribute("data-label"),
        renderHTML: (attributes) => ({ "data-label": attributes.label }),
      },
    }),
    parseHTML: () => [{ tag: `span[${idAttribute}]` }],
    renderHTML: ({ HTMLAttributes }) => ["span", mergeAttributes(HTMLAttributes)],
    addNodeView: () => VueNodeViewRenderer(RichTextReferenceView),
  });
}

/** Everything that a text of `surface` can have, with the keys and the Markdown to type for it. */
export function listRichTextExtensions(
  surface: RichTextSurface,
  describeTask: (text: string) => string,
): Extensions {
  const isDescription = surface === "description";
  return [
    StarterKit.configure({
      heading: isDescription && { levels: [...HEADING_LEVELS] },
      horizontalRule: isDescription && {},
      underline: false,
      code: false,
      listItem: false,
      link: {
        openOnClick: false,
        defaultProtocol: "https",
        // The same addresses as in the saved Markdown.
        isAllowedUri: isLinkAddress,
        // "readme.md" is no address.
        shouldAutoLink: isLinkAddress,
      },
    }),
    // Links can have code in them. It is written last, because nothing in it is formatting.
    Code.extend({ excludes: "", priority: 50 }),
    // An item can also start with something else than a paragraph.
    ListItem.extend({ content: "block+" }),
    TaskList,
    TaskItem.extend({ content: "block+" }).configure({
      nested: true,
      a11y: { checkboxLabel: ({ firstChild }) => describeTask(firstChild?.textContent ?? "") },
    }),
    createReference("mention", "userId"),
    createReference("attachment", "attachmentId"),
  ];
}
