import type { LocationQueryRaw, RouteLocationRaw } from "vue-router";

type AddressChanges = ReturnType<typeof findViewChanges>;

export interface OpenView {
  /** The tabs of the place, in the order of the user. `undefined` until they are loaded. */
  views: ComputedRef<SavedView[] | undefined>;
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;

  /** The saved view that the address names. `undefined` for the tab that shows everything. */
  open: ComputedRef<SavedView | undefined>;
  /** Whether it is known yet what the address shows. */
  isReady: ComputedRef<boolean>;
  /** Whether the address names a view that the user does not find. */
  isMissing: ComputedRef<boolean>;
  /** The name of the view that disappeared while it was open. What it showed is still there. */
  goneName: Readonly<Ref<string | undefined>>;

  /** What to show: the saved view with the changes of the user on top. */
  shown: Readonly<ViewState>;
  /** Whether the address has a filter that nobody can read, so that `shown` leaves it out. */
  isFilterUnreadable: ComputedRef<boolean>;
  /** Changes what is shown, for the user alone. It leads to the first page unless the work items stay the same. */
  edit(changes: Partial<ViewState>): void;
  /** The address with these changes, for a link that does the same. */
  linkWith(changes: Partial<ViewState>): RouteLocationRaw;

  /** Whether the user changed the open view without saving that. */
  isChanged: ComputedRef<boolean>;
  /** The same for any view. The changes of a tab stay while the user looks at another one. */
  hasChanges(viewId: string): boolean;
  /** Whether somebody else changed the open view since the user began to. */
  isOutdated: ComputedRef<boolean>;
  linkTo(viewId?: string): RouteLocationRaw;

  /** Who can read the open view without an account. Its state comes and goes with the view. */
  publication: Publication;
  /** Whether saving the changes closes the public link, because the user may not publish the view. */
  closesLink: ComputedRef<boolean>;

  /** Whether others can find a view of the place. Those of My Work are always personal. */
  canShare: boolean;
  /** Saves the changes for everybody who finds the view. After a refusal they stay as they are. */
  save(): Promise<void>;
  discard(): void;
  /** Saves what is shown as another view and opens that. The present one stays as it was saved. */
  saveAs(name: string, visibility: ViewVisibility): Promise<void>;
  /** Opens a personal copy of the open view. Changes that are not saved go there with the user. */
  duplicate(name: string): Promise<void>;
  rename(name: string): Promise<void>;
  setVisibility(visibility: ViewVisibility): Promise<void>;
  remove(): Promise<void>;
  arrange(ids: string[]): Promise<void>;
}

/** The parts of the address that belong to the parts of a view. */
const TEXT_OF: Record<keyof ViewState, keyof ViewTexts> = {
  layout: "view",
  myWork: "work",
  query: "search",
  archived: "show",
  filter: "filter",
  sorts: "sort",
  groupBy: "group",
  properties: "properties",
  calendarScale: "calendar",
  ganttScale: "gantt",
  ganttLinks: "links",
  timelineScale: "timeline",
};
/** The parts that change how the work items look, but not which ones there are. */
const PARTS_OF_LOOK: readonly (keyof ViewState)[] = [
  "layout",
  "properties",
  "calendarScale",
  "ganttScale",
  "ganttLinks",
  "timelineScale",
];

/** The parts of the address that say nothing about what the readers of a public link get. */
const PRIVATE_TEXTS: readonly (keyof ViewTexts)[] = ["calendar", "gantt", "links", "timeline"];

/**
 * The view that a page of work items shows. The address names a saved one as `?tab=<ID>` and holds each part
 * that differs from it, so that a reload, a link and Back show the same. Nothing is saved before the user says so.
 */
