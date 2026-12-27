interface ImpactPreview<Preview> {
  /** What the API said last. It stays while it is loaded again. */
  preview: Readonly<ShallowRef<Preview | undefined>>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  isLoading: Readonly<Ref<boolean>>;
  /** Never throws. Only the last call counts, because the one before asked about something else. */
  load(): Promise<void>;
  /** Forgets everything, also what is on its way. */
  clear(): void;
}

/** Loads what a change would touch with `ask`, always anew, because work items move all the time. */
export function useImpactPreview<Preview>(ask: () => Promise<Preview>): ImpactPreview<Preview> {
  const preview = shallowRef<Preview>();
  const failure = shallowRef<unknown>();
  const isLoading = ref(false);
  let lastRequest = 0;

  return {
    preview,
    failure,
    isLoading,
    async load() {
      lastRequest += 1;
      const request = lastRequest;
      isLoading.value = true;
      failure.value = undefined;
      try {
        const answer = await ask();
        if (request === lastRequest) preview.value = answer;
      } catch (error) {
        if (request !== lastRequest) return;
        preview.value = undefined;
        failure.value = error;
      } finally {
        if (request === lastRequest) isLoading.value = false;
      }
    },
    clear() {
      lastRequest += 1;
      preview.value = undefined;
      failure.value = undefined;
      isLoading.value = false;
    },
  };
}
