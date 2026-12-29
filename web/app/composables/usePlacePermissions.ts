import type { components } from "~/generated/api";

export type HeldPermission = components["schemas"]["EffectivePermissionsViewPermission"];

/** What the API said about a place, or is about to say while `held` is of an earlier answer. */
interface PlaceAnswer {
  userId: string;
  /** The tree for which it was asked. Absent when there was no verdict, so that the next one asks again. */
  tree?: WorkspaceTree;
  /** `undefined` until the first answer about this user. */
  held?: readonly HeldPermission[];
}

/** What the user holds in the place with this ID, or `undefined` until that is known. */
export type ReadHeldPermissions = (placeId: string) => readonly HeldPermission[] | undefined;

/**
 * What the roles of the user allow in the projects and folders that `readPlaces` gives, with the conditions
 * under which each permission counts. `readPlaces` can add places by what is held in others. Everyone in the
 * workspace shares one answer for each place, which follows the tree, because roles can have changed whenever
 * that is loaded again. Returns what is held in the place with an ID.
 */
export function usePlacePermissions(
  workspaceId: string,
  readPlaces: (readHeld: ReadHeldPermissions) => readonly TreeEntry[],
): ReadHeldPermissions {
  const { $api } = useNuxtApp();
  const { tree } = useWorkspaceTree();
  const profile = useLoadedProfile();
  const { answers, refusedPlaceIds } = useSharedState(
    `workspace:${workspaceId}:place-permissions`,
    () => ({
      answers: shallowReactive(new Map<string, PlaceAnswer>()),
      /** A refusal loads the tree again, so to ask again whenever the tree changes would never end. */
      refusedPlaceIds: new Set<string>(),
    }),
  );

  /** `undefined` when the API gives no verdict. */
  async function ask(
    { id, kind }: TreeEntry,
    userId: string,
  ): Promise<readonly HeldPermission[] | undefined> {
    if (kind === "list" || kind === "page") return [];
    const params = {
      path: { workspaceId, userId },
      query: { resourceKind: kind, resourceId: id },
    };
    try {
      const answer = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions", {
          params,
        }),
      );
      return answer.permissions;
    } catch (failure) {
      if (!isVerdict(failure)) return undefined;
      refusedPlaceIds.add(id);
      return [];
    }
  }

  async function load(place: TreeEntry, userId: string): Promise<void> {
    const known = answers.get(place.id);
    const isSameUser = known?.userId === userId;
    if (refusedPlaceIds.has(place.id) || (isSameUser && known.tree === tree.value)) return;

    const asked: PlaceAnswer = {
      userId,
      tree: tree.value,
      held: isSameUser ? known.held : undefined,
    };
    answers.set(place.id, asked);
    const held = await ask(place, userId);
    // Somebody asked again meanwhile.
    if (answers.get(place.id) !== asked) return;
    answers.set(
      place.id,
      held ? { ...asked, held } : { ...asked, tree: undefined, held: asked.held ?? [] },
    );
  }

  const readHeld: ReadHeldPermissions = (placeId) => answers.get(placeId)?.held;

  watch(
    [
      () =>
        readPlaces(readHeld)
          .map(({ id }) => id)
          .join(),
      tree,
      () => profile.value?.id,
    ],
    ([, , userId]) => {
      if (!userId) return;
      for (const place of readPlaces(readHeld)) void load(place, userId);
    },
    { immediate: true },
  );

  return readHeld;
}
