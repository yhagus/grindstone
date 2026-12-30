import { expect } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser, createUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";
import { submitSignInForm } from "./signIn";
import { assignRoles, readRole } from "./workspaceRoles";
import { addMember } from "./workspaces";

type Schemas = components["schemas"];
type Workspace = Schemas["v1WorkspaceView"];
export type IntakeForm = Schemas["v1IntakeFormView"];
export type IntakeRequest = Schemas["v1IntakeRequestView"];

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

/** Adds somebody with the role Member, which includes to submit requests. */
export async function addSubmitter(
  request: APIRequestContext,
  { workspace, owner }: Pick<IntakePlace, "workspace" | "owner">,
): Promise<Account> {
  const submitter = await createUser(request, ["user"], "Ada Lovelace");
  await addMember(request, workspace, owner, submitter);
  const role = await readRole(request, workspace, owner, "Member");
  await assignRoles(request, workspace, owner, submitter, [role]);
  return submitter;
}

/** Signs in with the page in the language of `text` and goes to `path`. */
export async function signInAndOpen(
  page: Page,
  user: Account,
  text: { password: string; signIn: string },
  path: string,
): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  // The session is there once the dashboard is.
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(path);
}

let requestCount = 0;

/** A key of its own for each request, in the form of a UUID. */
function nextRequestKey(): string {
  requestCount += 1;
  const start = Date.now().toString(16).padStart(12, "0").slice(-12);
  return `${start.slice(0, 8)}-${start.slice(8)}-4000-8000-${String(requestCount).padStart(12, "0")}`;
}

/** Submits a request through the form as `submitter`. `answers` are by the labels of the questions. */
export async function submitIntakeRequest(
  request: APIRequestContext,
  place: IntakePlace,
  submitter: Account,
  form: IntakeForm,
  { title, answers = {} }: { title: string; answers?: Record<string, unknown> },
): Promise<IntakeRequest> {
  const data = {
    requestKey: nextRequestKey(),
    title,
    answers: Object.fromEntries(
      form.questions
        .filter(({ label }) => label in answers)
        .map(({ id, label }) => [id, answers[label]]),
    ),
  };
  return asUser(request, submitter, async (headers) => {
    const url = `${inProject(place)}/intake-forms/${form.id}/requests`;
    const submission = await request.post(url, { headers, data });
    expect(submission.status(), await submission.text()).toBe(201);
    return submission.json();
  });
}

/** What the API has of the request now, as the owner reads it. */
export async function readIntakeRequest(
  request: APIRequestContext,
  { workspace, owner }: IntakePlace,
  id: string,
): Promise<IntakeRequest> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/intake-requests/${id}`;
    return (await request.get(url, { headers })).json();
  });
}

/** Decides about the request as the owner, from its current state. */
export async function triageIntakeRequest(
  request: APIRequestContext,
  { workspace, owner }: IntakePlace,
  id: string,
  decision: Omit<Schemas["IntakeReviewServiceTriageIntakeRequestBody"], "updatedAt">,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/intake-requests/${id}`;
    const { updatedAt }: IntakeRequest = await (await request.get(url, { headers })).json();
    const data = { ...decision, updatedAt };
    const answer = await request.post(`${url}/triage`, { headers, data });
    expect(answer.status(), await answer.text()).toBe(200);
  });
}

export async function findFieldId(
  request: APIRequestContext,
  { workspace, owner }: IntakePlace,
  key: string,
): Promise<string> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/custom-fields`;
    const fields: Schemas["v1CustomFieldView"][] = await (
      await request.get(url, { headers })
    ).json();
    return fields.find((field) => field.key === key)?.id ?? `no field ${key}`;
  });
}

/** Moves a list to the Trash as the owner. */
export async function trashList(
  request: APIRequestContext,
  { workspace, owner }: IntakePlace,
  listId: string,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/lists/${listId}`;
    expect((await request.delete(url, { headers })).status()).toBe(204);
  });
}
