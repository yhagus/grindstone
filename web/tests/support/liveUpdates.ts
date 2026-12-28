import { expect } from "@playwright/test";
import type { Page, WebSocketRoute } from "@playwright/test";

declare global {
  interface Window {
    /** What the page received live messages with. Only in tests. */
    liveSockets?: EventTarget[];
  }
}

/** Stands between a page and the live connection of the API. */
export interface LiveLine {
  /** The addresses of every connection that the page opened. */
  addresses: string[];
  /** What the page sent and received, over all connections. */
  sent: string[];
  received: string[];
  /** How many connections are open now. */
  countOpen(): number;
  /** Delivers a message to the page as if it came from the API, also on a connection that the page has left. */
  deliver(message: object): void;
  /** Lets each message from the API take that many milliseconds longer from now on. */
  delayBy(milliseconds: number): void;
  /**
   * Hands a message to what the page once listened with, on every connection. The browser does the same with one
   * that was on its way when the page closed the connection.
   */
  deliverLate(message: object): Promise<void>;
  /** Closes the present connection as the API would, with one of its codes. */
  close(code: number): Promise<void>;
}

/** Call this before the page opens a workspace. */
export async function watchLiveLine(page: Page): Promise<LiveLine> {
  const connections: { route: WebSocketRoute; isOpen: boolean }[] = [];
  let delay = 0;
  const line: LiveLine = {
    addresses: [],
    sent: [],
    received: [],
    countOpen: () => connections.filter(({ isOpen }) => isOpen).length,
    deliver(message) {
      connections.at(-1)?.route.send(JSON.stringify(message));
    },
    async deliverLate(message) {
      await page.evaluate((data) => {
        for (const socket of window.liveSockets ?? []) {
          socket.dispatchEvent(new MessageEvent("message", { data }));
        }
      }, JSON.stringify(message));
    },
    delayBy(milliseconds) {
      delay = milliseconds;
    },
    async close(code) {
      await connections.at(-1)?.route.close({ code });
    },
  };
  await page.addInitScript(() => {
    const listen = EventTarget.prototype.addEventListener;
    EventTarget.prototype.addEventListener = function (...[type, ...rest]) {
      if (type === "message" && "url" in this && String(this.url).endsWith("/api/v1/live")) {
        (window.liveSockets ??= []).push(this);
      }
      return listen.call(this, type, ...rest);
    };
  });
  await page.routeWebSocket(/\/api\/v1\/live/, (route) => {
    const connection = { route, isOpen: true };
    connections.push(connection);
    line.addresses.push(route.url());
    const server = route.connectToServer();
    route.onMessage((message) => {
      line.sent.push(String(message));
      server.send(message);
    });
    server.onMessage((message) => {
      line.received.push(String(message));
      if (delay > 0) setTimeout(() => route.send(message), delay);
      else route.send(message);
    });
    route.onClose((code, reason) => {
      connection.isOpen = false;
      void server.close({ code, reason });
    });
    server.onClose((code, reason) => {
      connection.isOpen = false;
      void route.close({ code, reason });
    });
  });
  return line;
}

/**
 * Keeps the page without live updates, for what has to be true without them. The page also asks only once for its
 * first work items then. Otherwise, it asks again when its connection begins after the first answer.
 */
export async function blockLiveLine(page: Page): Promise<void> {
  await page.routeWebSocket(/\/api\/v1\/live/, (connection) => connection.close());
}

/** Waits until changes arrive at the page. */
export async function expectSubscribed(line: LiveLine, times = 1): Promise<void> {
  await expect
    .poll(() => line.received.filter((text) => text.includes('"subscribed"')).length)
    .toBeGreaterThanOrEqual(times);
}
