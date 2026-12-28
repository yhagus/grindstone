import { richTextMessages } from "~/messages/richText";

interface NewDescription {
  /** The people whom it can mention. `undefined` until they are loaded. */
  people: ComputedRef<readonly RichTextName[] | undefined>;
  /** Whether `text` refers to somebody or something that a new work item in the list cannot refer to. */
  hasStaleReferences(text: string): boolean;
  /** The text as the API takes it, with plain words in the place of those references. */
  dropStaleReferences(text: string): string;
}

/**
 * What the description of a new work item in the list can refer to. A draft or template can mention somebody who
 * may not view the list, or refer to a file, which only an existing work item has. The API refuses both.
 */
export function useNewDescription(
  workspaceId: string,
  readListId: () => string | undefined,
): NewDescription {
  const messages = useMessages(richTextMessages);
  const { people } = useAssignablePeople(workspaceId, readListId);

  const isKept: ReferenceFilter = (kind, id) =>
    kind === "mention" && (people.value?.some((person) => person.id === id) ?? true);

  return {
    people,
    hasStaleReferences: (text) => hasOtherReferences(text, isKept),
    dropStaleReferences: (text) =>
      replaceOtherReferences(text, isKept, (kind) =>
        kind === "mention" ? messages.value.someone : messages.value.file,
      ),
  };
}
