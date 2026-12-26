// Stands in for the API behind a proxy under test: `node tests/support/echoUpstream.ts [port]`.
// It answers every request with what arrived, and echoes WebSocket messages on ECHO_PATH. Only tests
// start it, and no build or image contains it.
import { createServer } from "node:http";

import { WebSocketServer } from "ws";

const DEFAULT_PORT = "8000";
const ECHO_PATH = "/api/v1/echo";

const port = Number(process.argv[2] ?? process.env.PORT ?? DEFAULT_PORT);
const host = process.env.HOST ?? "localhost";

const server = createServer((request, response) => {
  const { method, url, headers } = request;
  response.setHeader("Content-Type", "application/json");
  response.end(JSON.stringify({ method, url, headers }));
});

// Refuses a handshake on any other path, so a proxy that changes the path fails the test.
const sockets = new WebSocketServer({ server, path: ECHO_PATH });
sockets.on("connection", (socket) => {
  socket.on("message", (message, isBinary) => socket.send(message, { binary: isBinary }));
});

server.listen(port, host, () => {
  console.log(`Echoing requests on http://${host}:${port}`);
});
