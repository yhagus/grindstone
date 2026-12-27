/** What a list gets from its project for a field: the settings there, no field at all, or nobody knows. */
export type InheritedField = FormField | "unused" | "unknown";

/** Why the API refused a field: it is gone or hidden, or its default does not fit. */
export type FieldRejection = "field" | "default";

/** A field that the editor of a project or list shows. */
export interface FieldRow {
  field: CustomField;
  activation: FieldActivation;
  inherited: InheritedField;
  /** What is stored now, when somebody else changed it during the edit. */
  stored?: FieldActivation;
}

interface FieldActivationOptions {
  workspaceId: string;
  place: FieldPlace;
  readConfiguration: () => FieldConfiguration;
  /** Every custom field of the workspace. */
  readDefinitions: () => readonly CustomField[];
  /** What counts in the project of a list. `undefined` when the user cannot open the project. */
  readProjectConfiguration?: () => FieldConfiguration | undefined;
}

interface FieldActivations {
  /** The fields that the place has or decides about, in their order, with those the user added last. */
  rows: ComputedRef<FieldRow[]>;
  /** The other fields of the workspace, by name. */
  addable: ComputedRef<CustomField[]>;
  add(fieldId: string): void;
  /** Starts from the stored settings of the place, else from those of the project. */
  decide(fieldId: string, decision: FieldDecision): void;
  /** Changes the settings of a field that the place decides to have. */
  change(fieldId: string, settings: Partial<Omit<FieldActivation, "decision">>): void;
  /** What a new work item gets once the edit is saved. */
  formFields: ComputedRef<FormField[]>;
  isEdited: ComputedRef<boolean>;
  /** Whether the last edit is saved and the user has not changed it since. */
  isSaved: ComputedRef<boolean>;
  isContested: ComputedRef<boolean>;
  save(): Promise<void>;
  /** What the API said about single fields when it refused the last edit, by their ID. */
  readRejections(error: unknown): ReadonlyMap<string, FieldRejection>;
  discard(): void;
}

/**
 * Edits what a project or list decides about custom fields. Nothing is sent before `save()`. When the
 * configuration changes meanwhile, the edit moves on top of it, field by field.
 */
