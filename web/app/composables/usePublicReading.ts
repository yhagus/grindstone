/** Why there is nothing to read. Every refusal of the API is the same, so that readers learn nothing from it. */
export type PublicReadingFailure = "notFound" | "rateLimited" | "unreachable";

interface PublicReading<Answer> {
  /** `undefined` until it is loaded, and after a failure. */
  answer: ComputedRef<Answer | undefined>;
  failure: ComputedRef<PublicReadingFailure | undefined>;
  /** The token of the open link. Send it in the body of requests only. */
  token: ComputedRef<string | undefined>;
  reload(): Promise<void>;
}

/**
 * Reads what the public link in the address leads to. `key` names the kind of resource. It must not contain the token,
 * which stays in the fragment, where a reload finds it again.
 */
export function usePublicReading<Answer>(
  key: string,
  read: (token: string) => Promise<Answer>,
): PublicReading<Answer> {
  const route = useRoute();
  const token = computed(() => readPublicToken(route.hash));

  const { data, error, status, refresh } = useAsyncData(
    `public:${key}`,
    async () => (token.value ? { answer: await read(token.value) } : undefined),
    { watch: [token] },
  );
  const isPending = computed(() => status.value === "pending" || status.value === "idle");

  return {
    answer: computed(() => (isPending.value ? undefined : data.value?.answer)),
    failure: computed(() => {
      if (isPending.value) return undefined;
      if (error.value) return readPublicFailure(error.value.cause);
      return token.value ? undefined : "notFound";
    }),
    token,
    reload: () => refresh(),
  };
}

/** What readers may know about why a request failed. */
export function readPublicFailure(cause: unknown): PublicReadingFailure {
  if (isRefusal(cause, "RATE_LIMITED")) return "rateLimited";
  return isVerdict(cause) ? "notFound" : "unreachable";
}