export function useOpenView(workspaceId: string, place: QueryPlace): OpenView {
  const route = useRoute();
  const router = useRouter();
  const api = useSavedViews(workspaceId, place);
  const { views, failure, reload, show } = api;
  const defaultTexts = writeView({
    ...DEFAULT_VIEW,
    myWork: place.inMyWork ? DEFAULT_MY_WORK_GROUP : undefined,
  });

  const openId = computed(() => (typeof route.query.tab === "string" ? route.query.tab : ""));
  const open = computed(() => views.value?.find(({ id }) => id === openId.value));
  const goneName = ref<string>();

  const savedTexts = computed(() =>
    open.value ? writeView(toViewState(open.value)) : defaultTexts,
  );
  const texts = computed(() => readViewTexts(route.query, savedTexts.value));
  const changes = computed(() => findViewChanges(texts.value, savedTexts.value));

  // Texts, because another part of the address must not make a new filter that says the same.
  const filterText = computed(() => texts.value.filter);
  const sortText = computed(() => texts.value.sort);
  const propertiesText = computed(() => texts.value.properties);
  const linksText = computed(() => texts.value.links);
  const shown: Readonly<ViewState> = reactive({
    layout: computed(() => readLayout(texts.value.view)),
    myWork: computed(() => (place.inMyWork ? readMyWorkGroup(texts.value.work) : undefined)),
    query: computed(() => texts.value.search),
    archived: computed(() => texts.value.show === "archived"),
    filter: computed(() => readExpression(filterText.value)),
    sorts: computed(() => readSorts(sortText.value)),
    groupBy: computed(() => texts.value.group),
    properties: computed(() => readProperties(propertiesText.value)),
    calendarScale: computed(() => readCalendarScale(texts.value.calendar)),
    ganttScale: computed(() => readGanttScale(texts.value.gantt)),
    ganttLinks: computed(() => readLinks(linksText.value)),
    timelineScale: computed(() => readTimelineScale(texts.value.timeline)),
  });

  /** What the user changed in each view and did not save. */
  const unsaved = shallowReactive(new Map<string, AddressChanges>());
  /** The revision of each of these views when the user began to change it. */
  const startedFrom = shallowReactive(new Map<string, string>());

  const isChanged = computed(
    () =>
      open.value !== undefined && Object.values(changes.value).some((text) => text !== undefined),
  );

  function forgetChanges(viewId: string): void {
    unsaved.delete(viewId);
    startedFrom.delete(viewId);
  }

  watch(
    [open, changes],
    ([view]) => {
      if (!view) return;
      if (!isChanged.value) return forgetChanges(view.id);
      unsaved.set(view.id, changes.value);
      if (!startedFrom.has(view.id)) startedFrom.set(view.id, view.updatedAt);
    },
    { immediate: true },
  );

  /** The address of the page without any part of a view, but with what else it holds. */
  function clearedQuery(): LocationQueryRaw {
    return { ...route.query, ...findViewChanges(defaultTexts, defaultTexts), page: undefined };
  }

  watch(open, (view, previous) => {
    if (view || !previous || !views.value || openId.value !== previous.id) return;
    // It was deleted, or is not shared any more. What the user sees stays, to save it as a view of their own.
    const lastTexts = readViewTexts(route.query, writeView(toViewState(previous)));
    forgetChanges(previous.id);
    goneName.value = previous.name;
    void router.replace({
      query: {
        ...route.query,
        ...findViewChanges(lastTexts, defaultTexts),
        tab: undefined,
      },
    });
  });
  watch(openId, (viewId) => {
    if (viewId) goneName.value = undefined;
  });

  function linkWith(edits: Partial<ViewState>): RouteLocationRaw {
    const edited = writeView({ ...shown, ...edits });
    const next = { ...texts.value };
    for (const part of listFields(edits)) next[TEXT_OF[part]] = edited[TEXT_OF[part]];
    const isSameWork = listFields(edits).every((part) => PARTS_OF_LOOK.includes(part));
    const page = isSameWork ? route.query.page : undefined;
    return { query: { ...route.query, ...findViewChanges(next, savedTexts.value), page } };
  }

  function linkTo(viewId?: string): RouteLocationRaw {
    if (!viewId) return { query: {} };
    const own = viewId === openId.value ? changes.value : unsaved.get(viewId);
    return { query: { tab: viewId, ...own } };
  }

  /** Sends a change. After a refusal, the tabs show what there is now. */
  async function send<Result>(request: () => Promise<Result>): Promise<Result> {
    try {
      return await request();
    } catch (refusal) {
      if (isVerdict(refusal)) await reload();
      throw refusal;
    }
  }

  function requireOpen(): SavedView {
    if (!open.value) throw new Error("No saved view is open.");
    return open.value;
  }

  async function changeOpen(edits: Parameters<typeof api.change>[1]): Promise<void> {
    const changed = await send(() => api.change(requireOpen(), edits));
    await showOwnChange(changed);
  }

  async function showOwnChange(changed: SavedView): Promise<void> {
    // The change was the user's own, so it makes nothing out of date.
    if (startedFrom.has(changed.id)) startedFrom.set(changed.id, changed.updatedAt);
    await show((views.value ?? []).map((view) => (view.id === changed.id ? changed : view)));
  }

  const publication: Publication = {
    state: computed(() => open.value?.publication),
    failure,
    reload,
    publish: async () => showOwnChange(await api.publish(requireOpen().id)),
    withdraw: async () => showOwnChange(await api.withdraw(requireOpen().id)),
    listHistory: () => api.listPublications(requireOpen().id),
  };
  const closesLink = computed(() => {
    const { value: state } = publication.state;
    if (!state || state.canPublish || !state.isPublished) return false;
    if (readPublicationStatus(state) === "closed") return false;
    return listFields(changes.value).some(
      (part) => changes.value[part] !== undefined && !PRIVATE_TEXTS.includes(part),
    );
  });

  /** Opens a view that the user has just added. What they did not save in `original` went into it. */
  async function openAdded(
    added: SavedView,
    original: SavedView | undefined,
    unsavedChanges?: AddressChanges,
  ): Promise<void> {
    await show([...(views.value ?? []), added]);
    await router.push({ query: { tab: added.id, ...unsavedChanges } });
    if (original) forgetChanges(original.id);
  }

  let wantedOrder: string[] = [];
  let ordering = Promise.resolve();

  async function saveOrder(earlier: Promise<void>, ids: string[]): Promise<void> {
    await earlier.catch(() => undefined);
    // The user went on arranging.
    if (wantedOrder !== ids) return;
    try {
      const saved = await api.arrange(ids);
      if (wantedOrder !== ids) return;
      api.holdOrder(undefined);
      await show(saved);
    } catch (refusal) {
      if (wantedOrder === ids) api.holdOrder(undefined);
      await reload();
      throw refusal;
    }
  }

  return {
    views,
    failure,
    reload,
    open,
    isReady: computed(() => openId.value === "" || views.value !== undefined),
    isMissing: computed(() => openId.value !== "" && views.value !== undefined && !open.value),
    goneName: readonly(goneName),
    shown,
    isFilterUnreadable: computed(() => filterText.value !== "" && shown.filter === undefined),
    edit(edits) {
      void router.replace(linkWith(edits));
    },
    linkWith,
    canShare: !place.inMyWork,
    isChanged,
    hasChanges: (viewId) => unsaved.has(viewId),
    isOutdated: computed(() => {
      const start = open.value && startedFrom.get(open.value.id);
      return isChanged.value && start !== undefined && start !== open.value?.updatedAt;
    }),
    linkTo,
    publication,
    closesLink,
    async save() {
      const sent = texts.value;
      const { definition } = requireOpen();
      await changeOpen({ layout: shown.layout, definition: toViewDefinition(shown, definition) });
      // Whatever the user changed meanwhile is not saved yet.
      if (isSame(texts.value, sent)) await router.replace({ query: clearedQuery() });
    },
    discard() {
      void router.replace({ query: clearedQuery() });
    },
    async saveAs(name, visibility) {
      const original = open.value;
      const definition = toViewDefinition(shown, original?.definition);
      const { layout } = shown;
      const added = await send(() => api.create({ name, visibility, layout, definition }));
      await openAdded(added, original);
    },
    async duplicate(name) {
      const original = requireOpen();
      const copied = changes.value;
      await openAdded(await send(() => api.duplicate(original.id, name)), original, copied);
    },
    rename: (name) => changeOpen({ name }),
    async setVisibility(visibility) {
      await changeOpen({ visibility });
      // A view that belongs to somebody else is gone for the user once it is not shared.
      if (visibility === "personal") await reload();
    },
    async remove() {
      const { id } = requireOpen();
      await send(() => api.remove(id));
      await router.replace({ query: {} });
      forgetChanges(id);
      await show((views.value ?? []).filter((view) => view.id !== id));
    },
    async arrange(ids) {
      const known = views.value ?? [];
      wantedOrder = ids;
      api.holdOrder(ids);
      await show(ids.flatMap((id) => known.find((view) => view.id === id) ?? []));
      // One request after the other, so that the last order is the one that stays.
      const earlier = ordering;
      ordering = saveOrder(earlier, ids);
      await ordering;
    },
  };
}
