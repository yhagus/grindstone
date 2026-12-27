/** How many pages a list has that the API hands out in parts of `limit`. An empty one has a page too. */
export function countPages({ total, limit }: { total: number; limit: number }): number {
  return Math.max(1, Math.ceil(total / limit));
}