export function useFieldActivations({
  workspaceId,
  place,
  readConfiguration,
  readDefinitions,
  readProjectConfiguration,
}: FieldActivationOptions): FieldActivations {
  const { load, show, replace } = useFieldConfiguration(workspaceId, place);
  const { reload: reloadDefinitions } = useCustomFields(workspaceId);

  /** Every field that the user knows, by its ID. */
  const fields = computed(() => {
    const configured = readConfiguration().fields.map(({ field }) => field);
    const known = new Map([...readDefinitions(), ...configured].map((field) => [field.id, field]));
    return new Map(sortByName([...known.values()]).map((field) => [field.id, field]));
  });
  const configuredById = computed(
    () => new Map(readConfiguration().fields.map((entry) => [entry.field.id, entry])),
  );

  const edit = useRebasedEdit((): Record<string, FieldActivation> => {
    const ids = [...fields.value.keys()];
    return Object.fromEntries(
      ids.map((id) => [id, readActivation(place.kind, configuredById.value.get(id))]),
    );
  });
  const { content, isEdited, contested } = edit;
  /** What the user added since the last save. It stays in sight when they decide otherwise. */
  const addedIds = shallowRef<readonly string[]>([]);
  const wasSaved = ref(false);
  /** The fields of the last request, in its order, which a refusal refers to. */
  const sentIds = shallowRef<readonly string[]>([]);

  const rowIds = computed(() => {
    const configured = readConfiguration()
      .fields.filter(({ source, isEnabled }) => isEnabled || source === "list")
      .map(({ field }) => field.id);
    const others = [...fields.value.keys()].filter(
      (id) => addedIds.value.includes(id) || readContent(id).decision !== "inherited",
    );
    return [...new Set([...configured, ...others])];
  });
  const rows = computed(() =>
    rowIds.value.flatMap((id) => {
      const field = fields.value.get(id);
      if (!field) return [];
      const stored = contested.value[id];
      return [{ field, activation: readContent(id), inherited: findInherited(id), stored }];
    }),
  );
  const addable = computed(() =>
    [...fields.value.values()].filter(({ id }) => !rowIds.value.includes(id)),
  );
  const formFields = computed(() => rows.value.flatMap((row) => toEffectiveField(row) ?? []));

  function readContent(fieldId: string): FieldActivation {
    return content.value[fieldId] ?? UNDECIDED_FIELD;
  }

  function findInherited(fieldId: string): InheritedField {
    if (place.kind === "project") return "unused";
    const here = configuredById.value.get(fieldId);
    // What the list decides itself hides what the project says.
    const isHidden = here?.source === "list";
    const ofProject = isHidden
      ? readProjectConfiguration?.()?.fields.find(({ field }) => field.id === fieldId)
      : here;
    if (isHidden && !readProjectConfiguration?.()) return "unknown";
    return ofProject?.isEnabled ? toFormField(ofProject) : "unused";
  }

  function replaceContent(fieldId: string, activation: FieldActivation): void {
    content.value = { ...content.value, [fieldId]: activation };
    wasSaved.value = false;
  }

  function decide(fieldId: string, decision: FieldDecision): void {
    replaceContent(
      fieldId,
      decision === "on" ? startActivation(fieldId) : { ...UNDECIDED_FIELD, decision },
    );
  }

  function startActivation(fieldId: string): FieldActivation {
    const stored = readActivation(place.kind, configuredById.value.get(fieldId));
    if (stored.decision === "on") return stored;
    const inherited = findInherited(fieldId);
    if (typeof inherited === "string") return { ...UNDECIDED_FIELD, decision: "on" };
    const { isRequired, defaultValue } = inherited;
    return { decision: "on", isRequired, defaultValue };
  }

  /** What the place itself decides, for the API. */
  function listDecided(): StoredActivation[] {
    return rows.value
      .filter(({ activation }) => activation.decision !== "inherited")
      .map(({ field, activation }) => ({
        fieldId: field.id,
        isEnabled: activation.decision === "on",
        isRequired: activation.isRequired,
        defaultValue: dropUnknownOptions(field, activation.defaultValue),
      }));
  }

  /** Ends once `readConfiguration` gives the state after that, also after a refusal. */
  async function send(): Promise<void> {
    const decided = listDecided();
    sentIds.value = decided.map(({ fieldId }) => fieldId);
    try {
      await show(await replace(readConfiguration().revision, decided));
    } catch (failure) {
      const isOutdated = isRefusal(failure, "FIELD_CONFIGURATION_CHANGED");
      // A field or one of its options may be gone.
      if (isOutdated || isRefusal(failure, "VALIDATION_FAILED")) {
        const [current] = await Promise.all([load(), reloadDefinitions()]);
        await show(current);
      }
      throw failure;
    } finally {
      await nextTick();
    }
  }

  return {
    rows,
    addable,
    add(fieldId) {
      addedIds.value = [...addedIds.value, fieldId];
      decide(fieldId, "on");
    },
    decide,
    change: (fieldId, settings) =>
      replaceContent(fieldId, { ...readContent(fieldId), ...settings }),
    formFields,
    isEdited,
    isSaved: computed(() => wasSaved.value && !isEdited.value),
    isContested: edit.isContested,
    async save() {
      if (!isEdited.value) return;
      await edit.save(send);
      wasSaved.value = true;
      if (!isEdited.value) addedIds.value = [];
    },
    readRejections: (error) => readRejections(error, sentIds.value),
    discard() {
      edit.discard();
      addedIds.value = [];
    },
  };
}

/** What a new work item gets for a field, or `undefined` when it does not have the field. */
function toEffectiveField({ field, activation, inherited }: FieldRow): FormField | undefined {
  const { decision, isRequired, defaultValue } = activation;
  if (decision === "off") return undefined;
  if (decision === "inherited") return typeof inherited === "string" ? undefined : inherited;
  return { field, isRequired, defaultValue: dropUnknownOptions(field, defaultValue) };
}

function readRejections(
  error: unknown,
  sentIds: readonly string[],
): ReadonlyMap<string, FieldRejection> {
  const rejections = new Map<string, FieldRejection>();
  for (const path of rejectedFields(error)) {
    const [, index, part] = /^fields\.(\d+)\.(\w+)/.exec(path) ?? [];
    const fieldId = sentIds[Number(index)];
    if (fieldId) rejections.set(fieldId, part === "defaultValue" ? "default" : "field");
  }
  return rejections;
}
