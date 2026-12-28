/** The work items that a task is about, and what the page around them has to do for it. */
interface TaskSource {
  /** Those with which the user may do it, in their current state. */
  readItems: () => readonly WorkItem[];
  /** Saves what somebody is still editing in a work item that can be among them. */
  finishSaving: () => Promise<void>;
  /** Whether input is left that the task would take away. */
  hasUnsavedInput: () => boolean;
  /** Sends a request in turn with other changes. */
  send: <Result>(request: () => Promise<Result>) => Promise<Result>;
  /** Loads the work items again, because the ones here are outdated. */
  refresh: () => Promise<void>;
  /** Hears of what happened, also when the caller is gone by then. */
  finish: (outcome: TaskOutcome) => void;
}

export interface WorkItemTaskRun {
  isRunning: Readonly<Ref<boolean>>;
  /** How many of the work items had their turn, while it runs. */
  handledCount: Readonly<Ref<number>>;
  /** What the last run could not do. */
  failures: Readonly<ShallowRef<readonly TaskFailure[]>>;
  forgetFailures(): void;
  /** Returns whether nothing is left to do. Never throws. */
  run(): Promise<boolean>;
}

/**
 * Archives work items, brings them back or moves them to the Trash. The API has one request for each of them,
 * so some can fail while the others succeed.
 */
export function useWorkItemTask(
  workspaceId: string,
  task: WorkItemTask,
  source: TaskSource,
): WorkItemTaskRun {
  const { $api } = useNuxtApp();
  const isRunning = ref(false);
  const handledCount = ref(0);
  const failures = shallowRef<readonly TaskFailure[]>([]);

  function readCurrent(item: WorkItem): WorkItem {
    return source.readItems().find(({ id }) => id === item.id) ?? item;
  }

  async function request({ id, updatedAt }: WorkItem): Promise<void> {
    const params = { path: { workspaceId, itemId: id } };
    const itemPath = "/api/v1/workspaces/{workspaceId}/work-items/{itemId}";
    if (task === "trash") await unwrap($api.DELETE(itemPath, { params }));
    else await unwrap($api.POST(`${itemPath}/${task}`, { params, body: { updatedAt } }));
  }

  /** Whether the work item is like that already, usually because it went along with its parent. */
  async function isDoneAnyway({ id }: WorkItem, refusal: unknown): Promise<boolean> {
    const isOutdated =
      isRefusal(refusal, "WORK_ITEM_CHANGED") || isRefusal(refusal, "WORK_ITEM_ARCHIVED");
    if (task === "trash" || !isOutdated) return false;
    const params = { path: { workspaceId, itemId: id } };
    try {
      const current = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}", { params }),
      );
      return !isTaskOpen(task, current);
    } catch {
      return false;
    }
  }

  async function runFor(
    items: readonly WorkItem[],
  ): Promise<TaskOutcome & { failed: TaskFailure[] }> {
    const done: WorkItem[] = [];
    const gone: WorkItem[] = [];
    const failed: TaskFailure[] = [];
    /** Why no further request makes sense, such as a lost connection. */
    let obstacle: unknown;

    for (const item of orderParentsFirst(items)) {
      if (obstacle !== undefined) {
        failed.push({ item, error: obstacle });
        continue;
      }
      try {
        await source.send(async () => {
          // The caller hands on what a change before this one left only now.
          await nextTick();
          await request(readCurrent(item));
        });
        done.push(item);
      } catch (error) {
        const wentAlong = done.some(({ id }) => id === item.parent?.id);
        if (task === "trash" && isRefusal(error, "NOT_FOUND")) (wentAlong ? done : gone).push(item);
        else if (await isDoneAnyway(item, error)) done.push(item);
        else failed.push({ item, error });
        if (!isVerdict(error)) obstacle = error;
      }
      handledCount.value += 1;
    }
    return { task, done, gone, failed };
  }

  return {
    isRunning: readonly(isRunning),
    handledCount: readonly(handledCount),
    failures: shallowReadonly(failures),
    forgetFailures() {
      failures.value = [];
    },
    async run() {
      if (isRunning.value) return false;
      isRunning.value = true;
      handledCount.value = 0;
      failures.value = [];
      try {
        await source.finishSaving();
        await nextTick();
        if (source.hasUnsavedInput()) return false;
        const { failed, ...outcome } = await runFor(source.readItems());
        failures.value = failed;
        if (outcome.done.length + outcome.gone.length > 0) source.finish(outcome);
        if (failed.length > 0) await source.refresh();
        return failed.length === 0;
      } finally {
        isRunning.value = false;
      }
    },
  };
}
