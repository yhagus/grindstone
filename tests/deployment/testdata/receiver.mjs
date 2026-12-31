// Only the two synthetic workspaces' destination paths and resource IDs cross the receiver boundary.
import { appendFileSync, readFileSync } from "node:fs";
import { createServer } from "node:https";

const key = readFileSync("/tls/key");
const cert = readFileSync("/tls/cert");
createServer({ key, cert }, async (request, response) => {
  let body = "";
  for await (const chunk of request) body += chunk;
  const { workspaceId, resourceId, group, action } = JSON.parse(body);
  const matches =
    request.method === "POST" &&
    request.url === "/" + workspaceId &&
    group === "work_item" &&
    action === "created" &&
    !body.includes("Signal");
  const receipt = matches ? `${request.url} ${resourceId}` : "unexpected";
  appendFileSync("/receipts/events", receipt + "\n");
  response.writeHead(204).end();
}).listen(443);
