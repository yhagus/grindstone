/** What the page around a layout knows of its work items, and what the user does with them there. */
export interface WorkItemContext {
  /** The one that the keyboard is at, or that is open. */
  isSelected(itemId: string): boolean;
  select(itemId: string): void;
  /** Whether the user can choose it, to do something with several at once. */
  canChoose(item: WorkItem): boolean;
  isChosen(itemId: string): boolean;
  isFull: Readonly<Ref<boolean>>;
  setChosen(items: readonly WorkItem[], isChosen: boolean): void;
  /** Names and colors by ID, for the types and the priorities. */
  catalog: Readonly<Ref<ReadonlyMap<string, { name: string; color: string }>>>;
  /** By ID, once they are loaded, which happens only while labels are visible. */
  labels: Readonly<Ref<ReadonlyMap<string, FieldChoice>>>;
  /** `undefined` for a list or project that the user cannot open. */
  findPlaceName(id: string): string | undefined;
  /** The statuses of that list in their order, also those without work items. */
  statuses: ComputedRef<readonly WorkflowStatus[]>;
}

const WORK_ITEM_CONTEXT: InjectionKey<WorkItemContext> = Symbol("work item context");

export function provideWorkItemContext(context: WorkItemContext): void {
  provide(WORK_ITEM_CONTEXT, context);
}

/** For the components of a layout, below `<WorkItemList>`. */
export function useWorkItemContext(): WorkItemContext {
  const context = inject(WORK_ITEM_CONTEXT);
  if (!context) throw new Error("There is no list of work items around this component.");
  return context;
}
