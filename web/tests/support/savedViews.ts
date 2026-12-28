import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

type Schemas = components["schemas"];
type Workspace = Schemas["v1WorkspaceView"];
export type SavedView = Schemas["v1SavedView"];
type NewView = Schemas["SavedViewServiceCreateSavedViewBody"];

function viewsUrl({ id }: Workspace): string {
  return `${apiUrl}/api/v1/workspaces/${id}/work-item-views`;
}

/** Saves a view as `actor`, as they would in another tab. */
export async function createView(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
  view: NewView,
): Promise<SavedView> {
  return asUser(request, actor, async (headers) => {
    const creation = await request.post(viewsUrl(workspace), { headers, data: view });
    expect(creation.status()).toBe(201);
    return creation.json();
  });
}

/** What the API has of the view now, as `actor` finds it. */
export async function readView(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
  viewId: string,
): Promise<SavedView> {
  return asUser(request, actor, async (headers) => {
    const answer = await request.get(`${viewsUrl(workspace)}/${viewId}`, { headers });
    expect(answer.status()).toBe(200);
    return answer.json();
  });
}

/** The names of the tabs of the whole workspace, in the order that the API keeps for `actor`. */
export async function readViewNames(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
): Promise<string[]> {
  return asUser(request, actor, async (headers) => {
    const answer = await request.get(viewsUrl(workspace), { headers });
    const views: SavedView[] = await answer.json();
    return views.map(({ name }) => name);
  });
}

/** Changes the view as `actor` from its current state, as somebody else would while a page is open. */
export async function changeView(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
  viewId: string,
  changes: Omit<Schemas["SavedViewServiceUpdateSavedViewBody"], "updatedAt">,
): Promise<void> {
  const { updatedAt } = await readView(request, workspace, actor, viewId);
  await asUser(request, actor, async (headers) => {
    const data = { ...changes, updatedAt };
    const change = await request.patch(`${viewsUrl(workspace)}/${viewId}`, { headers, data });
    expect(change.status()).toBe(200);
  });
}

export async function deleteView(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
  viewId: string,
): Promise<void> {
  await asUser(request, actor, async (headers) => {
    const deletion = await request.delete(`${viewsUrl(workspace)}/${viewId}`, { headers });
    expect(deletion.status()).toBe(204);
  });
}

/** Creates a folder in a project, at its root or in another folder, and returns its ID. */
export async function createFolder(
  request: APIRequestContext,
  { id }: Workspace,
  owner: Account,
  projectId: string,
  data: Schemas["TreeServiceCreateFolderBody"],
): Promise<string> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/projects/${projectId}/folders`;
    const creation = await request.post(url, { headers, data });
    expect(creation.status()).toBe(201);
    const folder: { id: string } = await creation.json();
    return folder.id;
  });
}

/** Puts a folder or list into another folder. */
export async function moveNode(
  request: APIRequestContext,
  { id }: Workspace,
  owner: Account,
  kind: "folder" | "list",
  nodeId: string,
  parentId: string,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${id}`;
    const tree: Schemas["v1Tree"] = await (await request.get(`${root}/tree`, { headers })).json();
    const updatedAt = tree.nodes.find((node) => node.id === nodeId)?.updatedAt;
    const data = { updatedAt, parentId };
    const move = await request.post(`${root}/${kind}s/${nodeId}/move`, { headers, data });
    expect(move.status()).toBe(200);
  });
}

/** The tabs above the work items, from left to right. */
export function viewTabs(page: Page): Locator {
  return page.getByRole("navigation", { name: /^(Views|Tampilan)$/ }).getByRole("link");
}
