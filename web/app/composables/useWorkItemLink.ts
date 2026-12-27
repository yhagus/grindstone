import type { RouteLocationRaw } from "vue-router";

/**
 * Links from the open work item to another one in the workspace at `slug`. Over a list, the other one opens
 * there too.
 */
export function useWorkItemLink(slug: string): (key: string) => RouteLocationRaw {
  const route = useRoute();
  return (key) =>
    route.params.key === undefined ? toOpenWorkItem(route.query, key) : toWorkItemPath(slug, key);
}
