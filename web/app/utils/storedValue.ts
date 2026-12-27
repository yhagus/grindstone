/** A value that all tabs of this browser share. */
export interface StoredValue<Value> {
  readonly current: Readonly<Ref<Value>>;
  /** Replaces the value with what `change` makes of the latest one, whichever tab wrote that. */
  update(change: (latest: Value) => Value): void;
  /** Reads the value again, in case the browser did not say that another tab changed it. */
  reload(): void;
}

/**
 * Keeps a value in local storage under `key`, as JSON, and follows what other tabs write there. `read`
 * makes a value of anything that may be stored, `undefined` included. When the browser blocks site
 * data, the value lasts until the page is reloaded.
 */
export function createStoredValue<Value>(
  key: string,
  read: (stored: unknown) => Value,
): StoredValue<Value> {
  const current: Ref<Value> = shallowRef(read(undefined));

  function readLatest(): Value {
    let text: string | null;
    try {
      text = localStorage.getItem(key);
    } catch {
      return current.value;
    }
    return read(parseJson(text));
  }

  /** Keeps the object while nothing in it changed, so that a new one always means a change. */
  function show(value: Value): void {
    if (!isSame(value, current.value)) current.value = value;
  }

  function reload(): void {
    show(readLatest());
  }

  reload();
  window.addEventListener("storage", (event) => {
    // Without a key, everything was cleared.
    if (event.key === key || event.key === null) reload();
  });

  return {
    current,
    reload,
    update(change) {
      const changed = change(readLatest());
      show(changed);
      try {
        localStorage.setItem(key, JSON.stringify(changed));
      } catch {
        // The browser blocks site data.
      }
    },
  };
}

/** Whether two values that can be stored as JSON are alike. */
export function isSame(one: unknown, other: unknown): boolean {
  return JSON.stringify(one) === JSON.stringify(other);
}

/** The fields of something read from storage, each of a type that is still to be checked. */
export function toRecord(stored: unknown): Partial<Record<string, unknown>> {
  return typeof stored === "object" && stored !== null ? { ...stored } : {};
}

/** The texts in a stored list, or `undefined` when there is no list. */
export function readNames(stored: unknown): string[] | undefined {
  return Array.isArray(stored) ? stored.filter((name) => typeof name === "string") : undefined;
}

/** `values` without the fields that are `undefined`, so that spreading it keeps the defaults. */
export function dropMissing<Values extends object>(values: Partial<Values>): Partial<Values> {
  const present = { ...values };
  for (const field in present) {
    if (present[field] === undefined) delete present[field];
  }
  return present;
}

export function parseJson(text: string | null): unknown {
  if (text === null) return undefined;
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}
