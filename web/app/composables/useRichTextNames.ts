/** What the references in a text show and do. */
export interface RichTextNames {
  /** `undefined` for somebody or something whose name the user may not see. */
  findName(kind: ReferenceKind, id: string): string | undefined;
  /** Without it, the name of a file is only text. */
  openAttachment?: (attachmentId: string) => void;
}

const RICH_TEXT_NAMES: InjectionKey<RichTextNames> = Symbol("rich text names");

/** Gives every `<RichTextReference>` below the calling component its name. */
export function provideRichTextNames(names: RichTextNames): void {
  provide(RICH_TEXT_NAMES, names);
}

export function useRichTextNames(): RichTextNames {
  return inject(RICH_TEXT_NAMES, () => ({ findName: () => undefined }), true);
}

/** What to call somebody or something that a text refers to, also without a name that the user may see. */
export function describeReference(
  kind: ReferenceKind,
  name: string | undefined,
  { someone, file }: { someone: string; file: string },
): string {
  return name ?? (kind === "mention" ? someone : file);
}

/** The name of the entry with `id`. */
export function findRichTextName(
  names: readonly RichTextName[] = [],
  id: string,
): string | undefined {
  return names.find((entry) => entry.id === id)?.name;
}
