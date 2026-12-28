import { applyEdits, findDifferences } from "./edits";
import { arrangeLike, isSameOrder } from "./order";

/** A part of something that is edited as a whole list, such as an option of a custom field. */
interface ListEntry {
  id: string;
}

const DRAFT_PREFIX = "draft-";
let draftCount = 0;

/** An ID for an entry that the API does not know yet. */
export function startDraftId(): string {
  draftCount += 1;
  return `${DRAFT_PREFIX}${draftCount}`;
}

export function isDraftEntry({ id }: ListEntry): boolean {
  return id.startsWith(DRAFT_PREFIX);
}

/**
 * Makes the changes that lead from `before` to `edited` in `stored`. Entries that somebody else added or
 * deleted follow `stored`. `readName` gives what tells the entries of one list apart.
 */
export function rebaseEntries<Entry extends ListEntry>(
  before: readonly Entry[],
  edited: readonly Entry[],
  stored: readonly Entry[],
  readName: (entry: Entry) => string,
): Entry[] {
  // A new entry of a saved edit has got its real ID. Its name tells which one it is.
  const storedIds = new Map(
    before.filter(isDraftEntry).map((draft) => {
      const saved = stored.find((entry) => readName(entry) === readName(draft).trim());
      return [draft.id, saved?.id ?? draft.id];
    }),
  );
  const adoptId = (entry: Entry): Entry => ({
    ...entry,
    id: storedIds.get(entry.id) ?? entry.id,
  });
  const original = before.map(adoptId);
  const wanted = edited.map(adoptId);
  const originalById = new Map(original.map((entry) => [entry.id, entry]));
  const wantedById = new Map(wanted.map((entry) => [entry.id, entry]));

  const kept = stored.flatMap((entry) => {
    const start = originalById.get(entry.id);
    if (!start) return [entry];
    const own = wantedById.get(entry.id);
    return own ? [applyEdits(entry, findDifferences(start, own))] : [];
  });
  const added = wanted.filter(({ id }) => !originalById.has(id));
  const merged = [...kept, ...added];

  const orderBefore = original.map(({ id }) => id).filter((id) => wantedById.has(id));
  const wantedOrder = wanted.map(({ id }) => id);
  if (isSameOrder(wantedOrder, [...orderBefore, ...added.map(({ id }) => id)])) return merged;
  const mergedById = new Map(merged.map((entry) => [entry.id, entry]));
  return arrangeLike([...mergedById.keys()], wantedOrder).flatMap((id) => mergedById.get(id) ?? []);
}
