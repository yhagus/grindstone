interface SharedAnswer<Answer> {
  /** `undefined` until it is loaded. */
  answer: ComputedRef<Answer | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The answer stays when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the state as a change left it. */
  show(current: Answer): Promise<void>;
}

/**
 * What `load` gets from the API. Everyone who calls this with the same `key` shares one answer. Another key
 * loads anew, and the previous answer stays until then.
 */
export function useSharedAnswer<Answer>(
  key: MaybeRefOrGetter<string>,
  load: () => Promise<Answer>,
): SharedAnswer<Answer> {
  const { data, error, status, refresh } = useAsyncData<Answer>(key, (): Promise<Answer> =>
    keepWithoutVerdict(load(), () => data.value),
  );

  return {
    answer: computed(() => data.value),
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
    async show(current) {
      data.value = current;
      // An answer that is on its way may be from before the change.
      if (status.value === "pending") await refresh();
    },
  };
}
