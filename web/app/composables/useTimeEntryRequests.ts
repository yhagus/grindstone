import type { components } from "~/generated/api";

type TimeEntriesPage = components["schemas"]["v1ListTimeEntriesResponse"];

export interface TimeEntryCorrection {
  description?: string;
  intervals?: TimeSpan[];
}

export type TimerStep = "pause" | "resume";

/** One page of the entries of a work item, with what all of them add up to. */
export type TimeEntries = Omit<TimeEntriesPage, "items"> & { items: readonly TimeEntry[] };

interface TimeEntryRequests {
  list(itemId: string, query: { limit: number; cursor?: string }): Promise<TimeEntries>;
  /** The running and paused timers of the user in the workspace, the running one first. */
  listTimers(): Promise<OpenTimer[]>;
  create(itemId: string, description: string, intervals: TimeSpan[]): Promise<TimeEntry>;
  start(itemId: string, description: string): Promise<TimeEntry>;
  step(itemId: string, entry: TimeEntry, step: TimerStep): Promise<TimeEntry>;
  /** Records the time of a timer. Repeating this adds nothing. */
  stop(itemId: string, entry: TimeEntry, description?: string): Promise<TimeEntry>;
  correct(itemId: string, entry: TimeEntry, correction: TimeEntryCorrection): Promise<TimeEntry>;
  remove(itemId: string, entry: TimeEntry): Promise<void>;
}

/** The requests about time on work items. `useOpenTimers()` and `useWorkItemTime()` show what they change. */
export function useTimeEntryRequests(workspaceId: string): TimeEntryRequests {
  const { $api } = useNuxtApp();

  return {
    async list(itemId, query) {
      const page = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries", {
          params: { path: { workspaceId, itemId }, query },
        }),
      );
      return { ...page, items: page.items.map(noteReading) };
    },
    async listTimers() {
      const timers = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/timers", { params: { path: { workspaceId } } }),
      );
      return timers.map(({ item, entry }) => ({ item, entry: noteReading(entry) }));
    },
    create: async (itemId, description, intervals) =>
      noteReading(
        await unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries", {
            params: { path: { workspaceId, itemId } },
            body: { description, intervals },
          }),
        ),
      ),
    start: async (itemId, description) =>
      noteReading(
        await unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/timers", {
            params: { path: { workspaceId, itemId } },
            body: { description },
          }),
        ),
      ),
    async step(itemId, { id: entryId, updatedAt }, step) {
      const options = {
        params: { path: { workspaceId, itemId, entryId } },
        body: { updatedAt },
      };
      const path =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries/{entryId}" as const;
      return noteReading(
        await (step === "pause"
          ? unwrap($api.POST(`${path}/pause`, options))
          : unwrap($api.POST(`${path}/resume`, options))),
      );
    },
    stop: async (itemId, { id: entryId, updatedAt }, description) =>
      noteReading(
        await unwrap(
          $api.POST(
            "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries/{entryId}/stop",
            {
              params: { path: { workspaceId, itemId, entryId } },
              body: { updatedAt, description },
            },
          ),
        ),
      ),
    correct: async (itemId, { id: entryId, updatedAt }, correction) =>
      noteReading(
        await unwrap(
          $api.PATCH(
            "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries/{entryId}",
            {
              params: { path: { workspaceId, itemId, entryId } },
              body: { updatedAt, ...correction },
            },
          ),
        ),
      ),
    async remove(itemId, { id: entryId }) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries/{entryId}", {
          params: { path: { workspaceId, itemId, entryId } },
        }),
      );
    },
  };
}
