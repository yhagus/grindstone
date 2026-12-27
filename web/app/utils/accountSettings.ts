/** Settings that follow the account of the signed-in user to every device. */
export interface AccountSettings<Values> {
  /** What applies now: the values of the account, and the changes that it does not have yet. */
  readonly values: ComputedRef<Values>;
  /** Whether the last attempt to save failed. The changes still apply here. */
  readonly hasProblem: ComputedRef<boolean>;
  /** Applies `changes` at once and saves them after a moment, so that a drag is one request. */
  change(changes: Partial<Values>): void;
  /** Saves everything that is not saved yet. Never throws. Returns `false` when that failed. */
  save(): Promise<boolean>;
  /** Saves without waiting for anything, because the page may be about to close. */
  saveOnLeave(): void;
  /** Takes over what the account holds now. Without an answer, everything stays as it is. */
  refresh(): Promise<void>;
}

interface AccountSettingsOptions<Values> {
  /** Names the copy on this device. */
  name: string;
  /** The sign-in that this tab acts for. */
  sessionId: Readonly<Ref<string | undefined>>;
  fields: readonly (keyof Values & string)[];
  /** The valid fields of a stored value. */
  readFields(stored: unknown): Partial<Values>;
  /** What applies until the account has answered for the first time. */
  fallback(): Values;
  requestValues(): Promise<Values>;
  /** Returns what the account holds after the change. */
  requestChange(changes: Partial<Values>): Promise<Values>;
  /**
   * Adapts changes that the API refused, now that the account turned out to hold `current` instead of
   * `known`. Without it, the values of the account replace them.
   */
  adaptRefused?(refused: Partial<Values>, known: Values, current: Values): Partial<Values>;
}

/** What this device knows of the settings. All tabs share it. */
interface DeviceCopy<Values> {
  /** The sign-in that it belongs to. */
  sessionId?: string;
  /** What the account held when a tab last heard of it. */
  saved?: Values;
  /** What the user changed since, field by field. */
  unsaved: Partial<Values>;
}

const SAVE_DELAY_MS = 400;

/**
 * Keeps settings on the account and a copy on this device, which serves the first paint. The copy
 * belongs to one sign-in: the next user of the device neither sees nor saves anything of it. A change
 * goes to the copy first and stays there as unsaved until the API confirms it, so that it survives a
 * failure. Only changed fields are sent, so that devices do not undo each other's changes.
 */
