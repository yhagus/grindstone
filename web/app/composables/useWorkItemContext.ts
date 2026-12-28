import type { components } from "~/generated/api";

/** What the page around a layout knows of its work items, and what the user does with them there. */
export interface WorkItemContext {
  workspace: ComputedRef<components["schemas"]["v1WorkspaceView"]>;
  /** Whether the keyboard is at the place, or its work item is open. */
  isSelected(placeKey: string): boolean;
  select(placeKey: string): void;
  /** Whether the user can choose it, to do something with several at once. */
  canChoose(item: WorkItem): boolean;
  isChosen(itemId: string): boolean;
  isFull: Readonly<Ref<boolean>>;
  setChosen(items: readonly WorkItem[], isChosen: boolean): void;
  /** Names and colors by ID, for the types and the priorities. */
  catalog: Readonly<Ref<ReadonlyMap<string, { name: string; color: string }>>>;
  /** The name of a standard or custom field. */
  nameProperty(key: string): string;
  /** The value of a property for reading, or `undefined` without one. */
  describeProperty(item: WorkItem, key: string): string | undefined;
  /** Whether to offer a change of the property. The API checks every change itself. */
  canEditProperty(item: WorkItem, key: string): boolean;
  /** The view that the page shows, for the settings of a layout. */
  view: Readonly<ViewState>;
  /** Changes the view for the user alone, until they save it. */
  editView(changes: Partial<ViewState>): void;
  /** Shows these properties, in this order. */
  arrangeProperties(keys: readonly string[]): void;
  /** Shows a newer state of a work item everywhere on the page. */
  replaceItem(item: WorkItem): void;
  /** Says that the work item that the user was at is no longer available, once its place is gone. */
  noticeGone(item: WorkItem): void;
  /** Takes out a work item that is gone for the user, and moves the focus to the next one. */
  leaveOutItem(itemId: string): void;
  /** By ID, once they are loaded, which happens only while labels are visible. */
  labels: Readonly<Ref<ReadonlyMap<string, FieldChoice>>>;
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
