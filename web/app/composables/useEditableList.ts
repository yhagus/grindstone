interface EditableListOptions<Entry> {
  /** The most entries that the API takes. */
  most: number;
  start: () => Entry;
  /** Changes whenever the API refuses the entries, or accepts them. */
  readRefusal: () => unknown;
  /** Holds the fields of the entries. */
  frame: Readonly<Ref<HTMLElement | null>>;
  /** The name of the text field with which each entry begins. */
  firstField: string;
}

interface EditableList<Entry> {
  isFull: ComputedRef<boolean>;
  /** Adds an entry at the end and leads to its first field. */
  add(): Promise<void>;
  change(id: string, edits: Partial<Entry>): void;
  remove(id: string): void;
  move(id: string, step: -1 | 1): void;
  /** The place of the entry when the API answered, because the user can arrange them since. -1 for a new one. */
  findRefusedPlace(id: string): number;
}

/** Edits the entries of a list inside a form, such as the values of a scale. */
export function useEditableList<Entry extends { id: string }>(
  entries: Ref<readonly Entry[]>,
  { most, start, readRefusal, frame, firstField }: EditableListOptions<Entry>,
): EditableList<Entry> {
  const isFull = computed(() => entries.value.length >= most);

  const refusedIds = shallowRef<string[]>([]);
  watch(
    readRefusal,
    () => {
      refusedIds.value = entries.value.map(({ id }) => id);
    },
    // Before the errors show, and with the entries that were sent.
    { immediate: true, flush: "sync" },
  );

  return {
    isFull,
    async add() {
      if (isFull.value) return;
      entries.value = [...entries.value, start()];
      await nextTick();
      const fields = frame.value?.querySelectorAll<HTMLInputElement>(`input[name='${firstField}']`);
      fields?.item(fields.length - 1).focus();
    },
    change(id, edits) {
      entries.value = entries.value.map((entry) =>
        entry.id === id ? { ...entry, ...edits } : entry,
      );
    },
    remove(id) {
      entries.value = entries.value.filter((entry) => entry.id !== id);
    },
    move(id, step) {
      const arranged = [...entries.value];
      const from = arranged.findIndex((entry) => entry.id === id);
      const moved = arranged.splice(from, 1);
      arranged.splice(from + step, 0, ...moved);
      entries.value = arranged;
    },
    findRefusedPlace: (id) => refusedIds.value.indexOf(id),
  };
}
