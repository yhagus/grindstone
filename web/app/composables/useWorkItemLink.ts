import type { RouteLocationRaw } from "vue-router";

/**
 * Links to a work item in the workspace at `slug`: over the open page when that has a list of work items, and
 * otherwise on its own page. With `commentId`, the link leads to that comment of it.
 */
export function useWorkItemLink(
  slug: string,
): (key: string, commentId?: string) => RouteLocationRaw {
  const route = useRoute();
  const workItems = useWorkItemNavigation();
  return (key, commentId) => {
    if (workItems.value) return toOpenWorkItem(route.query, key, commentId);
    const path = toWorkItemPath(slug, key);
    return commentId ? { path, query: { comment: commentId } } : path;
  };
}
