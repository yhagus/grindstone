/** Something that happened to what the form started with, which the user has to know. */
export type CreationNotice =
  | "draft-used"
  | "draft-gone"
  | "draft-changed"
  | "template-gone"
  | "template-left";

/** Each time something happens, it is another object, also when that happened before. */
interface HappenedNotice {
  kind: CreationNotice;
}

/** What became of the last form. A work item that the user may not view has no key. */
export type CreationOutcome = { kind: "created"; key: string | undefined } | { kind: "saved" };

/** A new work item before it exists. Each change makes another object of it. */
export interface CreationSession {
  /** Differs between two forms, also of the same list. */
  round: number;
  /** Empty until the user chooses one. The list can be gone. */
  listId: string;
  /** The template that the user chose. Empty for none. */
  templateId: string;
  /** The saved state of the draft that this ends or changes. */
  draft?: WorkItemDraft;
  start?: FormStart;
  /** What the place of the button decided. */
  given: Partial<NewWorkItem>;
  /** What the user entered on top of all that. */
  entered: Partial<NewWorkItem>;
  notice?: HappenedNotice;
}

/** A draft on its way into the form, or why it did not get there. */
interface OpeningDraft {
  draftId: string;
  failure?: unknown;
}

export interface WorkItemCreationSession {
  session: Readonly<ShallowRef<CreationSession | undefined>>;
  openingDraft: Readonly<ShallowRef<OpeningDraft | undefined>>;
  /** Whether the form is in use, also while another dialog covers it. */
  isActive: ComputedRef<boolean>;
  hasInput: ComputedRef<boolean>;
  /** Whether there is something that the draft does not have yet. */
  canSaveDraft: ComputedRef<boolean>;
  /** Whether the creation is on its way, possibly from a form that is gone. */
  isCreating: Readonly<Ref<boolean>>;
  /** Whether another form follows each new work item. */
  createsAnother: Ref<boolean>;
  outcome: ShallowRef<CreationOutcome | undefined>;
  lists: ComputedRef<readonly ReachedNode[]>;
  /** The chosen list, as long as the user may create work items there. */
  list: ComputedRef<ReachedNode | undefined>;

  begin(request: CreationRequest): Promise<void>;
  /** Forgets everything that the user entered. */
  end(): void;
  enter(entered: Partial<NewWorkItem>): void;
  chooseList(listId: string, templates: readonly WorkItemTemplate[]): void;
  /** The fields for which the user entered something and `template` has another value. */
  listContestedFields(template: WorkItemTemplate): (keyof NewWorkItem)[];
  /**
   * Fills the form in with `template`, or with none. What the template says nothing about stays. Where it has
   * a value, that takes the place of the input, unless `keepsInput`.
   */
  chooseTemplate(template: WorkItemTemplate | undefined, keepsInput?: boolean): void;
  /** The form lost its draft or template. The values stay, as input of the user. */
  loseStart(): void;
  /** Sends the creation. Pass it to `<WorkItemForm>`. */
  send<Result>(request: () => Promise<Result>): Promise<Result>;
  /** Goes on after the creation that `send` sent. */
  finish(item: WorkItem, templates: readonly WorkItemTemplate[]): void;
  isSavingDraft: Readonly<Ref<boolean>>;
  /** Saves the input as a draft and ends. After a refusal, all of it stays. */
  saveDraft(): Promise<void>;
}

/**
 * Holds what the user enters for a new work item, outside the form, which each list has its own of and
 * which is gone while another dialog is open. Nothing here ends without `end()`, `finish()` or a saved
 * draft.
 */
