import { expect } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

type Schemas = components["schemas"];
type Workspace = Schemas["v1WorkspaceView"];
export type IntakeForm = Schemas["v1IntakeFormView"];

/** The project whose intake a test uses, and somebody who may do everything there. */
export interface IntakePlace {
  workspace: Workspace;
  owner: Account;
  projectId: string;
}

function inProject({ workspace, projectId }: IntakePlace): string {
  return `${apiUrl}/api/v1/workspaces/${workspace.id}/projects/${projectId}`;
}

/** Creates a form as the owner. */
export async function createIntakeForm(
  request: APIRequestContext,
  place: IntakePlace,
  data: Schemas["IntakeFormServiceCreateIntakeFormBody"],
): Promise<IntakeForm> {
  return asUser(request, place.owner, async (headers) => {
    const creation = await request.post(`${inProject(place)}/intake-forms`, { headers, data });
    expect(creation.status(), await creation.text()).toBe(201);
    return creation.json();
  });
}

/** Changes the form as the owner, from its current state. */
export async function changeIntakeForm(
  request: APIRequestContext,
  place: IntakePlace,
  { id }: IntakeForm,
  changes: Omit<Schemas["IntakeFormServiceUpdateIntakeFormBody"], "updatedAt">,
): Promise<void> {
  await asUser(request, place.owner, async (headers) => {
    const url = `${inProject(place)}/intake-forms/${id}`;
    const { updatedAt }: IntakeForm = await (await request.get(url, { headers })).json();
    const change = await request.patch(url, { headers, data: { ...changes, updatedAt } });
    expect(change.status()).toBe(200);
  });
}

/** The titles of the submitted requests that the owner finds, the newest first. */
export async function readQueue(request: APIRequestContext, place: IntakePlace): Promise<string[]> {
  return asUser(request, place.owner, async (headers) => {
    const list = await request.get(`${inProject(place)}/intake-requests`, { headers });
    const { items }: Schemas["v1ListIntakeRequestsResponse"] = await list.json();
    return items.map(({ title }) => title);
  });
}

/** How many work items the owner finds in the workspace. */
export async function countWorkItems(
  request: APIRequestContext,
  { workspace, owner }: IntakePlace,
): Promise<number> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/work-items`;
    const list = await request.get(url, { headers });
    expect(list.status()).toBe(200);
    const { total }: { total: number } = await list.json();
    return total;
  });
}
