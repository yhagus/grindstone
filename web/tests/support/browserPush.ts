import { expect } from "@playwright/test";
import type { BrowserContext, Page, Worker } from "@playwright/test";

import { apiUrl, webUrl } from "./environment";

const PUSH_SUBSCRIPTION_URL = `${apiUrl}/api/v1/auth/push-subscription`;

/**
 * Stands in for the push service, which the headless browser cannot reach. The subscription lasts as long as
 * a real one, over reloads and in all tabs. Everything else is the browser's own.
 */
export async function fakePushService(context: BrowserContext): Promise<void> {
  await context.addInitScript(() => {
    const key = "test-push-subscription";
    const outageKey = "test-push-outage";
    const toSubscription = (endpoint: string) => ({
      endpoint,
      toJSON: () => ({
        endpoint,
        // The public key and the secret of the example in RFC 8291.
        keys: {
          p256dh:
            "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4",
          auth: "BTBZMqHH6r4Tts7J_aSIgg",
        },
      }),
      async unsubscribe() {
        if (localStorage.getItem(outageKey)) {
          localStorage.setItem(outageKey, "met");
          throw new DOMException("The push service did not answer.", "NetworkError");
        }
        localStorage.removeItem(key);
        return true;
      },
    });
    Object.assign(PushManager.prototype, {
      async getSubscription() {
        const endpoint = localStorage.getItem(key);
        return endpoint ? toSubscription(endpoint) : null;
      },
      async subscribe() {
        const endpoint = `https://push.example.test/${crypto.randomUUID()}`;
        localStorage.setItem(key, endpoint);
        return toSubscription(endpoint);
      },
    });
  });
}

/** From now on, the browser cannot end its subscription. Needs `fakePushService()`. */
export async function startPushOutage(page: Page): Promise<void> {
  await page.evaluate(() => localStorage.setItem("test-push-outage", "started"));
}

/** Ends the outage, once the application has failed to end the subscription. */
export async function endPushOutage(page: Page): Promise<void> {
  await expect
    .poll(() => page.evaluate(() => localStorage.getItem("test-push-outage")))
    .toBe("met");
  await page.evaluate(() => localStorage.removeItem("test-push-outage"));
}

/** The address of the subscription that the browser has now. */
export function readEndpoint(page: Page): Promise<string | null> {
  return page.evaluate(() => localStorage.getItem("test-push-subscription"));
}

/** Lists what the API is told from now on, such as "PUT 204", with the endpoint. */
export async function recordSubscriptions(page: Page): Promise<string[]> {
  const requests: string[] = [];
  // Playwright knows the body of such a request only when it handles the request itself.
  await page.route(PUSH_SUBSCRIPTION_URL, async (route) => {
    const response = await route.fetch();
    const body: { endpoint?: string } | null = route.request().postDataJSON();
    requests.push(
      [route.request().method(), response.status(), body?.endpoint].filter(Boolean).join(" "),
    );
    await route.fulfill({ response });
  });
  return requests;
}

/** Answers the question of the browser about notifications beforehand, as its site settings do. */
export async function setPermission(page: Page, setting: "granted" | "denied"): Promise<void> {
  const devTools = await page.context().newCDPSession(page);
  const { targetInfo } = await devTools.send("Target.getTargetInfo");
  await devTools.send("Browser.setPermission", {
    permission: { name: "notifications" },
    setting,
    origin: new URL(webUrl).origin,
    browserContextId: targetInfo.browserContextId,
  });
}

/** Waits for the service worker of the application, which starts with the first subscription. */
export async function findWorker(context: BrowserContext): Promise<Worker> {
  await expect.poll(() => context.serviceWorkers().length).toBe(1);
  const [worker] = context.serviceWorkers();
  if (!worker) throw new Error("There is no service worker.");
  return worker;
}

/** Hands the worker a message as the push service of the browser would. */
export async function deliverPush(page: Page, message: object): Promise<void> {
  const devTools = await page.context().newCDPSession(page);
  const registered = new Promise<string>((resolve) => {
    devTools.on("ServiceWorker.workerRegistrationUpdated", ({ registrations }) => {
      const [registration] = registrations;
      if (registration) resolve(registration.registrationId);
    });
  });
  await devTools.send("ServiceWorker.enable");
  await devTools.send("ServiceWorker.deliverPushMessage", {
    origin: new URL(webUrl).origin,
    registrationId: await registered,
    data: JSON.stringify(message),
  });
}
