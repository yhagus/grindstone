type Passage = NonNullable<CommentThread["passage"]>;

interface LinkedPassage {
  /** What `?passage=<ID>` in the address leads to. */
  passage: ComputedRef<Passage | undefined>;
  /** Whether it is not there for this user. */
  isGone: ComputedRef<boolean>;
}

/**
 * The passage of a page that `?passage=<ID>` in the address leads to, such as the one that a work item came from.
 * `outdated` rises when the API may know its place better than the open text.
 */
export function useLinkedPassage(
  workspaceId: string,
  pageId: string,
  outdated: Readonly<Ref<number>>,
): LinkedPassage {
  const { $api } = useNuxtApp();
  const route = useRoute();
  const passageId = computed(() => {
    const { passage } = route.query;
    return typeof passage === "string" && passage ? passage : undefined;
  });
  const found = shallowRef<{ id: string; passage?: Passage }>();

  const reading = createLiveReading(
    async (noteRequests) => {
      const { value: id } = passageId;
      if (!id) return true;
      noteRequests(1);
      try {
        const params = { path: { workspaceId, pageId, passageId: id } };
        const passage = await unwrap(
          $api.GET("/api/v1/workspaces/{workspaceId}/pages/{pageId}/passages/{passageId}", {
            params,
          }),
        );
        found.value = { id, passage };
        return true;
      } catch (failure) {
        if (!isVerdict(failure)) return false;
        found.value = { id };
        return true;
      }
    },
    () => 1,
  );
  watch(
    passageId,
    (id) => {
      if (id) reading.requestNow();
    },
    { immediate: true },
  );
  watch(outdated, () => reading.request());

  /** Not the one of a former address. */
  const current = computed(() =>
    found.value && found.value.id === passageId.value ? found.value : undefined,
  );
  return {
    passage: computed(() => current.value?.passage),
    isGone: computed(() => current.value !== undefined && !current.value.passage),
  };
}
