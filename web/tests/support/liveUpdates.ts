import { expect } from "@playwright/test";
import type { Page, WebSocketRoute } from "@playwright/test";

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
  /** Closes the present connection as the API would, with one of its codes. */
  close(code: number): Promise<void>;
}

/** Call this before the page opens a workspace. */
export async function watchLiveLine(page: Page): Promise<LiveLine> {
  const connections: { route: WebSocketRoute; isOpen: boolean }[] = [];
  const line: LiveLine = {
    addresses: [],
    sent: [],
    received: [],
    countOpen: () => connections.filter(({ isOpen }) => isOpen).length,
    deliver(message) {
      connections.at(-1)?.route.send(JSON.stringify(message));
    },
    async close(code) {
      await connections.at(-1)?.route.close({ code });
    },
  };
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
      route.send(message);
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

/** Waits until changes arrive at the page. */
export async function expectSubscribed(line: LiveLine, times = 1): Promise<void> {
  await expect
    .poll(() => line.received.filter((text) => text.includes('"subscribed"')).length)
    .toBeGreaterThanOrEqual(times);
}
