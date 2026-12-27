/** The statuses that the work items can move to after the choice of another workflow. */
type ReplacementOffer =
  /** No work item loses its status. */
  | { kind: "unneeded" }
  | { kind: "statuses"; statuses: readonly WorkflowStatus[] }
  /** The lists would end without a workflow. */
  | { kind: "none" }
  /** The list would follow its project, whose default the user may not see. */
  | { kind: "unknown" };

interface WorkflowSwitchPreview {
  impact: WorkflowImpact;
  offer: ReplacementOffer;
}

/** What a request to change the workflow says about the work items. */
export interface WorkflowSwitchFields {
  impactRevision?: string;
  statusReplacements?: StatusReplacement[];
}

interface WorkflowSwitchOptions {
  /** The chosen workflow, empty for none, or `undefined` while the saved one is chosen. */
  readChoice: () => string | undefined;
  /** The `updatedAt` of the project or list. The impact is loaded again when it changes. */
  readUpdatedAt: () => string;
  loadImpact: (workflowId: string) => Promise<WorkflowImpact>;
  /**
   * The workflow that counts once `workflowId` is chosen, empty for none, or `undefined` when the user may
   * not know it.
   */
  findNextWorkflowId: (workflowId: string) => Promise<string | undefined>;
  /** Loads the offered workflows again, because the chosen one turned out to be deleted. */
  reloadWorkflows: () => Promise<void>;
}

export interface WorkflowSwitch {
  /** `undefined` without an unsaved choice and until it is loaded. */
  preview: Readonly<ShallowRef<WorkflowSwitchPreview | undefined>>;
  failure: Readonly<ShallowRef<unknown>>;
  isLoading: Readonly<Ref<boolean>>;
  choices: Ref<ReplacementChoices>;
  /** Whether nothing is missing for the choice, or there is none to save. */
  canSave: ComputedRef<boolean>;
  reload(): Promise<void>;
  /**
   * Sends the choice with `request`, which adds the fields to its body. When the impact turns out to be
   * outdated, it is loaded again before this throws the refusal. The user then has to save once more.
   */
  send<Saved>(request: (fields: WorkflowSwitchFields) => Promise<Saved>): Promise<Saved>;
}

/**
 * What another workflow for a project or list touches, from the moment the user chooses it, and the
 * replacements for the statuses that go. `<WorkflowSwitchImpact>` shows it below the choice.
 */
export function useWorkflowSwitch(
  workspaceId: string,
  {
    readChoice,
    readUpdatedAt,
    loadImpact,
    findNextWorkflowId,
    reloadWorkflows,
  }: WorkflowSwitchOptions,
): WorkflowSwitch {
  const { loadWorkflow } = useWorkflowRequests(workspaceId);
  const choices = shallowRef<ReplacementChoices>({});

  const { preview, failure, isLoading, load, clear } = useImpactPreview(
    async (): Promise<WorkflowSwitchPreview> => {
      const workflowId = readChoice() ?? "";
      const impact = await withCurrentWorkflows(loadImpact(workflowId));
      const isOfferNeeded = listOccupiedStatuses(impact).length > 0;
      return { impact, offer: isOfferNeeded ? await findOffer(workflowId) : { kind: "unneeded" } };
    },
  );

  /** Passes on the answer or refusal of `request`, after a deleted workflow is no longer offered. */
  async function withCurrentWorkflows<Answer>(request: Promise<Answer>): Promise<Answer> {
    try {
      return await request;
    } catch (refusal) {
      if (rejectedFields(refusal).includes("workflowId")) await reloadWorkflows();
      throw refusal;
    }
  }

  async function findOffer(workflowId: string): Promise<ReplacementOffer> {
    const nextId = await findNextWorkflowId(workflowId);
    if (nextId === undefined) return { kind: "unknown" };
    if (nextId === "") return { kind: "none" };
    return { kind: "statuses", statuses: (await loadWorkflow(nextId)).statuses };
  }

  watch([readChoice, readUpdatedAt], ([choice], [formerChoice]) => {
    if (choice !== formerChoice) clear();
    if (choice === undefined) choices.value = {};
    else void load();
  });

  const canSave = computed(() => {
    if (readChoice() === undefined) return true;
    if (!preview.value || isLoading.value) return false;
    const { impact, offer } = preview.value;
    if (offer.kind === "unneeded") return true;
    return offer.kind === "statuses" && hasEveryReplacement(impact, offer.statuses, choices.value);
  });

  function readFields(): WorkflowSwitchFields {
    if (!preview.value) return {};
    const { impact, offer } = preview.value;
    const offered = offer.kind === "statuses" ? offer.statuses : [];
    return {
      impactRevision: impact.impactRevision,
      statusReplacements: listReplacements(impact, offered, choices.value),
    };
  }

  return {
    preview,
    failure,
    isLoading,
    choices,
    canSave,
    reload: load,
    async send(request) {
      try {
        return await withCurrentWorkflows(request(readFields()));
      } catch (refusal) {
        if (isImpactRefusal(refusal)) await load();
        throw refusal;
      }
    },
  };
}
