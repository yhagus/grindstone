import tailwindcss from "@tailwindcss/vite";

import { startupMessages } from "./app/messages/startup";
import { buildStartupScript } from "./app/utils/startupScript";

// Shown in the header and in every page title.
const appName = "Web application";

// Where the development server forwards /api, as host:port. The production image has the same setting.
const apiUpstream = process.env.API_UPSTREAM || "localhost:8001";

export default defineNuxtConfig({
  compatibilityDate: "2026-12-25",
  telemetry: false,
  devtools: { enabled: false },

  // The browser renders everything, so the build is a set of static files.
  ssr: false,

  devServer: { port: 3000 },

  nitro: {
    // Every operation is below /api/v1. The proxy matches the start of an address, so "/api" alone
    // would also take workspaces such as /api-team. The target repeats what the proxy removes.
    devProxy: { "/api/v1": { target: `http://${apiUpstream}/api/v1`, ws: true } },
  },

  runtimeConfig: {
    // Public values reach the browser. Never put a secret here.
    public: {
      appName,
      // Empty means the address of this application, which then forwards /api. For an API on an
      // address of its own, set NUXT_PUBLIC_API_BASE_URL, without a trailing slash.
      apiBaseUrl: "",
    },
  },

  app: {
    head: {
      title: appName,
      htmlAttrs: { lang: "en" },
      // Lets main.css and the bars of a dashboard keep clear of the rounded corners themselves.
      viewport: "width=device-width, initial-scale=1, viewport-fit=cover",
      // An emailed link carries a token in its address. No request may repeat that address as its
      // referrer, so this comes before the first file that the page loads.
      meta: [{ name: "referrer", content: "strict-origin", tagPriority: 0 }],
      link: [{ rel: "icon", type: "image/svg+xml", href: "/favicon.svg" }],
      script: [{ innerHTML: buildStartupScript(), tagPriority: "critical" }],
      // Without JavaScript nothing knows the language, so this is in all of them.
      noscript: Object.entries(startupMessages).map(([lang, { needsJavaScript }]) => ({
        innerHTML: `<p lang="${lang}">${needsJavaScript}</p>`,
        tagPosition: "bodyOpen",
      })),
    },
  },

  css: ["~/assets/css/main.css"],
  vite: {
    plugins: [tailwindcss()],
    // Two copies of Yjs in one page do not recognize the documents of each other.
    resolve: { dedupe: ["yjs", "y-protocols", "lib0"] },
  },

  // Check the types of the tests and scripts too. They run in Node.js, outside the application.
  typescript: {
    nodeTsConfig: {
      include: ["../tests/**/*.ts", "../scripts/**/*.ts", "../playwright.config.ts"],
      compilerOptions: { types: ["node"] },
    },
  },

  // Only .vue files are components, so the index.ts beside each shadcn-vue component is skipped.
  // Without a path prefix they keep their documented names: <Button>, not <UiButton>.
  components: [
    { path: "~/components/ui", pathPrefix: false, extensions: ["vue"] },
    { path: "~/components", extensions: ["vue"] },
  ],

  hooks: {
    // Build one HTML shell instead of a folder per page. A folder makes some static hosts redirect
    // to a trailing slash, which can drop the query string of an emailed link.
    "prerender:routes"({ routes }) {
      routes.clear();
    },
  },
});
