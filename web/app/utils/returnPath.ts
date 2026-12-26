import type { RouteLocationRaw } from "vue-router";

// The route guard goes on from here to the dashboard of the session.
const DEFAULT_PATH = "/";

/** The sign-in page, set to continue at `returnPath` afterwards. */
export function signInLocation(returnPath: string): RouteLocationRaw {
  return { path: "/login", query: { redirect: returnPath } };
}

/** The page that offers both dashboards, set to continue at `returnPath` after the choice. */
export function choiceLocation(returnPath: string): RouteLocationRaw {
  const query = returnPath === DEFAULT_PATH ? {} : { redirect: returnPath };
  return { path: HOME_PATHS["not-chosen"], query };
}

/**
 * Where to continue after signing in or choosing a dashboard. The value comes from the address bar, so
 * anything but a page of a dashboard in this application is ignored. The route guard still decides
 * whether the session may open that page.
 */
export function readReturnPath(redirect: unknown): string {
  const path = readLocalPath(redirect);
  if (!path) return DEFAULT_PATH;

  const { dashboard } = useRouter().resolve(path).meta;
  return dashboard && dashboard !== "not-chosen" ? path : DEFAULT_PATH;
}

/** Browsers read `//host` and `/\host` as another site, and skip tabs and line breaks. */
function readLocalPath(redirect: unknown): string | undefined {
  if (typeof redirect !== "string" || !redirect.startsWith("/")) return undefined;

  const url = URL.parse(redirect, window.location.origin);
  if (url?.origin !== window.location.origin || url.pathname.startsWith("//")) return undefined;

  return url.pathname + url.search + url.hash;
}
