import { useTimeoutFn } from "@vueuse/core";

interface TimesheetExports {
  /** Those of the user that did not expire, the newest first. `undefined` until they are loaded. */
  exports: Readonly<ShallowRef<readonly TimesheetExport[] | undefined>>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  reload(): Promise<unknown>;
  /** Asks for a file, which a worker then generates. */
  create(request: TimesheetExportRequest): Promise<void>;
  /** Lets the browser save the file, through a link that is made for this one time. */
  download(exportId: string): Promise<void>;
}

/** A file is usually there soon. After that, the pauses between two questions double. */
const FIRST_PAUSE_MS = 2000;
const LONGEST_PAUSE_MS = 15_000;

/**
 * The timesheets that the user asked for as files. No live message tells that a file is there, so the list is read
 * again and again while one is on its way, but never in a tab that nobody sees.
 */
export function useTimesheetExports(workspaceId: string): TimesheetExports {
  const { $api } = useNuxtApp();
  const path = { workspaceId };

  const {
    state: exports,
    failure,
    load,
    change,
  } = usePagedReading<readonly TimesheetExport[]>({
    read(_shown, noteRequests) {
      noteRequests(1);
      return unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/timesheet-exports", { params: { path } }),
      );
    },
  });
  // In a hidden tab it waits for the return, and with it the next pause.
  const reading = createLiveReading(load, () => 1);
  onScopeDispose(onTabReturn(reading.request));

  let pauses = 0;
  const { start: waitForFile } = useTimeoutFn(
    () => reading.request(),
    () => Math.min(FIRST_PAUSE_MS * 2 ** pauses, LONGEST_PAUSE_MS),
    { immediate: false },
  );
  watch(exports, (shown) => {
    if (!shown?.some(({ state }) => state === "pending")) return;
    waitForFile();
    pauses += 1;
  });
  void load();

  return {
    exports,
    failure,
    reload: () => load(),
    async create(request) {
      const created = await unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/timesheet-exports", {
          params: { path },
          body: { ...request, timeZone: readDeviceTimeZone() },
        }),
      );
      pauses = 0;
      if (exports.value) change((shown) => [created, ...shown]);
      else void load();
    },
    async download(exportId) {
      const { url } = await unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/timesheet-exports/{exportId}/download-link", {
          params: { path: { workspaceId, exportId } },
        }),
      );
      startDownload(url);
    },
  };
}
