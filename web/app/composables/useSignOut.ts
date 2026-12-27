/** How long signing out waits for the last choices to be saved. */
const SAVE_PATIENCE_MS = 2_000;

interface SignOutControl {
  isSigningOut: Ref<boolean>;
  /** The route guard leaves the page once the session has ended. */
  signOut(): Promise<void>;
}

/** Ends the session once the last choices of the user are saved. */
export function useSignOut(): SignOutControl {
  const { $session, $settings } = useNuxtApp();
  const isSigningOut = ref(false);

  async function signOut(): Promise<void> {
    if (isSigningOut.value) return;
    isSigningOut.value = true;
    const saving = Promise.all($settings.accountSettings.value.map((settings) => settings.save()));
    await Promise.race([saving, new Promise((resolve) => setTimeout(resolve, SAVE_PATIENCE_MS))]);
    await $session.signOut();
  }

  return { isSigningOut, signOut };
}