export function createAccountSettings<Values extends object>(
  options: AccountSettingsOptions<Values>,
): AccountSettings<Values> {
  const { sessionId, fields, readFields, fallback } = options;
  const stored = createStoredValue(ACCOUNT_COPY_PREFIX + options.name, readCopy);
  const hasFailed = ref(false);
  /** Whether this tab made changes that are not saved. They are newer than what the account holds. */
  let hasOwnChanges = false;
  let delay: ReturnType<typeof setTimeout> | undefined;
  let saving: Promise<boolean> | undefined;
  /** The changes in the latest request that has no answer yet. */
  let inFlight: Partial<Values> | undefined;

  const copy = computed(() => ownCopy(stored.current.value));
  const values = computed(() => ({
    ...(copy.value.saved ?? fallback()),
    ...copy.value.unsaved,
  }));
  const hasUnsaved = computed(() =>
    fields.some((field) => copy.value.unsaved[field] !== undefined),
  );

  // What happened under the previous sign-in says nothing about this one.
  watch(
    sessionId,
    () => {
      clearTimeout(delay);
      hasFailed.value = false;
      hasOwnChanges = false;
    },
    { flush: "sync" },
  );

  function readCopy(value: unknown): DeviceCopy<Values> {
    const { sessionId: owner, saved, unsaved } = toRecord(value);
    return {
      sessionId: typeof owner === "string" ? owner : undefined,
      saved: saved ? { ...fallback(), ...readFields(saved) } : undefined,
      unsaved: readFields(unsaved),
    };
  }

  /** The copy of an earlier sign-in, perhaps of another user, counts for nothing. */
  function ownCopy(latest: DeviceCopy<Values>): DeviceCopy<Values> {
    return latest.sessionId === sessionId.value
      ? latest
      : { sessionId: sessionId.value, unsaved: {} };
  }

  function updateCopy(change: (latest: DeviceCopy<Values>) => Partial<DeviceCopy<Values>>): void {
    stored.update((latest) => {
      const own = ownCopy(latest);
      return { ...own, ...change(own) };
    });
  }

  /** The fields that `values` has and that pass `test`. */
  function pick(from: Partial<Values>, test: (field: keyof Values) => boolean): Partial<Values> {
    const picked: Partial<Values> = {};
    for (const field of fields) {
      if (from[field] !== undefined && test(field)) picked[field] = from[field];
    }
    return picked;
  }

  /** Forgets that `changes` are unsaved, except where the user has changed the field again. */
  function withoutChanges(unsaved: Partial<Values>, changes: Partial<Values>): Partial<Values> {
    return pick(unsaved, (field) => !isSame(unsaved[field], changes[field]));
  }

  async function send(changes: Partial<Values>): Promise<void> {
    const owner = sessionId.value;
    inFlight = changes;
    try {
      // Another tab may have signed in as somebody else a moment ago. This one then reloads.
      if (readSessionRecord() && readOpenSessionId() !== owner)
        throw new Error("Not this session.");
      const answer = await options.requestChange(changes);
      if (sessionId.value !== owner) return;
      // Other fields of the answer can be older than what this device already knows.
      const confirmed = pick(answer, (field) => changes[field] !== undefined);
      updateCopy(({ saved, unsaved }) => ({
        saved: { ...(saved ?? answer), ...confirmed },
        unsaved: withoutChanges(unsaved, changes),
      }));
    } catch (error) {
      if (sessionId.value !== owner) return;
      if (!(await settleRefusal(changes, error))) {
        hasFailed.value = true;
        throw error;
      }
    } finally {
      if (inFlight === changes) inFlight = undefined;
    }
    if (hasUnsaved.value) return;
    hasFailed.value = false;
    hasOwnChanges = false;
  }

  /** Drops what the API will never take. Returns `false` when another attempt can succeed. */
  async function settleRefusal(changes: Partial<Values>, error: unknown): Promise<boolean> {
    // The user has lost what the settings are about.
    if (isRefusal(error, "NOT_FOUND")) {
      updateCopy(() => ({ unsaved: {} }));
      return true;
    }

    const rejected = rejectedFields(error).map((name) => /^\w+/.exec(name)?.[0]);
    const refused = pick(changes, (field) => rejected.some((name) => name === field));
    if (isSame(refused, {})) return false;

    const known = copy.value.saved;
    updateCopy(({ unsaved }) => ({ unsaved: withoutChanges(unsaved, refused) }));
    await load().catch(() => undefined);
    const current = copy.value.saved;
    if (!known || !current || !options.adaptRefused) return true;

    const adapted = options.adaptRefused(refused, known, current);
    updateCopy(({ unsaved }) => ({ unsaved: { ...withoutChanges(adapted, refused), ...unsaved } }));
    return true;
  }

  async function saveInTurn(): Promise<boolean> {
    try {
      while (hasUnsaved.value) await send(copy.value.unsaved);
      return true;
    } catch {
      return false;
    }
  }

  function save(): Promise<boolean> {
    clearTimeout(delay);
    saving ??= saveInTurn().finally(() => {
      saving = undefined;
    });
    return saving;
  }

  async function load(): Promise<void> {
    const owner = sessionId.value;
    const before = stored.current.value;
    const account = await options.requestValues();
    if (sessionId.value !== owner) return;
    // The answer may be from before this change.
    if (stored.current.value !== before) return load();

    updateCopy(({ saved, unsaved }) => ({
      saved: account,
      // What changed elsewhere since the user made an unsaved change here is newer.
      unsaved: pick(unsaved, (field) => !saved || isSame(saved[field], account[field])),
    }));
  }

  return {
    values,
    hasProblem: computed(() => hasFailed.value && hasUnsaved.value),
    save,

    change(changes) {
      const effective = pick(changes, (field) => !isSame(changes[field], values.value[field]));
      if (isSame(effective, {})) return;
      // Another tab saved what this one could not.
      if (!hasUnsaved.value) hasFailed.value = false;
      updateCopy(({ unsaved }) => ({ unsaved: { ...unsaved, ...effective } }));
      hasOwnChanges = true;
      clearTimeout(delay);
      delay = setTimeout(() => void save(), SAVE_DELAY_MS);
    },

    saveOnLeave() {
      const { unsaved } = copy.value;
      if (!hasOwnChanges || !hasUnsaved.value || isSame(unsaved, inFlight)) return;
      clearTimeout(delay);
      send(unsaved).catch(() => undefined);
    },

    async refresh() {
      if (!sessionId.value) return;
      stored.reload();
      if (hasOwnChanges && !(await save())) return;
      try {
        await load();
      } catch {
        return;
      }
      // Left behind by a page that closed before the API confirmed them.
      if (hasUnsaved.value) await save();
    },
  };
}

/** Removes what this device knows about the settings of the user who signed in as `sessionId`. */
export function removeAccountCopies(sessionId: string): void {
  try {
    const keys = Object.keys(localStorage).filter((key) => key.startsWith(ACCOUNT_COPY_PREFIX));
    for (const key of keys) {
      const copy = toRecord(parseJson(localStorage.getItem(key)));
      if (copy.sessionId === sessionId) localStorage.removeItem(key);
    }
  } catch {
    // The browser blocks site data, so there is no copy.
  }
}
