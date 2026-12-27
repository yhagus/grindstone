/**
 * Sends a form that changes `readEntry()`, with the `updatedAt` that the edit started from, because the tree
 * can load a newer one meanwhile. When somebody else changed the entry since, the user learns of that and
 * sees its current state. Submitting again then replaces what the other one saved.
 */
export function useTreeSubmission(
  readEntry: () => ReachedEntry,
  send: (updatedAt: string) => Promise<void>,
): ReturnType<typeof useFormSubmission> {
  const revision = ref(readEntry().updatedAt);

  return useFormSubmission(async () => {
    try {
      await send(revision.value);
    } catch (failure) {
      if (isTreeConflict(failure)) {
        // The tree is loaded again by now, and the property of the form follows it.
        await nextTick();
        revision.value = readEntry().updatedAt;
      }
      throw failure;
    }
  });
}
