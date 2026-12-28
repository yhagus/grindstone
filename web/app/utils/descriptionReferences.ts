import type { RichTextName } from "./richText";
import type { WorkItem } from "./workItems";

/**
 * Whom and what the description of `item` refers to, as far as the user may see it.
 *
 * TODO: the generated types of the API do not have `descriptionMentions` and `descriptionAttachments` yet.
 * Read both directly once they do, and delete this file.
 */
export function readDescriptionReferences(item: WorkItem): {
  mentions: RichTextName[];
  attachments: RichTextName[];
} {
  const fields = new Map<string, unknown>(Object.entries(item));
  return {
    mentions: readNames(fields.get("descriptionMentions"), "userId"),
    attachments: readNames(fields.get("descriptionAttachments"), "attachmentId"),
  };
}

function readNames(entries: unknown, idField: string): RichTextName[] {
  if (!Array.isArray(entries)) return [];
  return entries.flatMap((entry: unknown) => {
    if (typeof entry !== "object" || entry === null) return [];
    const fields = new Map<string, unknown>(Object.entries(entry));
    const id = fields.get(idField);
    const name = fields.get("name");
    return typeof id === "string" && typeof name === "string" ? [{ id, name }] : [];
  });
}
