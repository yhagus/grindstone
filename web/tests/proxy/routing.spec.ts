// These specs need the packaged web application with tests/support/echoUpstream.ts as its API_UPSTREAM.
import { expect, test } from "@playwright/test";

test("exchanges a WebSocket message with the upstream", async ({ page }) => {
  await page.goto("/");

  const reply = await page.evaluate(
    () =>
      new Promise((resolve, reject) => {
        const socket = new WebSocket("/api/v1/echo?ticket=one-time");
        socket.addEventListener("open", () => socket.send("hello through the proxy"));
        socket.addEventListener("message", (event) => resolve(event.data));
        socket.addEventListener("close", () => reject(new Error("The connection closed.")));
      }),
  );

  expect(reply).toBe("hello through the proxy");
});

test("forwards the original path and query", async ({ request }) => {
  const path = "/api/v1/files/a%2Fb%20c/?name=x%26y&tag=1&tag=2";

  const response = await request.get(path);

  expect(await response.json()).toMatchObject({ method: "GET", url: path });
});

test("ignores the client address and scheme that an untrusted peer claims", async ({ request }) => {
  const response = await request.get("/api/v1/auth/me", {
    headers: {
      "X-Forwarded-For": "203.0.113.9, 198.51.100.7",
      "X-Forwarded-Proto": "https",
      "X-Real-IP": "203.0.113.9",
      Forwarded: "for=203.0.113.9",
    },
  });

  const { headers } = await response.json();
  // One address, because the API takes the first in the list.
  expect(headers["x-forwarded-for"]).toMatch(/^[\d.]+$|^[\da-f:]+$/);
  expect(headers["x-forwarded-proto"]).toBe("http");
  expect(JSON.stringify(headers)).not.toMatch(/203\.0\.113\.9|198\.51\.100\.7/);
});

test("opens a deep link in the application", async ({ page }) => {
  const response = await page.goto("/reset-password?token=from-an-email");

  expect(response?.status()).toBe(200);
  await expect(page.getByRole("heading", { name: "Choose a new password" })).toBeVisible();
});

test("keeps pages that only start like the API in the application", async ({ request }) => {
  const response = await request.get("/api-keys");

  expect(response.headers()["content-type"]).toContain("text/html");
});

test("lets no cache hold back a new version of the push worker", async ({ request }) => {
  const response = await request.get("/push-worker.js");

  expect(response.status()).toBe(200);
  expect(response.headers()["content-type"]).toContain("javascript");
  expect(response.headers()["cache-control"]).toBe("no-cache");
});
