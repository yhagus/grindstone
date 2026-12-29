import type { Node } from "@tiptap/pm/model";

import type { components } from "../generated/api";
import type { AttachmentNodeName, ReferenceNodeName } from "./pageNodes";

/** What a page refers to, as far as the user may know it now. */
export type PageReference = components["schemas"]["v1PageReference"];

const REFERENCE_KINDS: Record<AttachmentNodeName | ReferenceNodeName, PageReference["kind"]> = {
  mention: "user",
  pageReference: "page",
  workItemReference: "work_item",
  image: "attachment",
  video: "attachment",
  file: "attachment",
};

/** Names a reference in a set or map. */
export function toReferenceKey({ kind, id }: Pick<PageReference, "kind" | "id">): string {
  return `${kind}:${id}`;
}

function hasReference(name: string): name is keyof typeof REFERENCE_KINDS {
  return name in REFERENCE_KINDS;
}

/** What a node of the text refers to. `undefined` for any other node. */
export function readReference({
  type,
  attrs,
}: Node): Pick<PageReference, "kind" | "id"> | undefined {
  if (!hasReference(type.name)) return undefined;
  const kind = REFERENCE_KINDS[type.name];
  return { kind, id: String(kind === "attachment" ? attrs.attachmentId : attrs.id) };
}

/** The keys of everything that a text refers to. */
export function listReferenceKeys(text: Node): ReadonlySet<string> {
  const keys = new Set<string>();
  text.descendants((node) => {
    const reference = readReference(node);
    if (reference) keys.add(toReferenceKey(reference));
  });
  return keys;
}

/** The node that shows a file: a picture or video in the text, and anything else as its name. */
export function findAttachmentNode(contentType: string): AttachmentNodeName {
  if (contentType.startsWith("image/")) return "image";
  return contentType.startsWith("video/") ? "video" : "file";
}

/** What to call a person, page or work item in the text, also when the user may not know its name. */
export function describePageReference(
  reference: Partial<PageReference> | undefined,
  texts: { loading: string; unavailable: Record<"user" | "page" | "work_item", string> },
): string {
  const { kind, available, name, key } = reference ?? {};
  if (kind === undefined || kind === "attachment" || available === undefined) return texts.loading;
  if (!available || name === undefined) return texts.unavailable[kind];
  if (kind === "user") return `@${name}`;
  return key ? `${key}: ${name}` : name;
}
