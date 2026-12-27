interface IdentitySelection {
  isSelecting: Ref<boolean>;
  /** Why the last choice failed, in the current language. */
  problem: ComputedRef<string | undefined>;
  selectIdentity(identityType: DashboardIdentity): Promise<void>;
}

/**
 * Lets the user choose an identity, one request at a time. The route guard opens its dashboard. Everything
 * on the page that offers a choice shares its progress and its problem.
 */
export function useIdentitySelection(): IdentitySelection {
  const { $session } = useNuxtApp();
  const { describeApiError } = useApiErrorMessages();
  const isSelecting = useState("identity-selecting", () => false);
  const error = useState<unknown>("identity-selection-error", () => undefined);

  // The next page or user starts without the problem.
  onScopeDispose(() => {
    error.value = undefined;
  });

  async function selectIdentity(identityType: DashboardIdentity): Promise<void> {
    if (isSelecting.value) return;

    isSelecting.value = true;
    error.value = undefined;
    try {
      await $session.selectIdentity(identityType);
    } catch (failure) {
      error.value = failure;
    } finally {
      isSelecting.value = false;
    }
  }

  return {
    isSelecting,
    problem: computed(() => (error.value ? describeApiError(error.value) : undefined)),
    selectIdentity,
  };
}
