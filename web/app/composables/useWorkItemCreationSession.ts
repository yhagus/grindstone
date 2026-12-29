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
  /** The comment or passage that becomes the work item, if one does. */
  conversion?: ConversionRequest;
  /** The keys of the work items that came from the comment before. */
  formerKeys?: readonly string[];
  /**
   * Why the comment or passage cannot become a work item. "gone" is final, and nothing that it said is left here then.
   * "forbidden" is what the last attempt found, and the next one can succeed.
   */
  conversionRefusal?: ConversionRefusal;
}

/** A draft or comment on its way into the form, or why it did not get there. */
interface Opening {
  request: CreationRequest;
  failure?: unknown;
  conversionRefusal?: ConversionRefusal;
}

export interface WorkItemCreationSession {
  session: Readonly<ShallowRef<CreationSession | undefined>>;
  opening: Readonly<ShallowRef<Opening | undefined>>;
  /** Whether the form is in use, also while another dialog covers it. */
  isActive: ComputedRef<boolean>;
  hasInput: ComputedRef<boolean>;
  /** Whether there is something that the draft does not have yet. A draft cannot hold the link to a comment. */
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
  const { readSource } = useCommentConversion(workspaceId);

  const session = shallowRef<CreationSession>();
  const opening = shallowRef<Opening>();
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
    opening.value = undefined;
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
    const current: Opening = { request: { draftId } };
    opening.value = current;
    try {
      const draft = await loadDraft(draftId);
      // The user closed the dialog meanwhile.
      if (opening.value !== current) return;
      const { listId, templateId } = draft;
      start({ listId, templateId, draft, start: toFormStart("draft", draft), given: {} });
      opening.value = undefined;
    } catch (failure) {
      if (opening.value === current) opening.value = { ...current, failure };
      if (isRefusal(failure, "NOT_FOUND")) await reloadWorkItemDrafts(workspaceId);
    }
  }

  async function openSource(request: CreationRequest, source: ConversionSource): Promise<void> {
    const current: Opening = { request };
    opening.value = current;
    try {
      const changesBefore = sourceAccess.countChanges();
      const state = await readSource(source);
      if (opening.value !== current) return;
      if (sourceAccess.countChanges() !== changesBefore) return openSource(request, source);
      if ("refusal" in state) {
        opening.value = { ...current, conversionRefusal: state.refusal };
        return;
      }
      start({
        listId: request.listId ?? findOfferedListId(),
        templateId: "",
        given: { ...state.values, ...request.values },
        conversion: { source, conversionKey: createConversionKey() },
        formerKeys: state.formerKeys,
      });
      opening.value = undefined;
    } catch (failure) {
      if (opening.value === current) opening.value = { ...current, failure };
    }
  }

  function findOfferedListId(): string {
    const offered = tree.value && findListToOffer(tree.value, openEntry.value);
    return offered?.id ?? "";
  }

  const sourceAccess = useSourceAccess(workspaceId, {
    readSource: () =>
      session.value?.conversionRefusal === "gone"
        ? undefined
        : (session.value?.conversion?.source ?? opening.value?.request.source),
    async check() {
      try {
        if ((await findConversionRefusal()) === "gone") loseSource();
        return true;
      } catch (failure) {
        return isVerdict(failure);
      }
    },
    onLost: loseSource,
  });

  /** Takes away what the form has from the comment or passage. What the user made of it is their own. */
  function loseSource(): void {
    if (!session.value) return;
    const given = keepFields(
      session.value.given,
      (field) => field !== "title" && field !== "description",
    );
    update({ given, formerKeys: [], conversionRefusal: "gone" });
  }

  /** Why the comment or passage of the open form cannot become a work item now, if that is so. */
  async function findConversionRefusal(): Promise<ConversionRefusal | undefined> {
    const { conversion, round } = session.value ?? {};
    if (!conversion) return undefined;
    const state = await readSource(conversion.source);
    return session.value?.round === round && "refusal" in state ? state.refusal : undefined;
  }

  /** Finds out whether the comment or passage, and not the values or the list, is why the API refused. */
  async function explainConversionRefusal(refusal: unknown): Promise<void> {
    if (rejectedFields(refusal).includes("passage")) return loseSource();
    if (!isRefusal(refusal, "NOT_FOUND") && !isRefusal(refusal, "AUTH_FORBIDDEN")) return;
    try {
      const reason = await findConversionRefusal();
      if (reason === "gone") loseSource();
      else if (reason) update({ conversionRefusal: reason });
    } catch {
      // The form then explains the refusal without this.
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
    opening: shallowReadonly(opening),
    isActive: computed(() => session.value !== undefined || opening.value !== undefined),
    hasInput,
    canSaveDraft: computed(() => {
      const { draft, listId, templateId, conversion } = session.value ?? {};
      if (conversion) return false;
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

    async begin(asked) {
      if (hasInput.value) return;
      end();
      outcome.value = undefined;
      createsAnother.value = false;
      const { listId = findOfferedListId(), values = {}, draftId, source } = asked;
      if (draftId) return openDraft(draftId);
      if (source) return openSource(asked, source);
      start({ listId, templateId: "", given: values });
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
      update({ conversionRefusal: undefined });
      sentSession = session.value;
      isCreating.value = true;
      try {
        return await request();
      } catch (refusal) {
        if (isRefusal(refusal, "WORK_ITEM_DRAFT_USED")) loseDraft("draft-used");
        await explainConversionRefusal(refusal);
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
