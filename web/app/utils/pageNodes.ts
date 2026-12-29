import {
  InputRule,
  mergeAttributes,
  Node,
  textblockTypeInputRule,
  wrappingInputRule,
} from "@tiptap/core";
import type { Attributes, Extensions } from "@tiptap/core";
import { CodeBlock } from "@tiptap/extension-code-block";
import { Details, DetailsContent, DetailsSummary } from "@tiptap/extension-details";
import { TaskItem, TaskList } from "@tiptap/extension-list";
import { Table, TableCell, TableHeader, TableRow } from "@tiptap/extension-table";

/*
 * The nodes of a page beyond those of `StarterKit`, as `internal/biz/page_schema.go` accepts them. What
 * refers to something holds only its ID: a name would grow stale, and tell readers what they may not know.
 */

export const CALLOUT_KINDS = ["info", "success", "warning", "danger"] as const;
export type CalloutKind = (typeof CALLOUT_KINDS)[number];

export function isCalloutKind(value: unknown): value is CalloutKind {
  return CALLOUT_KINDS.some((kind) => kind === value);
}

/** What the controls inside the text say to assistive technology. */
export interface PageNodeTexts {
  describeTask(text: string): string;
  describeToggle(isOpen: boolean): string;
}

/** The nodes that show a file of the page, as blocks. */
export const ATTACHMENT_NODES = ["image", "video", "file"] as const;
export type AttachmentNodeName = (typeof ATTACHMENT_NODES)[number];
/** The nodes that name somebody or something, within a line. */
export const REFERENCE_NODES = ["mention", "pageReference", "workItemReference"] as const;
export type ReferenceNodeName = (typeof REFERENCE_NODES)[number];

/** How many rows or columns a pasted cell can cover. The API takes more, but each one costs time. */
const MOST_COVERED = 100;
/** What the API takes as the width of an image or video, in pixels. */
const MOST_WIDTH = 10_000;
/** The API takes an ID only in the form in which it writes it. */
const UUID = /^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/;

/** A whole number from 1 to `most`. `undefined` for anything else, which pasted HTML can have. */
function readCount(element: HTMLElement, attribute: string, most: number): number | undefined {
  const count = Number(element.getAttribute(attribute));
  return Number.isInteger(count) && count >= 1 && count <= most ? count : undefined;
}

function countCovered(name: "colspan" | "rowspan"): Attributes {
  return {
    [name]: {
      default: 1,
      parseHTML: (element) => readCount(element, name, MOST_COVERED) ?? 1,
    },
  };
}

/** A pasted cell keeps what it covers, but no width: the columns of a page find theirs by themselves. */
function restrictCell(attributes: Attributes | undefined): Attributes {
  return {
    ...attributes,
    ...countCovered("colspan"),
    ...countCovered("rowspan"),
    colwidth: { ...attributes?.colwidth, parseHTML: () => null },
  };
}

const PageTable = Table.extend({
  /** `||| ` starts a table of two columns, and each further line adds one. */
  addInputRules() {
    return [
      new InputRule({
        find: /^(\|{3,12})\s$/,
        handler: ({ range, match, chain }) => {
          if (this.editor.isActive("table")) return null;
          const cols = (match[1]?.length ?? 0) - 1;
          chain().deleteRange(range).insertTable({ rows: 3, cols, withHeaderRow: true }).run();
          return undefined;
        },
      }),
    ];
  },
});
const PageTableCell = TableCell.extend({
  addAttributes() {
    return restrictCell(this.parent?.());
  },
});
const PageTableHeader = TableHeader.extend({
  addAttributes() {
    return restrictCell(this.parent?.());
  },
});

/** Whether it is open is stored, so it is so for everybody. A reader who may not edit opens it alone. */
const PageDetails = Details.extend({
  addCommands() {
    const commands = this.parent?.();
    return {
      ...commands,
      // Somebody who adds a section goes on inside it.
      setDetails:
        () =>
        ({ chain }) =>
          chain()
            .command((props) => commands?.setDetails?.()(props) ?? false)
            .updateAttributes("details", { open: true })
            .run(),
    };
  },
  /** `:::details ` starts a section. */
  addInputRules() {
    return [
      new InputRule({
        find: /^:::details\s$/,
        handler: ({ range, chain }) => {
          chain().deleteRange(range).setDetails().run();
        },
      }),
    ];
  },
});

/** Blocks that stand out from the text around them, such as a warning. */
const Callout = Node.create({
  name: "callout",
  group: "block",
  content: "block+",
  defining: true,
  addAttributes: () => ({
    kind: {
      default: "info",
      parseHTML: (element) => {
        const { callout } = element.dataset;
        return isCalloutKind(callout) ? callout : "info";
      },
      renderHTML: ({ kind }) => ({ "data-callout": kind }),
    },
  }),
  parseHTML: () => [{ tag: "div[data-callout]" }],
  renderHTML: ({ HTMLAttributes }) => ["div", HTMLAttributes, 0],
  /** `::: ` starts one, and `:::warning ` one of that kind. */
  addInputRules() {
    return [
      wrappingInputRule({
        find: /^:::(info|success|warning|danger)?\s$/,
        type: this.type,
        getAttributes: ([, kind]) => ({ kind: kind ?? "info" }),
      }),
    ];
  },
});

