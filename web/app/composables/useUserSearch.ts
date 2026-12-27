import type { components } from "~/generated/api";

interface UserSearch {
  search: Ref<string>;
  load: ComputedRef<(page: number) => Promise<components["schemas"]["v1ListUsersResponse"]>>;
}

/**
 * Finds users by `search`, a part of their name or email address. With `identity`, only users who
 * have that identity, enabled or not. Give `load` to `<PagedList>`.
 */
export function useUserSearch(
  identity: () => DashboardIdentity | undefined = () => undefined,
): UserSearch {
  const { $api } = useNuxtApp();
  const search = ref("");

  const load = computed(() => {
    const filter = { search: search.value || undefined, identity: identity() };
    return (page: number) =>
      unwrap($api.GET("/api/v1/users", { params: { query: { ...filter, page } } }));
  });

  return { search, load };
}
