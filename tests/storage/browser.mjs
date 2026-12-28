// Drives one Chromium page for browser_test.go, with the Playwright of web/.
// It reads a command per line from standard input and answers each with a line
// of JSON. It asserts nothing: the Go test does.
import { readFile } from "node:fs/promises";
import { createRequire } from "node:module";
import { createInterface } from "node:readline";

const require = createRequire(new URL("../../web/package.json", import.meta.url));
const { chromium } = require("@playwright/test");

// Without a locale in UTF-8, Chromium on Linux saves no file under a name beyond ASCII.
const browser = await chromium.launch({ env: { ...process.env, LC_ALL: "C.UTF-8" } });
const page = await browser.newPage();

// Everything the browser received or printed, to search for credentials.
const seen = [];
page.on("console", (message) => seen.push(message.text()));
page.on("response", (response) => {
  seen.push(
    Promise.all([response.request().allHeaders(), response.allHeaders(), response.body()])
      .then(([sent, received, body]) => [response.url(), JSON.stringify([sent, received]), body.toString("latin1")].join("\n"))
      // A refused cross-origin response and a preflight have no readable body.
      .catch(() => response.url()),
  );
});

const commands = {
  async open({ url }) {
    const response = await page.goto(url);
    return { status: response.status() };
  },
  // Requests url from the script of the open page, under its origin.
  fetch: ({ url, method, contentType, body }) =>
    page.evaluate(
      async ({ url, method, contentType, body }) => {
        try {
          const bytes = body && Uint8Array.from(atob(body), (char) => char.charCodeAt(0));
          const response = await fetch(url, {
            method,
            headers: contentType ? { "Content-Type": contentType } : {},
            body: bytes || undefined,
          });
          const received = new Uint8Array(await response.arrayBuffer());
          return { status: response.status, body: received.toBase64() };
        } catch (error) {
          return { error: String(error) };
        }
      },
      { url, method, contentType, body },
    ),
  // Follows url as a click on a link does, and returns what the browser saves.
  async save({ url }) {
    const [download] = await Promise.all([
      page.waitForEvent("download"),
      page.evaluate((url) => location.assign(url), url),
    ]);
    const file = await readFile(await download.path());
    return { text: download.suggestedFilename(), body: file.toString("base64") };
  },
  async seen() {
    return { text: [...(await Promise.all(seen)), await page.content()].join("\n") };
  },
};

for await (const line of createInterface({ input: process.stdin })) {
  const { command, ...options } = JSON.parse(line);
  console.log(JSON.stringify(await commands[command](options)));
}
await browser.close();
