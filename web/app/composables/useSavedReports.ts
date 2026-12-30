import type { components } from "~/generated/api";

type SavedReport = components["schemas"]["v1ReportSummary"];

interface SavedReports {
  reports: ComputedRef<readonly SavedReport[] | undefined>;
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
  save(body: components["schemas"]["AnalyticsServiceCreateReportBody"]): Promise<void>;
  remove(reportId: string): Promise<void>;
}

export function useSavedReports(workspaceId: string): SavedReports {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };
  const { answer, failure, reload } = useSharedAnswer(`workspace:${workspaceId}:reports`, () =>
    unwrap($api.GET("/api/v1/workspaces/{workspaceId}/reports", { params })),
  );
  return {
    reports: computed(() => answer.value?.reports),
    failure,
    reload,
    async save(body) {
      await unwrap($api.POST("/api/v1/workspaces/{workspaceId}/reports", { params, body }));
      await reload();
    },
    async remove(reportId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/reports/{reportId}", {
          params: { path: { workspaceId, reportId } },
        }),
      );
      await reload();
    },
  };
}
