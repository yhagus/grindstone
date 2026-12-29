import type { components } from "~/generated/api";

/** The work item that the API found at `address`. */
interface AddressAnswer {
  address: string;
  item: WorkItem;
}

export interface OpenWorkItem {
  /** The work item with the key, or `undefined` until the API names it. */
  item: ComputedRef<WorkItem | undefined>;
  /** Nothing is there for this user. Whether the work item exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The work item stays while this runs, and when the API gives no verdict. */
  reload(): Promise<void>;
  /** Whether nothing of it can change, because it or its project is archived. */
  isReadOnly: ComputedRef<boolean>;
  /** Whether to offer a change of the field. The API checks every change itself. */
  canEdit(field: keyof WorkItemValues): boolean;
  /**
   * Saves the fields in `edits`, one change after the other. Ends once `item` is the state after that, also
   * after a refusal. Fields call it through `useWorkItemEdit()`.
   */
  change(edits: WorkItemEdits): Promise<void>;
  /**
   * Sends a change of the work item that is about none of its fields, such as a link, in turn with the
   * others. Ends once `item` is the state after that, also after a refusal, so that the next change of a
   * field starts from the current `updatedAt`.
   */
  changeBeside<Result>(send: () => Promise<Result>): Promise<Result>;
  /** The transitions to offer. The API checks each again. */
  transitions: ComputedRef<WorkItem["transitions"]>;
  /**
   * Moves the work item to another status, after what the user is still editing is saved. Ends like
   * `change()`. `isConfirmed` accepts unfinished sub-items.
   */
  move(toStatusId: string, isConfirmed: boolean): Promise<void>;
  /** What the last changes of this work item came to. While something is not saved, they are not "saved". */
  progress: ComputedRef<"idle" | "saving" | "saved">;
  /**
   * `commit` saves what somebody is still editing, and `isEdited` tells whether anything is left. Both count
   * until the calling component is gone, and so does `listFields`, which names the edited fields.
   */
  registerEdit(
    commit: () => Promise<void>,
    isEdited: Readonly<Ref<boolean>>,
    listFields?: () => readonly WorkItemFieldKey[],
  ): void;
  /** The fields with an edit that is not saved, which `move()` saves first. */
  editedFields: ComputedRef<readonly WorkItemFieldKey[]>;
  /** Saves every edit that can be saved, and waits for that. Never throws. */
  finishSaving(): Promise<void>;
  /** `focus` leads to the controls of `fields`. It counts until the calling component is gone. */
  registerControls(fields: readonly (keyof WorkItemValues)[], focus: FocusField): void;
  /** Leads to the controls of the field with `key`. `undefined` while the user cannot edit it here. */
  findControls(key: WorkItemFieldKey): (() => void) | undefined;
  /** The same for a section that edits no field. The section itself knows whether the user can edit it. */
  registerSectionControls(name: WorkItemSectionName, focus: FocusSection): void;
  findSectionControls(name: WorkItemSectionName): FocusSection | undefined;
}

/** Moves the focus into the section. `toStatusId` is the status that an approval is for. */
export type FocusSection = (toStatusId?: string) => void;

/** Moves the focus to the controls of the field, wherever they are. */
export type FocusField = (field: keyof WorkItemValues) => void;

/**
 * The open work item, found by its current or a former key. This is the only place that holds it, for a
 * page as for a panel: `<WorkItemDetails>` shows it. One `updatedAt` covers all fields. When the API
 * answers `WORK_ITEM_CHANGED`, the current state is loaded, and each field puts its own unsaved edit on top.
 *
 * It follows the live connection. A message about the work item loads it again once the changes of the user are
 * through, and one that takes it away leaves nothing of it here.
 *
 * A cell of a list knows its work item already and gives it with `readKnown`. Nothing is loaded then before a
 * change needs it, and a newer state in the list counts here too, so the list alone follows the connection.
 */