/** The source of a diagram in the language of Mermaid. The keys are those of a code block. */
const Diagram = CodeBlock.extend({
  name: "diagram",
  // Before the code block, which would take the same HTML and Markdown.
  priority: 110,
  addAttributes: () => ({}),
  parseHTML: () => [{ tag: "pre[data-diagram]", preserveWhitespace: "full" }],
  renderHTML: () => ["pre", { "data-diagram": "" }, ["code", 0]],
  addCommands: () => ({}),
  addKeyboardShortcuts() {
    const { "Mod-Alt-c": _codeBlock, ...shortcuts } = this.parent?.() ?? {};
    return shortcuts;
  },
  addInputRules() {
    return [textblockTypeInputRule({ find: /^```mermaid[\s\n]$/, type: this.type })];
  },
});

/** A node that shows a file of the page. The HTML has nothing but the ID, so nobody can load it from there. */
function createAttachmentNode(name: AttachmentNodeName): Node {
  const mediaAttributes: Attributes = {
    alt: {
      default: null,
      parseHTML: (element) => element.dataset.alt || null,
      renderHTML: ({ alt }) => (alt ? { "data-alt": alt } : {}),
    },
    width: {
      default: null,
      parseHTML: (element) => readCount(element, "data-width", MOST_WIDTH) ?? null,
      renderHTML: ({ width }) => (width ? { "data-width": width } : {}),
    },
  };
  return Node.create({
    name,
    group: "block",
    atom: true,
    // A drag on a video moves its position.
    draggable: name !== "video",
    addAttributes: () => ({
      attachmentId: {
        default: null,
        parseHTML: (element) => element.getAttribute("data-attachment"),
        renderHTML: ({ attachmentId }) => ({ "data-attachment": attachmentId }),
      },
      ...(name === "file" ? {} : mediaAttributes),
    }),
    parseHTML: () => [
      {
        tag: `div[data-page-${name}]`,
        getAttrs: (element) => (isId(element.getAttribute("data-attachment")) ? {} : false),
      },
    ],
    renderHTML: ({ HTMLAttributes }) => [
      "div",
      mergeAttributes(HTMLAttributes, { [`data-page-${name}`]: "" }),
    ],
  });
}

const REFERENCE_ATTRIBUTES: Record<ReferenceNodeName, string> = {
  // Descriptions and comments have the same one, so a mention can move between them.
  mention: "data-mention-id",
  pageReference: "data-page-id",
  workItemReference: "data-work-item-id",
};

/** A node that names a person, a page or a work item, as far as the reader may know it. */
function createReferenceNode(name: ReferenceNodeName): Node {
  const idAttribute = REFERENCE_ATTRIBUTES[name];
  const attributes: Attributes = {
    id: {
      default: null,
      parseHTML: (element) => element.getAttribute(idAttribute),
      renderHTML: ({ id }) => ({ [idAttribute]: id }),
    },
  };
  return Node.create({
    name,
    group: "inline",
    inline: true,
    atom: true,
    addAttributes: () =>
      name === "mention"
        ? {
            ...attributes,
            mentionSuggestionChar: { default: "@", parseHTML: () => "@", rendered: false },
          }
        : attributes,
    parseHTML: () => [
      {
        tag: `span[${idAttribute}]`,
        getAttrs: (element) => (isId(element.getAttribute(idAttribute)) ? {} : false),
      },
    ],
    renderHTML: ({ HTMLAttributes }) => ["span", HTMLAttributes],
  });
}

function isId(value: string | null): boolean {
  return value !== null && UUID.test(value);
}

/** The nodes, with the keys and the Markdown to type for them. */
export function listPageNodes({ describeTask, describeToggle }: PageNodeTexts): Extensions {
  return [
    PageTable.configure({ renderWrapper: true }),
    TableRow,
    PageTableHeader,
    PageTableCell,
    TaskList,
    // Edits that come together can leave an item that starts with something else than a paragraph.
    TaskItem.extend({ content: "block+" }).configure({
      nested: true,
      a11y: { checkboxLabel: ({ firstChild }) => describeTask(firstChild?.textContent ?? "") },
    }),
    PageDetails.configure({
      persist: true,
      // Otherwise an open section would be drawn closed first.
      openWithoutDelay: true,
      renderToggleButton: ({ element, isOpen }) => {
        element.setAttribute("aria-label", describeToggle(isOpen));
        element.setAttribute("aria-expanded", String(isOpen));
      },
    }),
    DetailsSummary,
    DetailsContent,
    Callout,
    Diagram,
    ...ATTACHMENT_NODES.map(createAttachmentNode),
    ...REFERENCE_NODES.map(createReferenceNode),
  ];
}

/**
 * Opens the closed sections around `element` for this reader alone, because the button of each would open it for
 * everybody. `label` is what that button says then.
 */
export function openSectionsAround(element: Element, label: string): void {
  let content = element.closest("[data-type=detailsContent]");
  while (content) {
    const section: Element | null = content.closest("[data-type=details]");
    if (section && content.hasAttribute("hidden")) {
      section.classList.add("is-open");
      // The view of the node shows its content when it hears this, as after a press of the button.
      content.dispatchEvent(new Event("toggleDetailsContent"));
      const button = section.querySelector(":scope > button");
      button?.setAttribute("aria-expanded", "true");
      button?.setAttribute("aria-label", label);
    }
    content = section?.parentElement?.closest("[data-type=detailsContent]") ?? null;
  }
}
