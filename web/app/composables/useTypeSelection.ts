/** Whether a project offers every type of the workspace or only the selected ones. */
export type TypeOffer = "every" | "selected";

export interface TypeSelection {
  offer: WritableComputedRef<TypeOffer>;
  /** Whether the type is selected, which counts only while the offer is `selected`. */
  isSelected(typeId: string): boolean;
  setSelected(typeId: string, isSelected: boolean): void;
  /** What the project offers once the edit is saved. */
  offeredTypes: ComputedRef<WorkItemType[]>;
  isEdited: ComputedRef<boolean>;
  /** Whether the last edit is saved and the user has not changed it since. */
  isSaved: ComputedRef<boolean>;
  /** Whether somebody else changed the same part of the selection. */
  isContested: ComputedRef<boolean>;
  /** Whether nothing is selected, which no project can have. */
  isEmpty: ComputedRef<boolean>;
  save(): Promise<void>;
  discard(): void;
}

/** Selects the types that a project offers. Nothing is sent before `save()`. */
export function useTypeSelection(
  workspaceId: string,
  projectId: string,
  readSettings: () => ProjectWorkItemSettings,
): TypeSelection {
  const { load, show, selectTypes } = useProjectWorkItemSettings(workspaceId, projectId);
  const edit = useRebasedEdit(() => readSelection(readSettings()));
  const { content, edits, contested } = edit;
  const wasSaved = ref(false);

  const offer = computed({
    get: (): TypeOffer => (content.value.offer === "selected" ? "selected" : "every"),
    set: (chosen) => change("offer", chosen),
  });
  // What is selected says nothing while the project offers every type.
  const isEdited = computed(
    () => "offer" in edits.value || (offer.value === "selected" && edit.isEdited.value),
  );
  const offeredTypes = computed(() =>
    readSettings().types.filter(({ id }) => offer.value === "every" || isSelected(id)),
  );
  const isEmpty = computed(() => offer.value === "selected" && offeredTypes.value.length === 0);

  function change(field: string, value: string): void {
    content.value = { ...content.value, [field]: value };
    wasSaved.value = false;
  }

  function isSelected(typeId: string): boolean {
    return content.value[typeId] === "selected";
  }

  /** Ends once `readSettings` gives the state after that, also after a refusal. */
  async function send(): Promise<void> {
    const typeIds = offer.value === "selected" ? offeredTypes.value.map(({ id }) => id) : undefined;
    try {
      await show(await selectTypes(readSettings().updatedAt, typeIds));
    } catch (failure) {
      if (isRefusal(failure, "PROJECT_CHANGED") || isTypeGone(failure)) await show(await load());
      throw failure;
    } finally {
      await nextTick();
    }
  }

  return {
    offer,
    isSelected,
    setSelected: (typeId, selected) => change(typeId, selected ? "selected" : "left out"),
    offeredTypes,
    isEdited,
    isSaved: computed(() => wasSaved.value && !isEdited.value),
    isContested: computed(() => isEdited.value && Object.keys(contested.value).length > 0),
    isEmpty,
    async save() {
      if (!isEdited.value || isEmpty.value) return;
      await edit.save(send);
      wasSaved.value = true;
    },
    discard: edit.discard,
  };
}

/** Whether the API refused a selection because it names a type that was deleted. */
export function isTypeGone(error: unknown): boolean {
  return rejectedFields(error).some((field) => field.startsWith("typeIds"));
}

/** The offer and each type by its ID, so that `useRebasedEdit()` keeps the edits of two people apart. */
function readSelection({ restricted, types }: ProjectWorkItemSettings): Record<string, string> {
  const selected = types.map(({ id, isAvailable }) => [id, isAvailable ? "selected" : "left out"]);
  return { ...Object.fromEntries(selected), offer: restricted ? "selected" : "every" };
}
