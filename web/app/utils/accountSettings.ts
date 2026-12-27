/** Settings that follow the account of the signed-in user to every device. */
export interface AccountSettings<Values> {
  /** What applies now: the values of the account, and the changes that it does not have yet. */
  readonly values: ComputedRef<Values>;
  /**
   * Whether changes need the user, because the last attempt to save failed or because they are
   * contested. They still apply here.
   */
  readonly hasProblem: ComputedRef<boolean>;
  /**
   * Whether the account got another value for an unsaved change that an earlier page left behind. That
   * change is not saved until the user decides with `retry()`, `revert()` or a new change.
   */
  readonly isContested: ComputedRef<boolean>;
  /** Applies `changes` at once and saves them after a moment, so that a drag is one request. */
  change(changes: Partial<Values>): void;
  /** Saves everything but contested changes. Never throws. Returns `false` when something is left. */
  save(): Promise<boolean>;
  /** Saves everything, because the user wants to keep their changes. Never throws. */
  retry(): Promise<void>;
  /** Drops the contested changes, so that the values of the account apply. */
  revert(): void;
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
  /** Whether the API takes these settings from the session now. Changes wait on the device until then. */
  isAccepted?(): boolean;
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
  /** What the account held before, for each unsaved field that changed on the account meanwhile. */
  contested: Partial<Values>;
}

const SAVE_DELAY_MS = 400;

/**
 * Keeps settings on the account and a copy on this device, which serves the first paint. The copy
 * belongs to one sign-in: the next user of the device neither sees nor saves anything of it. A change
 * goes to the copy first and stays there as unsaved until the API confirms it, so that it survives a
 * failure. Only changed fields are sent, so that devices do not undo each other's changes. When the
 * account got another value before a later page could save the change, the user decides.
 */
