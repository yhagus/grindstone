import type { components } from "../generated/api";

export type ReportExportSource = { reportId: string } | { dashboardId: string; widgetId: string };
export type ReportSchedule = components["schemas"]["v1ReportScheduleView"];

export function hasReportSource(
  entry: Pick<ReportSchedule, "reportId" | "dashboardId" | "widgetId">,
  source: ReportExportSource,
): boolean {
  return "reportId" in source
    ? entry.reportId === source.reportId
    : entry.dashboardId === source.dashboardId && entry.widgetId === source.widgetId;
}
