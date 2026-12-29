import type { components } from "~/generated/api";

interface RecurringWorkItemRequests {
  /** Those of the list, or without one of every list where the user manages them, by name. */
  loadAll(listId?: string): Promise<RecurringWorkItem[]>;
  load(scheduleId: string): Promise<RecurringWorkItem>;
  /** The next dates of a schedule that is not saved. It fails as saving it would. */
  preview(
    request: RecurrencePreviewRequest,
  ): Promise<components["schemas"]["v1RecurringWorkItemPreview"]>;
  create(schedule: NewRecurringWorkItem): Promise<RecurringWorkItem>;
  /** Changes the state of `known`, and is refused when somebody else changed that. So are the two below. */
  change(known: RecurringWorkItem, edits: RecurringWorkItemChange): Promise<RecurringWorkItem>;
  pause(known: RecurringWorkItem): Promise<RecurringWorkItem>;
  resume(known: RecurringWorkItem): Promise<RecurringWorkItem>;
  remove(scheduleId: string): Promise<void>;
  /** What became of the dates of the schedule, the latest first. */
  loadOccurrences(
    scheduleId: string,
    query: { limit: number; cursor?: string },
  ): Promise<OccurrencePage>;
  /** Tries a failed date again. The answer can be another failure. */
  retryOccurrence(scheduleId: string, occurrenceId: string): Promise<RecurringWorkItemOccurrence>;
}

/** The requests about the schedules of a workspace. */
export function useRecurringWorkItemRequests(workspaceId: string): RecurringWorkItemRequests {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };
  const path = "/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}";
  const toParams = (scheduleId: string) => ({ path: { workspaceId, scheduleId } });

  return {
    loadAll: (listId) =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/recurring-work-items", {
          params: { ...params, query: { listId } },
        }),
      ),
    load: (scheduleId) => unwrap($api.GET(path, { params: toParams(scheduleId) })),
    preview: (body) =>
      unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/recurring-work-items/preview", {
          params,
          body,
        }),
      ),
    create: (body) =>
      unwrap($api.POST("/api/v1/workspaces/{workspaceId}/recurring-work-items", { params, body })),
    change: ({ id, updatedAt }, edits) =>
      unwrap($api.PATCH(path, { params: toParams(id), body: { ...edits, updatedAt } })),
    pause: ({ id, updatedAt }) =>
      unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}/pause", {
          params: toParams(id),
          body: { updatedAt },
        }),
      ),
    resume: ({ id, updatedAt }) =>
      unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}/resume", {
          params: toParams(id),
          body: { updatedAt },
        }),
      ),
    async remove(scheduleId) {
      await unwrap($api.DELETE(path, { params: toParams(scheduleId) }));
    },
    loadOccurrences: (scheduleId, query) =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}/occurrences", {
          params: { ...toParams(scheduleId), query },
        }),
      ),
    retryOccurrence: (scheduleId, occurrenceId) =>
      unwrap(
        $api.POST(
          "/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}/occurrences/{occurrenceId}/retry",
          { params: { path: { workspaceId, scheduleId, occurrenceId } } },
        ),
      ),
  };
}
