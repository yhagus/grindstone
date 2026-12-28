import type { RouteLocationRaw } from "vue-router";

/**
 * Links to a new work item in the workspace at `slug`: over the open page when that has a list of work
 * items, and otherwise on its own page.
 */
export function useCreatedItemLink(slug: string): (key: string) => RouteLocationRaw {
  const route = useRoute();
  const workItems = useWorkItemNavigation();
  return (key) => (workItems.value ? toOpenWorkItem(route.query, key) : toWorkItemPath(slug, key));
}
