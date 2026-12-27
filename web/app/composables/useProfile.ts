import type { components } from "~/generated/api";

type Profile = components["schemas"]["v1UserView"];

const PROFILE_KEY = "profile";

/**
 * The signed-in user's profile. The frame of a dashboard loads it, again for every page, so a page only
 * reads it and offers `refresh`. When the API refuses, `error.value.cause` is an `ApiError`.
 */
export function useProfile() {
  const { $api } = useNuxtApp();
  const known = useLoadedProfile();

  return useAsyncData(
    PROFILE_KEY,
    async () => {
      try {
        return await unwrap($api.GET("/api/v1/auth/me"));
      } catch (failure) {
        // An open form and the navigation stay while the API cannot be reached.
        if (known.value && !isVerdict(failure)) return known.value;
        throw failure;
      }
    },
    { immediate: false },
  );
}

/**
 * Loads the profile now and for each page that opens in the dashboard of `identity`. Only its frame
 * calls this. While the address still names the page before or after the dashboard, it loads nothing.
 */
export function loadProfileForEachPage(identity: DashboardIdentity): void {
  const route = useRoute();
  const { refresh } = useProfile();
  watch(
    () => route.path,
    () => {
      if (route.meta.dashboard === identity) void refresh();
    },
    { immediate: true },
  );
}

/** Only the profile, for a component that leaves its loading and failure to another one. */
export function useLoadedProfile(): Ref<Profile | undefined> {
  return useNuxtData<Profile>(PROFILE_KEY).data;
}
