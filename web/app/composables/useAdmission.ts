/** How long a form waits for the policy before it is shown without it. */
const ANSWER_LIMIT_MS = 3000;

/**
 * Loads who may register and whether passwords work here, as any visitor may know. It only decides
 * what to offer: without an answer, show the form and let the API refuse.
 */
export function useAdmission() {
  const { $api } = useNuxtApp();

  return useAsyncData("admission", () =>
    unwrap($api.GET("/api/v1/auth/admission", { signal: AbortSignal.timeout(ANSWER_LIMIT_MS) })),
  );
}
