import type { RouterConfig } from "nuxt/schema";

const CREATION_PAGE = "workspace-projects-new";

/**
 * Lets /projects/new match only in small letters. The router ignores case otherwise, and the page would
 * hide a project with the identifier NEW.
 */
export default {
  routes(routes) {
    const projectPages = routes.flatMap((route) => route.children ?? []);
    for (const page of projectPages) {
      if (page.name === CREATION_PAGE) page.sensitive = true;
    }
    return routes;
  },
} satisfies RouterConfig;
