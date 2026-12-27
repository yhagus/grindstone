/** The fields of `edited` that differ from `original`. */
export function findDifferences<Content extends Record<string, string>>(
  original: Content,
  edited: Content,
): Partial<Content> {
  const differences: Partial<Content> = { ...edited };
  for (const field in differences) {
    if (edited[field] === original[field]) delete differences[field];
  }
  return differences;
}

export function isSameContent<Content extends Record<string, string>>(
  one: Content,
  other: Content,
): boolean {
  return Object.keys(findDifferences(one, other)).length === 0;
}
