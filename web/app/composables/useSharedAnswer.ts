/** What the API answered to the request that `key` names. */
interface KeyedAnswer<Answer> {
  key: string;
  answer: Answer;
}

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
 * loads anew. The previous answer stays until then, but never takes the place of one that failed.
 */
export function useSharedAnswer<Answer>(
  key: MaybeRefOrGetter<string>,
  load: () => Promise<Answer>,
): SharedAnswer<Answer> {
  const { data, error, status, refresh } = useAsyncData(key, (): Promise<KeyedAnswer<Answer>> => {
    const askedKey = toValue(key);
    return keepWithoutVerdict(
      load().then((answer) => ({ key: askedKey, answer })),
      // Nuxt starts another key with the answer for the previous one.
      () => (data.value?.key === askedKey ? data.value : undefined),
    );
  });

  return {
    answer: computed(() => data.value?.answer),
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
    async show(current) {
      data.value = { key: toValue(key), answer: current };
      // An answer that is on its way may be from before the change.
      if (status.value === "pending") await refresh();
    },
  };
}
