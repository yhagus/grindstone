/**
 * The entries of a catalog and the requests that change them, for `<CatalogSection>` and the components
 * in it. `useWorkItemTypes()` is an example of one.
 */
export interface Catalog<Entry extends CatalogEntry, Content extends CatalogContent> {
  /** In their order. `undefined` until they are loaded. */
  entries: ComputedRef<Entry[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The entries stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the entries as a change left them. */
  show(current: Entry[]): Promise<void>;

  /** Asks the API without showing the answer. */
  load(): Promise<Entry[]>;
  create(content: Content): Promise<Entry>;
  /** Changes what `edits` holds. `original` is the state that the edit started from. */
  change(original: Entry, edits: Partial<Content>): Promise<Entry>;
  remove(id: string): Promise<void>;
  /** Absent when users cannot order the entries. `expectedIds` is the order that they started from. */
  arrange?(ids: string[], expectedIds: string[]): Promise<Entry[]>;

  /** What the form for a new entry starts with. */
  blank: Content;
  readContent(entry: Entry): Content;
  /** How many entries there can be. */
  most: number;
  /** Which default icon the entries have. Absent when they have no icons. */
  iconKind?: IconKind;
  /** Puts an edit on top of another state, where that takes more than one field at a time. */
  rebase?: Rebase<Content>;
  /** The codes with which the API refuses a change. `nameTaken` is absent where names can repeat. */
  refusals: { changed: ApiErrorCode; nameTaken?: ApiErrorCode; inUse?: ApiErrorCode };
}

/** The slot `fields` of `<CatalogSection>`, for a new entry as for an existing one. */
export interface CatalogSectionFieldsSlot<Content> extends CatalogFieldsSlot<Content> {
  isExisting: boolean;
}

/** What a form of a catalog gives to its slot `fields`. */
export interface CatalogFieldsSlot<Content> {
  content: Content;
  /** What is wrong with each field, by its name. */
  errors: Partial<Record<string, string>>;
  /** Why the API refused the form last, for the fields that only this catalog has. */
  refusal: unknown;
  /** What the API has now for each edited field that somebody else changed too. */
  stored?: Partial<Content>;
  change(edits: Partial<Content>): void;
}
