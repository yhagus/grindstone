/**
 * Returns a function that opens a path at the end of a request. It does nothing once the calling
 * component is gone, because the user then went elsewhere before the API answered.
 */
export function useNavigationFromHere(): (path: string) => Promise<void> {
  let isGone = false;
  onScopeDispose(() => {
    isGone = true;
  });

  return async (path) => {
    if (!isGone) await navigateTo(path);
  };
}