export function useOpenWorkItem(
  workspaceId: string,
  readKey: () => string,
  readKnown?: () => WorkItem,
): OpenWorkItem {
  const { $api, $live, payload } = useNuxtApp();
  const { tree } = useWorkspaceTree();
  const address = computed(() => readKey().toUpperCase());

  function toDataKey(key: string): string {
    return `workspace:${workspaceId}:work-item-address:${key}`;
  }

  /** How many changes besides those of fields ended, and how many of them the last answer includes. */
  let endedChanges = 0;
  let shownChanges = 0;

  /** The address of a work item that a message took away. */
  const lostAddress = ref<string>();
  let lostId: string | undefined;
  /** Counts what messages took away, so that no answer from before that shows it again. */
  let losses = 0;
  /**
   * Whether the next answer counts even if it is the state that is shown. The sections load again with it, and
   * they show more than has a revision, such as files. It holds until the latest request is answered.
   */
  let isEverythingWanted = false;
  let requests = 0;
  let hasAsked = false;

  async function ask(key: string): Promise<AddressAnswer> {
    const params = { path: { workspaceId, key } };
    // Otherwise, nobody would learn of a change between the first answer and the first message.
    if (!hasAsked) await $live.untilSubscribed(workspaceId);
    hasAsked = true;
    requests += 1;
    const request = requests;
    const includedChanges = endedChanges;
    const lossesBefore = losses;
    const found = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/work-item-addresses/{key}", { params }),
    );
    if (losses !== lossesBefore) return ask(key);
    shownChanges = Math.max(shownChanges, includedChanges);
    if (lostAddress.value === key) lostAddress.value = undefined;
    // A change can end while an older state is on its way.
    const shown = item.value;
    const isKept =
      shown && (isLaterState(shown, found) || (!isEverythingWanted && isSame(shown, found)));
    // The answer of a request that another one replaced is not shown.
    if (request === requests) isEverythingWanted = false;
    return { address: key, item: isKept ? shown : found };
  }

  const { data, error, refresh } = useAsyncData(
    () => toDataKey(address.value),
    async (): Promise<AddressAnswer> => {
      const key = address.value;
      try {
        return await keepWithoutVerdict(ask(key), () =>
          isAnswerFor(key, data.value) ? data.value : undefined,
        );
      } catch (failure) {
        // Nuxt would keep the previous answer in its payload, also after the user lost access.
        delete payload.data[toDataKey(key)];
        throw failure;
      }
    },
    { immediate: !readKnown },
  );

  // Nuxt keeps the answer for the previous address until the next one arrives. It still counts when only
  // a former key gave way to the current one.
  const item = computed((): WorkItem | undefined => {
    const found = data.value;
    return isAnswerFor(address.value, found) ? found.item : undefined;
  });

  if (readKnown) {
    watch(
      readKnown,
      (known) => {
        if (item.value && !isLaterState(known, item.value)) return;
        data.value = { address: address.value, item: known };
      },
      { immediate: true },
    );
  }

  const isUnavailable = computed(
    () => lostAddress.value === address.value || isUnavailableAddress(error.value?.cause),
  );

  async function reload(): Promise<void> {
    isEverythingWanted = true;
    await askAgain();
  }

  async function askAgain(): Promise<void> {
    // An answer that is on its way may be from before the user lost access.
    await refresh({ dedupe: "cancel" });
  }

  const isReadOnly = computed(() => {
    if (item.value?.archivedAt) return true;
    const project = item.value && tree.value?.find(item.value.projectId);
    return Boolean(project && tree.value && findArchivedProject(tree.value, project));
  });

  /**
   * Loads the state after the last change, if that failed then. A change that starts from an older one would
   * run into a conflict that is none.
   */
  async function catchUp(): Promise<void> {
    if (shownChanges === endedChanges) return;
    await reload();
    // After a refusal there is no work item any more, which the change itself finds out.
    if (item.value && shownChanges < endedChanges) {
      throw new Error("The state after the last change could not be loaded");
    }
  }

  const pendingChanges = ref(0);
  const wasSaved = ref(false);
  // It says nothing about another work item in the place of this one.
  watch(
    () => item.value?.id,
    () => {
      wasSaved.value = false;
    },
    { flush: "sync" },
  );

  /** The revision of the user's last change until the message about it comes, which says nothing new. */
  let ownRevision: string | undefined;

  /** Sends a change of `current` and shows the state after it. */
  async function patch(
    current: WorkItem,
    body: components["schemas"]["WorkItemServiceUpdateWorkItemBody"],
  ): Promise<void> {
    try {
      const params = { path: { workspaceId, itemId: current.id } };
      const changed = await unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/work-items/{itemId}", { params, body }),
      );
      // The user may have opened another work item meanwhile.
      if (item.value?.id !== changed.id) return;
      ownRevision = changed.updatedAt;
      wasSaved.value = true;
      // Whoever may no longer view the work item after their own change gets nothing but its ID.
      if ("key" in changed) data.value = { address: address.value, item: changed };
      else await reload();
    } catch (refusal) {
      if (isVerdict(refusal) && !isRefusal(refusal, "VALIDATION_FAILED")) await reload();
      throw refusal;
    }
  }

  /** `before` is the state that the user saw when they made the edit. */
  async function send(before: WorkItem | undefined, edits: WorkItemEdits): Promise<void> {
    const current = item.value;
    if (!before || !current) throw new Error("There is no open work item to change");
    // While the edit waited, somebody else's change of the same field can have arrived. With the state
    // that the user saw, the API refuses to replace that.
    const isOutdated = !isSame(readFields(before, edits), readFields(current, edits));
    const { updatedAt } = isOutdated ? before : current;
    await patch(current, { ...toWorkItemChange(edits), updatedAt });
  }

  /** Two changes at once would refuse each other, so each waits for the one before it. */
  let lastChange: Promise<unknown> = Promise.resolve();
  const registeredEdits = shallowReactive(new Map<() => Promise<void>, Readonly<Ref<boolean>>>());
  const hasUnsavedEdits = computed(() =>
    [...registeredEdits.values()].some((isEdited) => isEdited.value),
  );
  const editedFieldLists = shallowReactive(new Set<() => readonly WorkItemFieldKey[]>());
  const controls = shallowReactive(new Map<WorkItemFieldKey, () => void>());
  const sectionControls = shallowReactive(new Map<WorkItemSectionName, FocusSection>());

  if (readKnown) useReadOnReturn(reload);
  else followLiveUpdates();

  function followLiveUpdates(): void {
    /** Whether something can be new that gives the work item no other revision, such as rights or files. */
    let isAnythingChanged = false;
    const reading = createLiveReading(
      async (noteRequests) => {
        await lastChange;
        noteRequests(1);
        isEverythingWanted ||= isAnythingChanged;
        isAnythingChanged = false;
        await askAgain();
        return true;
      },
      () => 1,
    );
    onScopeDispose(
      onTabReturn(() => {
        isAnythingChanged = true;
        reading.request();
      }),
    );
    useLiveUpdates(workspaceId, (message) => {
      if (message.type === "refresh" || message.type === "subscribed") {
        if (!hasAsked) return;
        isAnythingChanged ||= message.type === "refresh" || !message.isFirst;
        reading.request();
      } else if (message.type === "pages") {
        // It shows the title of the page that it came from.
        const pageId = item.value?.sourcePage?.id;
        if (pageId && [...message.changed, ...message.removed].includes(pageId)) reading.request();
      } else if (message.type === "work_items") {
        const { value: open } = item;
        const id = open?.id ?? lostId;
        if (id !== undefined && message.removed.includes(id)) void lose(id);
        // It shows the titles of the others.
        const isNamed = [id, open?.parent?.id, open?.sourceComment?.itemId].some(
          (known) => known && [...message.changed, ...message.removed].includes(known),
        );
        if (!isNamed) return;
        if (id !== undefined && message.changed.includes(id)) {
          const isOwn = ownRevision !== undefined && item.value?.updatedAt === ownRevision;
          ownRevision = undefined;
          isAnythingChanged ||= !isOwn;
        }
        reading.request();
      }
    });
  }

  /** Takes the work item away. A change of the user's own may explain it, so that has its say first. */
  async function lose(id: string): Promise<void> {
    await lastChange;
    if (item.value?.id !== id) return;
    lostId = id;
    losses += 1;
    lostAddress.value = address.value;
    delete payload.data[toDataKey(address.value)];
    data.value = undefined;
  }

  function enqueue<Result>(sendChange: () => Promise<Result>): Promise<Result> {
    pendingChanges.value += 1;
    wasSaved.value = false;
    const result = lastChange
      .then(catchUp)
      .then(sendChange)
      .finally(() => {
        pendingChanges.value -= 1;
      });
    lastChange = result.catch(() => undefined);
    return result;
  }

  async function finishSaving(): Promise<void> {
    await Promise.all([...registeredEdits.keys()].map((commit) => commit()));
  }

  function isEditable(key: WorkItemFieldKey): boolean {
    return !isReadOnly.value && Boolean(item.value?.editableFields.includes(key));
  }

  return {
    item,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : error.value?.cause)),
    reload,
    isReadOnly,
    canEdit: (field) => isEditable(toWorkItemFieldKey(field)),
    change(edits) {
      const before = item.value;
      return enqueue(() => send(before, edits));
    },
    changeBeside(sendChange) {
      const changedId = item.value?.id;
      return enqueue(async () => {
        try {
          const result = await sendChange();
          if (item.value?.id === changedId) wasSaved.value = true;
          return result;
        } finally {
          endedChanges += 1;
          await reload();
        }
      });
    },
    transitions: computed(() => (isReadOnly.value ? [] : (item.value?.transitions ?? []))),
    async move(toStatusId, isConfirmed) {
      const seen = item.value;
      if (!seen) throw new Error("There is no open work item to move");
      await finishSaving();
      return enqueue(async () => {
        const current = item.value;
        if (current?.id !== seen.id) throw new Error("The work item to move is no longer open");
        await patch(current, {
          updatedAt: current.updatedAt,
          statusId: toStatusId,
          expectedStatusId: seen.statusId,
          confirmed: isConfirmed,
        });
      });
    },
    progress: computed(() => {
      if (pendingChanges.value > 0) return "saving";
      return wasSaved.value && !hasUnsavedEdits.value ? "saved" : "idle";
    }),
    registerEdit(commit, isEdited, listFields) {
      registeredEdits.set(commit, isEdited);
      if (listFields) editedFieldLists.add(listFields);
      onScopeDispose(() => {
        registeredEdits.delete(commit);
        if (listFields) editedFieldLists.delete(listFields);
      });
    },
    editedFields: computed(() => [...editedFieldLists].flatMap((listFields) => listFields())),
    finishSaving,
    registerControls(fields, focus) {
      const own = fields.map((field) => [toWorkItemFieldKey(field), () => focus(field)] as const);
      for (const [key, focusField] of own) controls.set(key, focusField);
      onScopeDispose(() => {
        for (const [key, focusField] of own) {
          if (controls.get(key) === focusField) controls.delete(key);
        }
      });
    },
    findControls: (key) => (isEditable(key) ? controls.get(key) : undefined),
    registerSectionControls(name, focus) {
      sectionControls.set(name, focus);
      onScopeDispose(() => {
        if (sectionControls.get(name) === focus) sectionControls.delete(name);
      });
    },
    findSectionControls: (name) => sectionControls.get(name),
  };
}

/** What `item` holds in the fields that `edits` names. */
function readFields(item: WorkItem, edits: WorkItemEdits): WorkItemEdits {
  return keepFields(readWorkItemValues(item), (field) => field in edits);
}

function isAnswerFor(key: string, answer: AddressAnswer | undefined): answer is AddressAnswer {
  return key === answer?.address || key === answer?.item.key;
}
