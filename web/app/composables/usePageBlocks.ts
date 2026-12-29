import type { ChainedCommands, Range } from "@tiptap/core";
import type { Editor } from "@tiptap/vue-3";

import { pageContentMessages } from "~/messages/pageContent";

type BlockName = keyof typeof pageContentMessages.en.blocks.names;

/** What the user has to choose before it can go into the text. */
export type PageBlockRequest = "file" | "page" | "workItem";

/** Formatting that begins at the cursor. */
const EDITS: Record<
  Exclude<BlockName, PageBlockRequest>,
  (chain: ChainedCommands) => ChainedCommands
> = {
  paragraph: (chain) => chain.setParagraph(),
  heading1: (chain) => chain.setHeading({ level: 1 }),
  heading2: (chain) => chain.setHeading({ level: 2 }),
  heading3: (chain) => chain.setHeading({ level: 3 }),
  bulletList: (chain) => chain.toggleBulletList(),
  orderedList: (chain) => chain.toggleOrderedList(),
  taskList: (chain) => chain.toggleTaskList(),
  table: (chain) => chain.insertTable({ rows: 3, cols: 3, withHeaderRow: true }),
  details: (chain) => chain.setDetails(),
  callout: (chain) => chain.toggleWrap("callout", { kind: "info" }),
  blockquote: (chain) => chain.toggleBlockquote(),
  codeBlock: (chain) => chain.setCodeBlock(),
  diagram: (chain) => chain.setNode("diagram"),
  rule: (chain) => chain.setHorizontalRule(),
  mention: (chain) => chain.insertContent("@"),
};

function isRequest(name: BlockName): name is PageBlockRequest {
  return name === "file" || name === "page" || name === "workItem";
}

interface PageBlocks {
  /** The blocks whose name in any language has `query` in it. Spaces do not count, because one ends the menu. */
  search(query: string): RichTextOption[];
  /** Puts the block with the ID in the place of `range`, which is what the user typed to find it. */
  insert(id: string, range: Range): void;
}

/** The menu for blocks of a page. `request` lets the user choose what the text cannot know. */
export function usePageBlocks(
  readEditor: () => Editor,
  request: (kind: PageBlockRequest) => void,
): PageBlocks {
  const messages = useMessages(pageContentMessages);

  function listNames(): BlockName[] {
    const names: BlockName[] = [];
    for (const name in messages.value.blocks.names) {
      // A table in a table is hard to use, above all on a phone.
      if (isBlockName(name) && !(name === "table" && readEditor().isActive("table"))) {
        names.push(name);
      }
    }
    return names;
  }

  function isBlockName(name: string): name is BlockName {
    return name in messages.value.blocks.names;
  }

  return {
    search(query) {
      const wanted = query.toLocaleLowerCase();
      const { names } = messages.value.blocks;
      const hints: Partial<Record<BlockName, string>> = messages.value.blocks.hints;
      return listNames()
        .filter((name) =>
          [names[name], pageContentMessages.en.blocks.names[name], name].some((text) =>
            text.replaceAll(" ", "").toLocaleLowerCase().includes(wanted),
          ),
        )
        .map((name) => ({
          id: name,
          name: names[name],
          detail: hints[name],
        }));
    },
    insert(id, range) {
      if (!isBlockName(id)) return;
      const chain = readEditor().chain().focus().deleteRange(range);
      if (isRequest(id)) {
        chain.run();
        request(id);
      } else EDITS[id](chain).run();
    },
  };
}
