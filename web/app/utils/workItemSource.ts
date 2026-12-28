import type { WorkItem } from "./workItems";

/**
 * The work items that a move or a task is about, and what the page around them has to do for it. What can be
 * saved is saved first, and any input that is left blocks it, because it could be lost.
 */
export interface WorkItemSource<Outcome> {
  /** Those with which the user may do it, in their current state. */
  readItems: () => readonly WorkItem[];
  /** Saves what somebody is still editing in a work item that can be among them. */
  finishSaving: () => Promise<void>;
  /** Whether input is left after that, apart from the decisions about the change itself. */
  hasUnsavedInput: () => boolean;
  /** Sends a request in turn with other changes. */
  send: <Result>(request: () => Promise<Result>) => Promise<Result>;
  /** Loads the work items again, because the ones here are outdated. */
  refresh: () => Promise<void>;
  /** Hears of what happened, also when the caller is gone by then. */
  finish: (outcome: Outcome) => void;
}
