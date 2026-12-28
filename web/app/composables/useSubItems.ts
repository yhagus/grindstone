interface SubItems {
  /** The page that is shown. `undefined` until it is loaded. */
  subItems: ComputedRef<SubItemPage | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The page stays when it gives no verdict. */
  reload(): Promise<void>;
  goTo(page: number): Promise<void>;
  /** The next answer is about the first page. Only the section with the buttons for the pages calls it. */
  forgetPage(): void;
}

/**
 * The direct sub-items of the open work item, which has the ID `itemId`. Everyone who calls this for the same
 * one shares the answer and its page.
 */
export function useSubItems(workspaceId: string, itemId: string): SubItems {
  const { $api } = useNuxtApp();
  const key = `workspace:${workspaceId}:work-item:${itemId}:sub-items`;
  const requestedPage = useState(`${key}:page`, () => 1);

  function ask(page: number): Promise<SubItemPage> {
    const params = { path: { workspaceId, itemId }, query: { page } };
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/sub-items", { params }),
    );
  }

  const { answer, failure, reload } = useSharedAnswer(key, async () => {
    const found = await ask(requestedPage.value);
    // The last page disappears with its last sub-item.
    const lastPage = countPages(found);
    if (found.page <= lastPage) return found;
    requestedPage.value = lastPage;
    return ask(lastPage);
  });

  return {
    subItems: answer,
    failure,
    reload,
    async goTo(page) {
      requestedPage.value = page;
      await reload();
    },
    forgetPage() {
      requestedPage.value = 1;
    },
  };
}
