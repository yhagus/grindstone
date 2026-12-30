interface NewSavedView {
  name: string;
  visibility: ViewVisibility;
  layout: ViewLayout;
  definition: ViewDefinition;
}

interface SavedViews {
  /** In the order of the user. `undefined` until they are loaded. */
  views: ComputedRef<SavedView[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The views stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the views as a change left them. */
  show(current: SavedView[]): Promise<void>;

  create(view: NewSavedView): Promise<SavedView>;
  /** Changes what `edits` holds. `original` is the state that the edit started from. */
  change(original: SavedView, edits: Partial<NewSavedView>): Promise<SavedView>;
  /** Adds a personal copy, also of a view that the user may not change. */
  duplicate(viewId: string, name: string): Promise<SavedView>;
  remove(viewId: string): Promise<void>;
  /** Lets everybody with the link read the view, and returns it. */
  publish(viewId: string): Promise<SavedView>;
  /** Ends the public link for good. */
  withdraw(viewId: string): Promise<SavedView>;
  /** Who published and withdrew the view, the latest first. */
  listPublications(viewId: string): Promise<PublicationEntry[]>;
  /**
   * Puts every answer into the order of `ids`, which is not saved yet. An answer from before that would undo
   * what the user did. `undefined` ends this.
   */
  holdOrder(ids: readonly string[] | undefined): void;
  /** Puts the tabs into this order, for the user alone. */
  arrange(ids: string[]): Promise<SavedView[]>;
}

/**
 * The saved views of a place that the user finds there, and the requests that change them. Everyone who calls
 * this for the same place shares one answer.
 */
export function useSavedViews(workspaceId: string, place: QueryPlace): SavedViews {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/work-item-views";
  const params = { path: { workspaceId } };

  let heldOrder: readonly string[] | undefined;

  async function load(): Promise<SavedView[]> {
    const found = await unwrap($api.GET(path, { params: { ...params, query: place } }));
    const order = heldOrder;
    if (!order) return found;
    const held = order.flatMap((id) => found.find((view) => view.id === id) ?? []);
    return [...held, ...found.filter(({ id }) => !order.includes(id))];
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:views:${namePlace(place)}`,
    load,
  );
  useLiveReload(workspaceId, reload, {
    isReadAtStart: true,
    isReadOnReturn: true,
    alsoAfter: "views",
  });

  return {
    views: answer,
    failure,
    reload,
    show,
    create: (view) => unwrap($api.POST(path, { params, body: { ...place, ...view } })),
    change({ id: viewId, updatedAt }, edits) {
      return unwrap(
        $api.PATCH(`${path}/{viewId}`, {
          params: { path: { workspaceId, viewId } },
          body: { ...edits, updatedAt },
        }),
      );
    },
    duplicate(viewId, name) {
      const copied = { path: { workspaceId, viewId } };
      return unwrap($api.POST(`${path}/{viewId}/duplicate`, { params: copied, body: { name } }));
    },
    async remove(viewId) {
      const removed = { path: { workspaceId, viewId } };
      await unwrap($api.DELETE(`${path}/{viewId}`, { params: removed }));
    },
    publish: (viewId) =>
      unwrap($api.POST(`${path}/{viewId}/publish`, { params: { path: { workspaceId, viewId } } })),
    withdraw: (viewId) =>
      unwrap($api.POST(`${path}/{viewId}/withdraw`, { params: { path: { workspaceId, viewId } } })),
    listPublications: (viewId) =>
      unwrap(
        $api.GET(`${path}/{viewId}/publications`, { params: { path: { workspaceId, viewId } } }),
      ),
    holdOrder(ids) {
      heldOrder = ids;
    },
    arrange: (ids) => unwrap($api.PUT(`${path}/order`, { params, body: { ...place, ids } })),
  };
}
