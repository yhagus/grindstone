/** Puts `ids` in the order of `arranged`. Those that it lacks come last. */
export function arrangeLike(ids: string[], arranged: string[]): string[] {
  const known = arranged.filter((id) => ids.includes(id));
  const others = ids.filter((id) => !arranged.includes(id));
  return [...known, ...others];
}

export function isSameOrder(some: string[], others: string[]): boolean {
  return some.length === others.length && some.every((id, index) => id === others[index]);
}

/**
 * Puts `id` in the place of its neighbour in `visible`, which is `step` places further on. What `arranged`
 * holds besides keeps its place, and the visible IDs that it lacks come last.
 */
export function moveAmong(
  arranged: string[],
  visible: string[],
  id: string,
  step: -1 | 1,
): string[] {
  const neighbour = visible[visible.indexOf(id) + step];
  if (neighbour === undefined) return arranged;
  const all = [...arranged, ...visible.filter((other) => !arranged.includes(other))];
  return swapItems(all, id, neighbour);
}

export function swapItems<Item>(list: Item[], one: Item, other: Item): Item[] {
  return list.map((item) => {
    if (item === one) return other;
    return item === other ? one : item;
  });
}