export function useWorkItemCreationSession(workspaceId: string): WorkItemCreationSession {
  const { $api } = useNuxtApp();
  const { tree } = useWorkspaceTree();
  const openEntry = useOpenTreeEntry();
  const createdItem = useCreatedWorkItem();

  const session = shallowRef<CreationSession>();
  const openingDraft = shallowRef<OpeningDraft>();
  const outcome = shallowRef<CreationOutcome>();
  const createsAnother = ref(false);
  const isCreating = ref(false);
  const isSavingDraft = ref(false);
  let savingDraft: Promise<void> | undefined;
  let lastRound = 0;
  let sentSession: CreationSession | undefined;

  const lists = computed(() => (tree.value ? listEveryCreatableList(tree.value) : []));
  const list = computed(() => lists.value.find(({ id }) => id === session.value?.listId));
  const hasInput = computed(() => Object.keys(session.value?.entered ?? {}).length > 0);

  function start(content: Omit<CreationSession, "round" | "entered">): void {
    session.value = { ...content, entered: {}, round: ++lastRound };
  }

  function update(changes: Partial<CreationSession>): void {
    if (session.value) session.value = { ...session.value, ...changes };
  }

  function end(): void {
    session.value = undefined;
    openingDraft.value = undefined;
  }

  /** All values of the form, whether the chosen list can take them or not. */
  function collectValues(
    current: Pick<CreationSession, "start" | "given" | "entered">,
  ): Partial<NewWorkItem> {
    return {
      ...readSavedValues(current.start?.values ?? {}),
      ...current.given,
      ...current.entered,
    };
  }

  /** What the user entered, also before they saved it as a draft. */
  function collectInput(current: CreationSession): Partial<NewWorkItem> {
    return current.start?.kind === "draft" ? collectValues(current) : current.entered;
  }

  function loadDraft(draftId: string): Promise<WorkItemDraft> {
    const params = { path: { workspaceId, draftId } };
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/work-item-drafts/{draftId}", { params }),
    );
  }

  async function openDraft(draftId: string): Promise<void> {
    const opening: OpeningDraft = { draftId };
    openingDraft.value = opening;
    try {
      const draft = await loadDraft(draftId);
      // The user closed the dialog meanwhile.
      if (openingDraft.value !== opening) return;
      const { listId, templateId } = draft;
      start({ listId, templateId, draft, start: toFormStart("draft", draft), given: {} });
      openingDraft.value = undefined;
    } catch (failure) {
      if (openingDraft.value === opening) openingDraft.value = { draftId, failure };
      if (isRefusal(failure, "NOT_FOUND")) await reloadWorkItemDrafts(workspaceId);
    }
  }

  function detachStart(notice: CreationNotice): void {
    if (!session.value) return;
    const isDraft = session.value.start?.kind === "draft";
    update({
      entered: collectValues(session.value),
      start: undefined,
      templateId: isDraft ? session.value.templateId : "",
      notice: { kind: notice },
    });
  }

  function loseDraft(notice: "draft-used" | "draft-gone"): void {
    if (session.value?.start?.kind === "draft") detachStart(notice);
    update({ draft: undefined, notice: { kind: notice } });
    void reloadWorkItemDrafts(workspaceId);
  }

  /** Puts the input on top of the draft as another tab saved it. */
  async function followDraft(draftId: string): Promise<void> {
    try {
      const draft = await loadDraft(draftId);
      const isStart = session.value?.start?.kind === "draft";
      update({
        draft,
        start: isStart ? toFormStart("draft", draft) : session.value?.start,
        notice: { kind: "draft-changed" },
      });
    } catch (failure) {
      // Without an answer, the next attempt to save finds out.
      if (isRefusal(failure, "NOT_FOUND")) loseDraft("draft-gone");
    }
  }

  function storeDraft(current: CreationSession): Promise<WorkItemDraft> {
    const { listId, templateId, draft, start: from } = current;
    const values = {
      ...toSavedValues(collectValues(current)),
      // The form cannot change the parent that another client saved.
      parentId: from?.kind === "draft" ? from.values.parentId : undefined,
    };
    const body = { listId, templateId, values };
    if (!draft) {
      const params = { path: { workspaceId } };
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/work-item-drafts", { params, body }),
      );
    }
    const params = { path: { workspaceId, draftId: draft.id } };
    return unwrap(
      $api.PATCH("/api/v1/workspaces/{workspaceId}/work-item-drafts/{draftId}", {
        params,
        body: { ...body, updatedAt: draft.updatedAt },
      }),
    );
  }

  async function saveAsDraft(current: CreationSession): Promise<void> {
    const { draft, round } = current;
    try {
      const saved = await storeDraft(current);
      void reloadWorkItemDrafts(workspaceId);
      if (session.value === current) {
        outcome.value = { kind: "saved" };
        end();
      } else if (session.value?.round === round) {
        // The user typed on while the request was on its way.
        const isStart = session.value.start?.kind === "draft";
        update({
          draft: saved,
          start: isStart ? toFormStart("draft", saved) : session.value.start,
        });
      }
    } catch (refusal) {
      if (draft && isRefusal(refusal, "WORK_ITEM_DRAFT_CHANGED")) await followDraft(draft.id);
      if (draft && isRefusal(refusal, "NOT_FOUND")) loseDraft("draft-gone");
      throw refusal;
    }
  }

  return {
    session: shallowReadonly(session),
    openingDraft: shallowReadonly(openingDraft),
    isActive: computed(() => session.value !== undefined || openingDraft.value !== undefined),
    hasInput,
    canSaveDraft: computed(() => {
      const { draft, listId, templateId } = session.value ?? {};
      const isDraftOutdated =
        draft !== undefined && (draft.listId !== listId || draft.templateId !== templateId);
      return !isCreating.value && (hasInput.value || isDraftOutdated);
    }),
    isCreating: readonly(isCreating),
    isSavingDraft: readonly(isSavingDraft),
    createsAnother,
    outcome,
    lists,
    list,

    async begin({ listId, values = {}, draftId }) {
      if (hasInput.value) return;
      end();
      outcome.value = undefined;
      createsAnother.value = false;
      if (draftId) return openDraft(draftId);
      const offered = tree.value && findListToOffer(tree.value, openEntry.value);
      start({ listId: listId ?? offered?.id ?? "", templateId: "", given: values });
    },
    end,
    enter(entered) {
      update({ entered });
    },
    chooseList(listId, templates) {
      if (!session.value) return;
      const { templateId } = session.value;
      const projectId = lists.value.find(({ id }) => id === listId)?.projectId;
      const template = templates.find(({ id }) => id === templateId);
      const isLeft = Boolean(template?.projectId) && template?.projectId !== projectId;
      if (isLeft && session.value.start?.kind === "template") detachStart("template-left");
      else update({ notice: undefined });
      update({ listId, templateId: isLeft ? "" : templateId });
    },
    listContestedFields(template) {
      if (!session.value) return [];
      const input = collectInput(session.value);
      const offered = readSavedValues(template.values);
      const contested = keepFields(
        input,
        (field) => field in offered && !isSame(input[field], offered[field]),
      );
      return listFields(contested);
    },
    chooseTemplate(template, keepsInput = false) {
      if (!session.value) return;
      if (!template && session.value.start?.kind === "draft") {
        // The values are those of the draft, and no longer of the template.
        return update({ templateId: "", notice: undefined });
      }
      const input = collectInput(session.value);
      const offered = readSavedValues(template?.values ?? {});
      const kept = keepsInput ? input : keepFields(input, (field) => !(field in offered));
      update({
        entered: matchPrimaryAssignee(offered, kept),
        templateId: template?.id ?? "",
        start: template && toFormStart("template", template),
        notice: undefined,
      });
    },
    loseStart() {
      if (session.value?.start?.kind === "draft") loseDraft("draft-gone");
      else detachStart("template-gone");
    },
    async send(request) {
      sentSession = session.value;
      isCreating.value = true;
      try {
        return await request();
      } catch (refusal) {
        if (isRefusal(refusal, "WORK_ITEM_DRAFT_USED")) loseDraft("draft-used");
        throw refusal;
      } finally {
        isCreating.value = false;
      }
    },
    finish({ key }, templates) {
      if (!sentSession) return;
      const { round, listId, templateId, draft, given } = sentSession;
      sentSession = undefined;
      rememberLastList(workspaceId, listId);
      const projectId = tree.value?.find(listId)?.projectId;
      if (projectId) createdItem.value = { listId, projectId };
      if (draft) void reloadWorkItemDrafts(workspaceId);

      outcome.value = { kind: "created", key };
      // The user gave this form up while the request was on its way.
      if (session.value?.round !== round) return;
      if (!createsAnother.value) return end();
      const template = templates.find(({ id }) => id === templateId);
      start({
        listId,
        templateId: template?.id ?? "",
        start: template && toFormStart("template", template),
        given,
      });
    },
    async saveDraft() {
      if (!session.value || isCreating.value) return;
      isSavingDraft.value = true;
      // Whoever asks again meanwhile learns how the first attempt ends.
      savingDraft ??= saveAsDraft(session.value).finally(() => {
        savingDraft = undefined;
        isSavingDraft.value = false;
      });
      await savingDraft;
    },
  };
}
