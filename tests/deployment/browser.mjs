// Keeps one Chromium page open for the Go test, with the Playwright of web/, so
// that a session outlives the containers. It reads a command per line from
// standard input and answers each with a line of JSON. It asserts nothing.
import { createRequire } from "node:module";
import { createInterface } from "node:readline";

const require = createRequire(new URL("../../web/package.json", import.meta.url));
const { chromium } = require("@playwright/test");

const browser = await chromium.launch();
const page = await browser.newPage();

const commands = {
  async signIn({ url, email, password }) {
    await page.goto(`${url}/login`);
    await page.getByLabel("Email").fill(email);
    await page.getByLabel("Password").fill(password);
    await page.getByRole("button", { name: "Sign in" }).click();
    await page.waitForURL(`${url}/admin`);
  },
  health: ({ url }) => page.goto(`${url}/admin/health`),
  dashboard: ({ url }) => page.goto(`${url}/admin`),
  reload: () => page.reload(),
};

for await (const line of createInterface({ input: process.stdin })) {
  const { command, ...options } = JSON.parse(line);
  let error;
  try {
    await commands[command](options);
    await page.waitForLoadState("networkidle");
  } catch (failure) {
    error = String(failure);
  }
  console.log(JSON.stringify({ error, path: new URL(page.url()).pathname, text: await page.locator("body").innerText() }));
}
await browser.close();
