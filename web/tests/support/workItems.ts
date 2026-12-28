import { expect } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";
import { createWorkspace } from "./workspaces";

type Schemas = components["schemas"];

export type WorkItem = Schemas["v1WorkItemView"];

/** A list in which work items can be created, with what is around it. */
export interface WorkPlace {
  owner: Account;
  workspace: Schemas["v1WorkspaceView"];
  projectId: string;
  listId: string;
}

/** Creates a workspace of `owner` with the project "Website", whose keys start with ATL, and a list in it. */
export async function createWorkPlace(
  request: APIRequestContext,
  owner: Account,
): Promise<WorkPlace> {
  const workspace = await createWorkspace(request, owner, "Atlas");
  const url = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
  return asUser(request, owner, async (headers) => {
    const create = async (path: string, data: object): Promise<string> => {
      const creation = await request.post(`${url}/${path}`, { headers, data });
      expect(creation.status()).toBe(201);
      const { id }: { id: string } = await creation.json();
      return id;
    };
    const categories: { id: string }[] = await (
      await request.get(`${url}/status-categories`, { headers })
    ).json();
    const workflowId = await create("workflows", {
      name: "Delivery",
      statuses: [
        { name: "Pending", color: "#8b8d98", categoryId: categories[1]?.id },
        { name: "Done", color: "#30a46c", categoryId: categories[3]?.id },
      ],
    });
    const project = { name: "Website", identifier: "ATL", workflowId };
    const projectId = await create("projects", project);
    const listId = await create(`projects/${projectId}/lists`, { name: "Design" });
    return { owner, workspace, projectId, listId };
  });
}

/** Creates a work item as the owner of the workspace. The first one has the key ATL-1. */
export async function createWorkItem(
  request: APIRequestContext,
  { owner, workspace, listId }: WorkPlace,
  title: string,
): Promise<WorkItem> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/work-items`;
    const creation = await request.post(url, { headers, data: { listId, title } });
    expect(creation.status()).toBe(201);
    return creation.json();
  });
}

/** Archives the work item as the owner of the workspace. */
export async function archiveWorkItem(
  request: APIRequestContext,
  { owner, workspace }: WorkPlace,
  { id, updatedAt }: WorkItem,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/work-items/${id}/archive`;
    expect((await request.post(url, { headers, data: { updatedAt } })).status()).toBe(200);
  });
}

/** Moves the work item to the Trash and restores it from there, as the owner of the workspace. */
export async function trashAndRestoreWorkItem(
  request: APIRequestContext,
  { owner, workspace }: WorkPlace,
  item: WorkItem,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
    const itemUrl = `${url}/work-items/${item.id}`;
    expect((await request.delete(itemUrl, { headers })).ok()).toBe(true);
    expect((await request.get(itemUrl, { headers })).status()).toBe(404);
    const trash: Schemas["v1ListTrashResponse"] = await (
      await request.get(`${url}/trash`, { headers })
    ).json();
    const deletion = trash.items.find(({ resourceId }) => resourceId === item.id);
    const restoration = await request.post(`${url}/trash/${deletion?.id}/restore`, {
      headers,
      data: {},
    });
    expect(restoration.ok()).toBe(true);
  });
}
