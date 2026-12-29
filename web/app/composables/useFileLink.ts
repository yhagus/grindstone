/** The API gives links for 60 seconds. An older one than this may end before it is used. */
const FRESH_MS = 50_000;

interface FileLink {
  /** The address of the bytes. `undefined` until there is one. */
  address: Readonly<Ref<string | undefined>>;
  hasFailed: Readonly<Ref<boolean>>;
  /** Asks for another link. Never throws. */
  renew(): Promise<void>;
  /** Whether the browser may no longer be able to begin a request with the present link. */
  isOutdated(): boolean;
  /** To call when the browser got something from the present link. */
  noteLoaded(): void;
  /** To call when it did not. This gets another link if that can help, and otherwise gives up. */
  noteFailure(): void;
}

/**
 * The link of an image or video, which has to be renewed whenever the browser asks the storage again later. The
 * age counts from its arrival, because the clock of the device can be wrong.
 */
export function useFileLink(requestLink: () => Promise<{ url: string }>): FileLink {
  const address = shallowRef<string>();
  const hasFailed = ref(false);
  let arrivedAt = 0;
  /** Whether the present link ever worked. Another one helps only then, or when this one got too old. */
  let hasWorked = false;

  function isOutdated(): boolean {
    return performance.now() - arrivedAt > FRESH_MS;
  }

  async function renew(): Promise<void> {
    hasFailed.value = false;
    try {
      const { url } = await requestLink();
      arrivedAt = performance.now();
      hasWorked = false;
      address.value = url;
    } catch {
      hasFailed.value = true;
    }
  }

  return {
    address,
    hasFailed,
    renew,
    isOutdated,
    noteLoaded() {
      hasWorked = true;
    },
    noteFailure() {
      if (hasWorked || isOutdated()) void renew();
      else hasFailed.value = true;
    },
  };
}