export function createAccountSettings<Values extends object>(
  options: AccountSettingsOptions<Values>,
): AccountSettings<Values> {
  const { sessionId, fields, readFields, fallback, isAccepted = () => true } = options;
  const stored = createStoredValue(ACCOUNT_COPY_PREFIX + options.name, readCopy);
  const hasFailed = ref(false);
  /** The unsaved fields that the user decided on in this tab. They win over what the account holds. */
  const decidedFields = shallowRef<(keyof Values)[]>([]);
  /** Whether changes that an earlier page left behind have been compared with the account. */
  let isCompared = false;
  let delay: ReturnType<typeof setTimeout> | undefined;
  let saving: Promise<boolean> | undefined;
  /** The changes in the latest request that has no answer yet. */
  let inFlight: Partial<Values> | undefined;

  const copy = computed(() => ownCopy(stored.current.value));
  const values = computed(() => ({
    ...(copy.value.saved ?? fallback()),
    ...copy.value.unsaved,
  }));
  /** What can be saved without a question to the user. */
  const pending = computed(() => {
    const { unsaved, contested } = copy.value;
    return pick(unsaved, (field) => contested[field] === undefined || isDecided(field));
  });
  const hasPending = computed(() => !isSame(pending.value, {}));
  const isContested = computed(() => !isSame(copy.value.contested, {}));

  // What happened under the previous sign-in says nothing about this one.
  watch(
    sessionId,
    () => {
      clearTimeout(delay);
      hasFailed.value = false;
      decidedFields.value = [];
      isCompared = false;
    },
    { flush: "sync" },
  );

  function readCopy(value: unknown): DeviceCopy<Values> {
    const { sessionId: owner, saved, unsaved, contested } = toRecord(value);
    return {
      sessionId: typeof owner === "string" ? owner : undefined,
      saved: saved ? { ...fallback(), ...readFields(saved) } : undefined,
      unsaved: readFields(unsaved),
      contested: readFields(contested),
    };
  }

  /** The copy of an earlier sign-in, perhaps of another user, counts for nothing. */
  function ownCopy(latest: DeviceCopy<Values>): DeviceCopy<Values> {
    return latest.sessionId === sessionId.value
      ? latest
      : { sessionId: sessionId.value, unsaved: {}, contested: {} };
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

  function isDecided(field: keyof Values): boolean {
    return decidedFields.value.includes(field);
  }

  /** Forgets the decisions about fields that are saved by now. */
  function dropOldDecisions(): void {
    const { unsaved } = copy.value;
    decidedFields.value = decidedFields.value.filter((field) => unsaved[field] !== undefined);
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
      updateCopy(({ saved, unsaved, contested }) => ({
        saved: { ...(saved ?? answer), ...confirmed },
        unsaved: withoutChanges(unsaved, changes),
        contested: pick(contested, (field) => changes[field] === undefined),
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
    dropOldDecisions();
    if (!hasPending.value) hasFailed.value = false;
  }

  /** Drops what the API will never take. Returns `false` when another attempt can succeed. */
  async function settleRefusal(changes: Partial<Values>, error: unknown): Promise<boolean> {
    const owner = sessionId.value;
    // The user has lost what the settings are about.
    if (isRefusal(error, "NOT_FOUND")) {
      updateCopy(() => ({ unsaved: {}, contested: {} }));
      return true;
    }

    const rejected = rejectedFields(error).map((name) => /^\w+/.exec(name)?.[0]);
    const refused = pick(changes, (field) => rejected.some((name) => name === field));
    if (isSame(refused, {})) return false;

    const { saved: before, contested: replaced } = copy.value;
    updateCopy(({ unsaved, contested }) => ({
      unsaved: withoutChanges(unsaved, refused),
      contested: pick(contested, (field) => refused[field] === undefined),
    }));
    await load().catch(() => undefined);
    if (sessionId.value !== owner) return true;
    const current = copy.value.saved;
    if (!current || !options.adaptRefused) return true;

    // What the user saw when they made the changes, unless the account had not answered yet.
    const known = { ...(before ?? current), ...replaced };
    const adapted = options.adaptRefused(refused, known, current);
    updateCopy(({ unsaved }) => ({ unsaved: { ...withoutChanges(adapted, refused), ...unsaved } }));
    return true;
  }

  /** Whether there are changes that this tab did not make and has not compared with the account. */
  function hasLeftovers(): boolean {
    const { unsaved } = copy.value;
    return !isCompared && fields.some((field) => unsaved[field] !== undefined && !isDecided(field));
  }

  async function saveInTurn(): Promise<boolean> {
    const owner = sessionId.value;
    try {
      if (isAccepted() && hasLeftovers()) await load();
      while (isAccepted() && hasPending.value) await send(pending.value);
    } catch {
      if (sessionId.value === owner) hasFailed.value = true;
    }
    return !hasPending.value;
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

    updateCopy(({ saved, unsaved, contested }) => {
      // The account may have got the same value from elsewhere.
      const remaining = withoutChanges(unsaved, account);
      const changedElsewhere = pick(
        saved ?? {},
        (field) => !isDecided(field) && !isSame(saved?.[field], account[field]),
      );
      return {
        saved: account,
        unsaved: remaining,
        contested: pick(
          { ...changedElsewhere, ...contested },
          (field) => remaining[field] !== undefined,
        ),
      };
    });
    isCompared = true;
    dropOldDecisions();
  }

  return {
    values,
    hasProblem: computed(
      () => isAccepted() && (isContested.value || (hasFailed.value && hasPending.value)),
    ),
    isContested,
    save,

    async retry() {
      const contested = fields.filter((field) => copy.value.contested[field] !== undefined);
      decidedFields.value = [...decidedFields.value, ...contested];
      await save();
    },

    revert() {
      updateCopy(({ unsaved, contested }) => ({
        unsaved: pick(unsaved, (field) => contested[field] === undefined),
        contested: {},
      }));
      dropOldDecisions();
    },

    change(changes) {
      const effective = pick(changes, (field) => !isSame(changes[field], values.value[field]));
      if (isSame(effective, {})) return;
      // Another tab saved what this one could not.
      if (!hasPending.value) hasFailed.value = false;
      updateCopy(({ unsaved }) => ({ unsaved: { ...unsaved, ...effective } }));
      const changed = fields.filter((field) => effective[field] !== undefined);
      decidedFields.value = [...decidedFields.value, ...changed];
      clearTimeout(delay);
      delay = setTimeout(() => void save(), SAVE_DELAY_MS);
    },

    saveOnLeave() {
      const own = pick(copy.value.unsaved, isDecided);
      if (!isAccepted() || isSame(own, {}) || isSame(own, inFlight)) return;
      clearTimeout(delay);
      send(own).catch(() => undefined);
    },

    async refresh() {
      if (!sessionId.value || !isAccepted()) return;
      stored.reload();
      if (decidedFields.value.length > 0 && !(await save())) return;
      try {
        await load();
      } catch {
        return;
      }
      // Left behind by a page that closed before the API confirmed them.
      if (hasPending.value) await save();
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
