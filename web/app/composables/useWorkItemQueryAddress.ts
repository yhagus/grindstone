interface WorkItemQueryAddress {
  /** Which work items to show. `undefined` for all. */
  expression: WritableComputedRef<WorkItemExpression | undefined>;
  /** Whether the address has a filter that nobody can read, so that `expression` leaves it out. */
  isUnreadable: ComputedRef<boolean>;
  /** The order. Without any, the newest come first. */
  sorts: WritableComputedRef<readonly WorkItemSort[]>;
}

/**
 * The filter and the order that the address of a list of work items keeps, so that a reload and a link show the
 * same. A change of either leads to the first page.
 */
export function useWorkItemQueryAddress(): WorkItemQueryAddress {
  const route = useRoute();
  const router = useRouter();

  // Texts, because another part of the address must not make a new filter that says the same.
  const filterText = computed(() => readText("filter"));
  const sortText = computed(() => readText("sort"));
  const readable = computed(() => readExpression(filterText.value));

  function readText(name: "filter" | "sort"): string {
    const { [name]: value } = route.query;
    return typeof value === "string" ? value : "";
  }

  return {
    expression: computed({
      get: () => readable.value,
      set: (expression) => {
        const filter = writeExpression(expression);
        void router.replace({ query: { ...route.query, filter, page: undefined } });
      },
    }),
    isUnreadable: computed(() => filterText.value !== "" && readable.value === undefined),
    sorts: computed({
      get: () => readSorts(sortText.value),
      set: (sorts) => {
        const sort = writeSorts(sorts);
        void router.replace({ query: { ...route.query, sort, page: undefined } });
      },
    }),
  };
}
