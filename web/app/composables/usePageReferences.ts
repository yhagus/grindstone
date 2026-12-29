import type { LiveMessage } from "~/utils/liveConnection";

interface PageReferences {
  /** `undefined` until the API says what it is. Without `available`, nothing but the ID is known. */
  find(reference: Pick<PageReference, "kind" | "id">): PageReference | undefined;
  /** Remembers what the user just chose for the text, which the API names only once the text is saved. */
  noteChosen(reference: Omit<PageReference, "available">): void;
}

/**
 * What the text of a page refers to. `needed` has the keys of that, and `isSaved` tells whether the API has the
 * whole text. The names follow every change that the live connection tells of, and somebody or something that
 * the user may not see any more loses its name.
 */
export function usePageReferences(
  workspaceId: string,
  pageId: string,
  needed: Readonly<Ref<ReadonlySet<string>>>,
  isSaved: () => boolean,
): PageReferences {
  const { $api } = useNuxtApp();
  const chosen = shallowRef<ReadonlyMap<string, PageReference>>(new Map());

  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:page:${pageId}:references`,
    async (): Promise<ReadonlyMap<string, PageReference>> => {
      if (needed.value.size === 0) return new Map();
      const params = { path: { workspaceId, pageId } };
      const { items } = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/pages/{pageId}/references", { params }),
      );
      return new Map(items.map((item) => [toReferenceKey(item), item]));
    },
  );
  const reading = createLiveReading(
    async (noteRequests) => {
      noteRequests(1);
      await reload();
      return failure.value === undefined;
    },
    () => 1,
  );
  watch(failure, (error) => {
    if (error) reading.retry();
  });

  // Only a saved reference can be asked for. One that the API leaves out is not asked for again and again,
  // because the watched text stays the same then.
  watch(
    [() => [...needed.value].filter((key) => !answer.value?.has(key)).join(), isSaved],
    ([missing, isNamed]) => {
      if (missing && isNamed && answer.value) reading.requestNow();
    },
  );

  useLiveUpdates(workspaceId, (message) => {
    if (needed.value.size > 0 && canRename(message, needed.value)) reading.request();
  });

  return {
    find(reference) {
      const key = toReferenceKey(reference);
      return answer.value?.get(key) ?? chosen.value.get(key);
    },
    noteChosen(reference) {
      const entry = { ...reference, available: true };
      chosen.value = new Map([...chosen.value, [toReferenceKey(entry), entry]]);
    },
  };
}

/** Whether something that one of the references names, or what the user may see of it, can be another now. */
function canRename(message: LiveMessage, needed: ReadonlySet<string>): boolean {
  switch (message.type) {
    case "work_items":
      return [...message.changed, ...message.removed].some((id) =>
        needed.has(toReferenceKey({ kind: "work_item", id })),
      );
    // Who can open this page, or one above it, also decides which mentions have a name.
    case "pages":
    case "refresh":
      return true;
    case "subscribed":
      return !message.isFirst;
    default:
      return false;
  }
}
