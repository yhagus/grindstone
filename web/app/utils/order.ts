/** Puts `ids` in the order of `arranged`. Those that it lacks come last. */
export function arrangeLike(ids: string[], arranged: string[]): string[] {
  const known = arranged.filter((id) => ids.includes(id));
  const others = ids.filter((id) => !arranged.includes(id));
  return [...known, ...others];
}

export function isSameOrder(some: string[], others: string[]): boolean {
  return some.length === others.length && some.every((id, index) => id === others[index]);
}
