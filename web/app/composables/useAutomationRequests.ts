import type { components } from "~/generated/api";

type NewRule = components["schemas"]["AutomationServiceCreateAutomationRuleBody"];
type RuleDraft = components["schemas"]["AutomationServicePreviewAutomationRuleBody"];
type RuleEdits = Omit<
  components["schemas"]["AutomationServiceUpdateAutomationRuleBody"],
  "updatedAt"
>;

interface AutomationRequests {
  /** The rules that apply in the place, from the workspace down. */
  loadRules(place: AutomationRulePlace): Promise<AutomationRule[]>;
  loadRule(ruleId: string): Promise<AutomationRule>;
  createRule(place: AutomationRulePlace, rule: NewRule): Promise<AutomationRule>;
  /** Fails with `AUTOMATION_RULE_CHANGED` when `rule` is no longer the current state. */
  changeRule(rule: AutomationRule, edits: RuleEdits): Promise<AutomationRule>;
  deleteRule(ruleId: string): Promise<void>;
  /** Keeps the rule away from a branch. Answers the rule as the branch finds it, like `includeBranch`. */
  excludeBranch(ruleId: string, branch: AutomationRulePlace): Promise<AutomationRule>;
  includeBranch(ruleId: string, branch: AutomationRulePlace): Promise<AutomationRule>;
  /** The work items that a rule which nobody saved would find. It changes nothing, like the two below. */
  previewDraft(place: AutomationRulePlace, draft: RuleDraft): Promise<AutomationMatches>;
  loadMatches(ruleId: string): Promise<AutomationMatches>;
  previewEvent(itemId: string, event: AutomationEvent): Promise<AutomationOutcome[]>;
  /** The runs of a rule, also of a deleted one, or those of all rules about a work item. The newest are first. */
  loadRuns(
    subject: AutomationRunSubject,
    query: { limit: number; cursor?: string },
  ): Promise<AutomationRunPage>;
  loadRun(runId: string): Promise<AutomationRunDetails>;
}

/** Reads, changes and previews the automation rules of a workspace. */
export function useAutomationRequests(workspaceId: string): AutomationRequests {
  const { $api } = useNuxtApp();
  const inWorkspace = { path: { workspaceId } };
  const atRule = (ruleId: string) => ({ path: { workspaceId, ruleId } });

  return {
    loadRules(place) {
      const params = { ...inWorkspace, query: toBranch(place) };
      return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/automation-rules", { params }));
    },
    loadRule(ruleId) {
      const params = atRule(ruleId);
      return unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}", { params }),
      );
    },
    createRule(place, rule) {
      const body = { ...rule, ...toBranch(place) };
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/automation-rules", {
          params: inWorkspace,
          body,
        }),
      );
    },
    changeRule({ id, updatedAt = "" }, edits) {
      const params = atRule(id);
      const body = { ...edits, updatedAt };
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}", { params, body }),
      );
    },
    async deleteRule(ruleId) {
      const params = atRule(ruleId);
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}", { params }),
      );
    },
    excludeBranch(ruleId, branch) {
      const params = atRule(ruleId);
      const path = "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/exclusions";
      return unwrap($api.PUT(path, { params, body: toBranch(branch) }));
    },
    includeBranch(ruleId, branch) {
      const params = { ...atRule(ruleId), query: toBranch(branch) };
      const path = "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/exclusions";
      return unwrap($api.DELETE(path, { params }));
    },
    previewDraft(place, draft) {
      const body = { ...draft, ...toBranch(place) };
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/automation-rules/preview", {
          params: inWorkspace,
          body,
        }),
      );
    },
    loadMatches(ruleId) {
      const params = atRule(ruleId);
      return unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/matches", { params }),
      );
    },
    previewEvent(itemId, event) {
      const params = { path: { workspaceId, itemId } };
      const path = "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/automation-preview";
      return unwrap($api.POST(path, { params, body: { event } }));
    },
    loadRuns({ kind, id }, query) {
      if (kind === "rule") {
        const params = { ...atRule(id), query };
        const path = "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/runs";
        return unwrap($api.GET(path, { params }));
      }
      const params = { path: { workspaceId, itemId: id }, query };
      const path = "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/automation-runs";
      return unwrap($api.GET(path, { params }));
    },
    loadRun(runId) {
      const params = { path: { workspaceId, runId } };
      return unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/automation-runs/{runId}", { params }),
      );
    },
  };
}
