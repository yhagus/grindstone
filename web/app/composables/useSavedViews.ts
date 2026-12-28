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

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:views:${place.listId ?? place.folderId ?? place.projectId ?? ""}`,
    (): Promise<SavedView[]> => unwrap($api.GET(path, { params: { ...params, query: place } })),
  );
  onScopeDispose(onTabReturn(() => void reload()));
  useLiveReload(workspaceId, reload, { isReadAtStart: true, alsoAfter: "views" });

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
    arrange: (ids) => unwrap($api.PUT(`${path}/order`, { params, body: { ...place, ids } })),
  };
}
