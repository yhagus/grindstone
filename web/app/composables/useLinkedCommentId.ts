/** The comment that `?comment=<ID>` in the address leads to. */
export function useLinkedCommentId(): ComputedRef<string | undefined> {
  const route = useRoute();
  return computed(() => {
    const { comment } = route.query;
    return typeof comment === "string" && comment ? comment : undefined;
  });
}
