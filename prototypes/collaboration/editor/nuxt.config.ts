import { fileURLToPath } from "node:url";

const client = fileURLToPath(new URL("../client", import.meta.url));

export default defineNuxtConfig({
  compatibilityDate: "2026-12-25",
  telemetry: false,
  devtools: { enabled: false },
  ssr: false,

  // The Go server accepts browsers from http://localhost:3000 only. See ALLOWED_ORIGIN.
  devServer: { host: "localhost", port: 3000 },

  app: { head: { title: "Collaborative editing prototype", htmlAttrs: { lang: "en" } } },
  css: ["~/assets/main.css"],

  vite: {
    resolve: {
      // app/types/collaboration-session.d.ts declares its types.
      alias: { "collaboration-session": `${client}/session.mjs` },
      // Two copies of Yjs in one page break editing. The session lies outside this package, so
      // without this it would load the copies that belong to the Node client.
      dedupe: ["yjs", "y-protocols", "lib0"],
    },
    server: { fs: { allow: [client] } },
  },
});
