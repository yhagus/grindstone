import { isSame } from "./storedValue";

/** The fields of `edited` that differ from `original`. A field can hold anything that JSON can. */
export function findDifferences<Content extends object>(
  original: Content,
  edited: Content,
): Partial<Content> {
  const differences: Partial<Content> = { ...edited };
  for (const field in differences) {
    if (isSame(edited[field], original[field])) delete differences[field];
  }
  return differences;
}

export function isSameContent<Content extends object>(one: Content, other: Content): boolean {
  return Object.keys(findDifferences(one, other)).length === 0;
}

/**
 * Makes the changes that lead from `before` to `edited` in `stored`. A field that `stored` no longer has
 * goes.
 */
export function rebaseContent<Content extends object>(
  before: Content,
  edited: Content,
  stored: Content,
): Content {
  const changed = findDifferences(before, edited);
  for (const field in changed) {
    if (!(field in stored)) delete changed[field];
  }
  return { ...stored, ...changed };
}

/** `content` with the changes in `edits`. */
export function applyEdits<Content extends object>(
  content: Content,
  edits: Partial<Content>,
): Content {
  return { ...content, ...edits };
}

/** The names of the fields that `content` has. */
export function listFields<Content extends object>(
  content: Content,
): Extract<keyof Content, string>[] {
  const fields: Extract<keyof Content, string>[] = [];
  for (const field in content) fields.push(field);
  return fields;
}

/** `content` with only the fields that `isKept` names. */
export function keepFields<Content extends object>(
  content: Content,
  isKept: (field: Extract<keyof Content, string>) => boolean,
): Partial<Content> {
  const kept: Partial<Content> = { ...content };
  for (const field in content) {
    if (!isKept(field)) delete kept[field];
  }
  return kept;
}
