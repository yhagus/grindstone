import type { components } from "~/generated/api";

type Profile = components["schemas"]["v1UserView"];

const PROFILE_KEY = "profile";

/** Loads the signed-in user's profile. When the API refuses, `error.value.cause` is an `ApiError`. */
export function useProfile() {
  const { $api } = useNuxtApp();

  return useAsyncData(PROFILE_KEY, () => unwrap($api.GET("/api/v1/auth/me")));
}

/** The profile once another component on the page has loaded it with `useProfile()`. Sends nothing. */
export function useLoadedProfile(): Ref<Profile | undefined> {
  return useNuxtData<Profile>(PROFILE_KEY).data;
}
