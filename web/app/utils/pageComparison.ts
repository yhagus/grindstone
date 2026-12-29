import { Fragment } from "@tiptap/pm/model";
import type { Node, Schema } from "@tiptap/pm/model";

import type { components } from "../generated/api";

export type PageComparison = components["schemas"]["v1PageComparison"];
type PageBlockChange = components["schemas"]["v1PageBlockChange"];
type PageTextChange = components["schemas"]["v1PageTextChange"];

/** What stands at a place in the text that shows both states of a page. */
export interface PageChange {
  change: Exclude<PageBlockChange["change"], "unchanged">;
  /** Whether it is a piece within a line, and no block of its own. */
  isText: boolean;
  /** Where it is in the text of both states. */
  from: number;
  to: number;
  /** The later state. A changed block has no content here. */
  node: Node;
  /** The earlier type and attributes, or the earlier format, when these are others. */
  former?: Node;
}

/** One text with everything that either state of a page has, and what changed in it. */
export interface MergedComparison {
  doc: Node;
  changes: PageChange[];
}

/** Turns each part into a node, and tells it where it begins. */
function mergeInOrder<Part>(
  parts: readonly Part[],
  start: number,
  merge: (part: Part, from: number) => Node,
): Node[] {
  let position = start;
  return parts.map((part) => {
    const node = merge(part, position);
    position += node.nodeSize;
    return node;
  });
}

/**
 * Puts the blocks of a comparison into one text, so that the editor can draw it like any page. Throws a
 * `RangeError` when they have something that `schema` does not know.
 */
export function mergeComparison(
  blocks: readonly PageBlockChange[],
  schema: Schema,
): MergedComparison {
  const changes: PageChange[] = [];

  function mergeText({ change, node: json, former }: PageTextChange, from: number): Node {
    const node = schema.nodeFromJSON(json);
    if (change !== "unchanged") {
      changes.push({
        change,
        isText: true,
        from,
        to: from + node.nodeSize,
        node,
        former: former && schema.nodeFromJSON(former),
      });
    }
    return node;
  }

  function mergeBlock(
    { change, node: json, former, children, text }: PageBlockChange,
    from: number,
  ) {
    const node = schema.nodeFromJSON(json);
    if (change === "unchanged") return node;
    if (change !== "changed") {
      changes.push({ change, isText: false, from, to: from + node.nodeSize, node });
      return node;
    }
    const content =
      children.length > 0
        ? mergeInOrder(children, from + 1, mergeBlock)
        : mergeInOrder(text, from + 1, mergeText);
    const merged = toReadableBlock(node, text).copy(Fragment.fromArray(content));
    // What changed inside says so itself.
    if (former || children.length === 0) {
      changes.push({
        change,
        isText: false,
        from,
        to: from + merged.nodeSize,
        node,
        former: former && schema.nodeFromJSON(former),
      });
    }
    return merged;
  }

  return { doc: schema.topNodeType.create(null, mergeInOrder(blocks, 0, mergeBlock)), changes };
}

/** A changed block in a form that lets the user see what changed in it. */
function toReadableBlock(block: Node, text: readonly PageTextChange[]): Node {
  const { schema, name } = block.type;
  // What changed in a closed section would stay out of sight.
  if (name === "details") return block.type.create({ ...block.attrs, open: true });
  // Nothing can be drawn from the sources of two diagrams at once.
  const isSourceChanged = text.some(({ change }) => change !== "unchanged");
  return name === "diagram" && isSourceChanged ? schema.node("codeBlock") : block;
}

/** Something about a block that was different before. */
export type FormerSetting =
  | { kind: "type"; type: string; level?: number }
  | { kind: "attribute"; name: string; value: unknown };

/** What was different about a changed block, apart from what it holds. */
export function listFormerSettings(node: Node, former: Node): FormerSetting[] {
  if (former.type !== node.type || former.attrs.level !== node.attrs.level) {
    const { level } = former.attrs;
    const type = former.type.name;
    return [typeof level === "number" ? { kind: "type", type, level } : { kind: "type", type }];
  }
  return Object.entries(former.attrs)
    .filter(([name, value]) => JSON.stringify(value) !== JSON.stringify(node.attrs[name]))
    .map(([name, value]) => ({ kind: "attribute", name, value }));
}

export interface FormatChange {
  /** The names of the marks that came and went. */
  gained: string[];
  lost: string[];
  /** Where the text led before, when that was elsewhere. */
  formerAddress: string | undefined;
}

/** What became of the format of a piece of text that stayed the same. */
export function readFormatChange(node: Node, former: Node): FormatChange {
  const formerNames = listMarkNames(former);
  const names = listMarkNames(node);
  const formerAddress = readAddress(former);
  return {
    gained: names.filter((name) => !formerNames.includes(name)),
    lost: formerNames.filter((name) => !names.includes(name)),
    formerAddress: formerAddress === readAddress(node) ? undefined : formerAddress,
  };
}

function listMarkNames({ marks }: Node): string[] {
  return marks.map(({ type }) => type.name);
}

function readAddress({ marks }: Node): string | undefined {
  const address: unknown = marks.find(({ type }) => type.name === "link")?.attrs.href;
  return typeof address === "string" ? address : undefined;
}
