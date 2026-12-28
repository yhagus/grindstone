import { expect } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";
import { readWorkItem } from "./workItems";

type Schemas = components["schemas"];

/** The kind of relationship with that name, as the workspace has it. */
export async function readKind(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  actor: Account,
  name: string,
): Promise<Schemas["v1RelationshipKindView"]> {
  return asUser(request, actor, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/relationship-kinds`;
    const kinds: Schemas["v1RelationshipKindView"][] = await (
      await request.get(url, { headers })
    ).json();
    const kind = kinds.find((each) => each.name === name);
    if (!kind) throw new Error(`The workspace has no kind ${name}.`);
    return kind;
  });
}

/** Links two work items by their keys, so that the first reads `name`, such as "Blocks". */
export async function linkWorkItems(
  request: APIRequestContext,
  workspace: Schemas["v1WorkspaceView"],
  actor: Account,
  [fromKey, name, toKey]: [string, string, string],
): Promise<void> {
  const from = await readWorkItem(request, workspace, actor, fromKey);
  const to = await readWorkItem(request, workspace, actor, toKey);
  const kind = await readKind(request, workspace, actor, name);
  await asUser(request, actor, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/work-items/${from.id}/relationships`;
    const data = { kindId: kind.id, direction: "outward", itemId: to.id };
    expect((await request.post(url, { headers, data })).status()).toBe(201);
  });
}

/** Creates a kind of relationship with a direction, and returns its ID. */
export async function createKind(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  actor: Account,
  name: string,
  inverseName: string,
): Promise<string> {
  return asUser(request, actor, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/relationship-kinds`;
    const data = { name, inverseName, isDirectional: true };
    const creation = await request.post(url, { headers, data });
    expect(creation.status()).toBe(201);
    const kind: { id: string } = await creation.json();
    return kind.id;
  });
}

/** Deletes a kind that no link has, as somebody else would while a view still names it. */
export async function deleteKind(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  actor: Account,
  kindId: string,
): Promise<void> {
  await asUser(request, actor, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/relationship-kinds/${kindId}`;
    expect((await request.delete(url, { headers })).status()).toBe(204);
  });
}
