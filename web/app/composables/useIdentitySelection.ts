interface IdentitySelection {
  isSelecting: Ref<boolean>;
  /** Why the last choice failed, in the current language. */
  problem: ComputedRef<string | undefined>;
  selectIdentity(identityType: DashboardIdentity): Promise<void>;
}

/** Lets the user choose an identity, one request at a time. The route guard opens its dashboard. */
export function useIdentitySelection(): IdentitySelection {
  const { $session } = useNuxtApp();
  const { describeApiError } = useApiErrorMessages();
  const isSelecting = ref(false);
  const error = shallowRef<unknown>();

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
