import { expect, test } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

type Schemas = components["schemas"];
type NewItem = Omit<Schemas["WorkItemServiceCreateWorkItemBody"], "listId">;
type NewField = Pick<Schemas["v1CustomFieldView"], "key" | "name" | "type"> & {
  config?: { options: readonly { name: string; color: string }[] };
  isRequired?: boolean;
};

interface NewStatus {
  name: string;
  effect: Schemas["v1StatusCategoryView"]["effect"];
}

const DELIVERY_STATUSES: readonly NewStatus[] = [
  { name: "Pending", effect: "not_started" },
  { name: "Waiting", effect: "not_started" },
  { name: "Done", effect: "completed" },
];

/** What the work items of a test can name, by the names of the choices. */
interface Choices {
  /** Pending and Waiting, in which work can start, and Done. */
  statuses: Record<string, string>;
  priorities: Record<string, string>;
  /** The options of all custom fields. */
  options: Record<string, string>;
  /** The IDs of the members by their email. */
  members: Record<string, string>;
}

interface Workplace extends Choices {
  projectId: string;
  listId: string;
}

/**
 * Runs one step of the preparation, such as one request, without the clock of the test, whose limit is for what
 * the page does. On a busy machine, hundreds of work items take the API longer than that.
 */
async function prepare<Result>(step: () => Promise<Result>): Promise<Result> {
  const startedAt = Date.now();
  const result = await step();
  test.setTimeout(test.info().timeout + Date.now() - startedAt);
  return result;
}

/**
 * Creates the project ATL with the list Design and the workflow Delivery as the owner, activates `fields` in it
 * and creates what `describeItems` returns, in this order, so that the first is ATL-1.
 */
export async function createWorkplace(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  fields: readonly NewField[],
  describeItems: (choices: Choices) => NewItem[],
  statuses: readonly NewStatus[] = DELIVERY_STATUSES,
): Promise<Workplace> {
  return asUser(request, owner, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${id}`;
    async function read<Answer>(path: string): Promise<Answer> {
      const answer = await request.get(`${root}/${path}`, { headers });
      expect(answer.status()).toBe(200);
      return answer.json();
    }
    async function create<Answer>(path: string, data: object): Promise<Answer> {
      const answer = await request.post(`${root}/${path}`, { headers, data });
      expect(answer.status()).toBe(201);
      return answer.json();
    }

    const categories = await read<Schemas["v1StatusCategoryView"][]>("status-categories");
    const toStatus = (name: string, effect: NewStatus["effect"]) => ({
      name,
      color: "#646464",
      categoryId: categories.find((category) => category.effect === effect)?.id,
    });
    const workflow = await create<Schemas["v1WorkflowView"]>("workflows", {
      name: "Delivery",
      statuses: statuses.map(({ name, effect }) => toStatus(name, effect)),
    });
    const project = await create<Schemas["v1ProjectView"]>("projects", {
      name: "Atlas",
      identifier: "ATL",
      workflowId: workflow.id,
      listName: "Design",
    });
    const tree = await read<Schemas["v1Tree"]>("tree");
    const listId = tree.nodes.find(({ name }) => name === "Design")?.id ?? "no list Design";

    const customFields: Schemas["v1CustomFieldView"][] = [];
    for (const { isRequired: _, ...field } of fields) {
      customFields.push(await create("custom-fields", field));
    }
    if (customFields.length > 0) {
      const place = `${root}/projects/${project.id}/fields`;
      const { revision } = await read<{ revision: string }>(`projects/${project.id}/fields`);
      const active = customFields.map((field, index) => ({
        fieldId: field.id,
        isEnabled: true,
        isRequired: fields[index]?.isRequired ?? false,
      }));
      const activation = await request.put(place, { headers, data: { revision, fields: active } });
      expect(activation.status()).toBe(200);
    }

    const members = await read<Schemas["v1ListMembersResponse"]>("members");
    const choices: Choices = {
      statuses: byName(workflow.statuses),
      priorities: byName(await read<Schemas["v1WorkItemPriorityView"][]>("work-item-priorities")),
      options: byName(customFields.flatMap(({ config }) => config.options)),
      members: Object.fromEntries(members.items.map(({ user }) => [user.email, user.id])),
    };
    for (const item of describeItems(choices)) {
      await prepare(() => create("work-items", { listId, ...item }));
    }
    return { ...choices, projectId: project.id, listId };
  });
}

/** Changes a custom field as the owner, from its current state. */
export async function changeCustomField(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  key: string,
  changes: Omit<Schemas["CustomFieldServiceUpdateCustomFieldBody"], "updatedAt">,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/custom-fields`;
    const list = await request.get(url, { headers });
    const fields: Schemas["v1CustomFieldView"][] = await list.json();
    const field = fields.find((each) => each.key === key);
    const data = { ...changes, updatedAt: field?.updatedAt };
    const change = await request.patch(`${url}/${field?.id}`, { headers, data });
    expect(change.status(), await change.text()).toBe(200);
  });
}

/** Deletes a custom field for good, after taking it out of the project, as somebody else would. */
export async function deleteCustomField(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  projectId: string,
  key: string,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${id}`;
    const place = `${root}/projects/${projectId}/fields`;
    const { revision } = await (await request.get(place, { headers })).json();
    const emptied = await request.put(place, { headers, data: { revision, fields: [] } });
    expect(emptied.status()).toBe(200);
    const fields: Schemas["v1CustomFieldView"][] = await (
      await request.get(`${root}/custom-fields`, { headers })
    ).json();
    const field = fields.find((defined) => defined.key === key);
    const deletion = await request.delete(`${root}/custom-fields/${field?.id}`, { headers });
    expect(deletion.status()).toBe(204);
  });
}

function byName(entries: readonly { id: string; name: string }[]): Record<string, string> {
  return Object.fromEntries(entries.map(({ id, name }) => [name, id]));
}

/** Creates one more project with the workflow that the workspace has, and returns the ID of its list. */
export async function createProject(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  name: string,
  identifier: string,
): Promise<string> {
  return asUser(request, owner, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${id}`;
    const workflows: Schemas["v1ListWorkflowsResponse"] = await (
      await request.get(`${root}/workflows`, { headers })
    ).json();
    const listName = `${name} tasks`;
    const data = { name, identifier, workflowId: workflows.items[0]?.id, listName };
    const answer = await request.post(`${root}/projects`, { headers, data });
    expect(answer.status()).toBe(201);
    const tree: Schemas["v1Tree"] = await (await request.get(`${root}/tree`, { headers })).json();
    return tree.nodes.find((node) => node.name === listName)?.id ?? `no list ${listName}`;
  });
}

/** The ID of a project that `user` can open, by its name. */
export async function findProjectId(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  user: Account,
  name: string,
): Promise<string> {
  return asUser(request, user, async (headers) => {
    const answer = await request.get(`${apiUrl}/api/v1/workspaces/${id}/tree`, { headers });
    const { projects }: Schemas["v1Tree"] = await answer.json();
    return projects.find((project) => project.name === name)?.id ?? `no project ${name}`;
  });
}

/** Creates one more list at the root of a project, and returns its ID. */
export async function createList(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  projectId: string,
  name: string,
): Promise<string> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/projects/${projectId}/lists`;
    const answer = await request.post(url, { headers, data: { name } });
    expect(answer.status()).toBe(201);
    const list: { id: string } = await answer.json();
    return list.id;
  });
}

/** Creates a label in the project, and returns its ID. */
export async function createLabel(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  projectId: string,
  name: string,
): Promise<string> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/projects/${projectId}/labels`;
    const answer = await request.post(url, { headers, data: { name, color: "#30a46c" } });
    expect(answer.status()).toBe(201);
    const label: { id: string } = await answer.json();
    return label.id;
  });
}

/** Who may take a transition: the holders of a role, for all work items or only for those assigned to them. */
interface TransitionGrant {
  role: string;
  condition: "ALL" | "ASSIGNED_TO_ME";
}

/** Lets a role, or else the preset one Owner, move work items of the list from one status to another. */
export async function allowTransition(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  listId: string,
  [fromStatusId, toStatusId]: [string | undefined, string | undefined],
  grant: TransitionGrant = { role: "Owner", condition: "ALL" },
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${id}`;
    const list = await request.get(`${root}/lists/${listId}/workflow`, { headers });
    const { workflow } = await list.json();
    const url = `${root}/workflows/${workflow.id}`;
    const data = { updatedAt: workflow.updatedAt, fromStatusId, toStatusId };
    const isThere = workflow.transitions.some(
      (step: Schemas["v1WorkflowView"]["transitions"][number]) =>
        step.fromStatusId === fromStatusId && step.toStatusId === toStatusId,
    );
    const creation = isThere ? list : await request.post(`${url}/transitions`, { headers, data });
    expect(creation.status()).toBe(200);
    const answer = await creation.json();
    const { transitions }: Schemas["v1WorkflowView"] = isThere ? workflow : answer;

    const roles = await request.get(`${root}/roles?limit=100`, { headers });
    const { items }: Schemas["v1ListWorkspaceRolesResponse"] = await roles.json();
    const change = {
      roleId: items.find(({ name }) => name === grant.role)?.id,
      transitionId: transitions.find(
        (step) => step.fromStatusId === fromStatusId && step.toStatusId === toStatusId,
      )?.id,
      conditions: [grant.condition],
      expectedConditions: [],
    };
    const granting = await request.put(`${url}/grants`, { headers, data: { changes: [change] } });
    expect(granting.status()).toBe(200);
  });
}

/** Makes the transition ask for the standard field, such as `due_date`, before a work item takes it. */
export async function requireField(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  listId: string,
  [fromStatusId, toStatusId]: [string | undefined, string | undefined],
  key: string,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${id}`;
    const answer = await request.get(`${root}/lists/${listId}/workflow`, { headers });
    const { workflow }: { workflow: Schemas["v1WorkflowView"] } = await answer.json();
    const transitionId = workflow.transitions.find(
      (step) => step.fromStatusId === fromStatusId && step.toStatusId === toStatusId,
    )?.id;
    const url = `${root}/workflows/${workflow.id}/transitions/${transitionId}/requirements`;
    const data = { updatedAt: workflow.updatedAt, requirements: [{ kind: "field", key }] };
    expect((await request.put(url, { headers, data })).status()).toBe(200);
  });
}

/** How many work items `createManyWorkItems()` asks the API for at the same time. */
const CREATED_AT_ONCE = 10;

/** Creates many work items quickly. Which of them gets which key is up to chance. */
export async function createManyWorkItems(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  items: readonly Schemas["WorkItemServiceCreateWorkItemBody"][],
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/work-items`;
    for (let start = 0; start < items.length; start += CREATED_AT_ONCE) {
      const batch = items.slice(start, start + CREATED_AT_ONCE);
      const answers = await prepare(() =>
        Promise.all(batch.map((data) => request.post(url, { headers, data }))),
      );
      expect(answers.map((answer) => answer.status())).toEqual(batch.map(() => 201));
    }
  });
}

/** Changes the work item with the key as somebody else would while a page is open. */
export async function changeWorkItem(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  actor: Account,
  key: string,
  changes: Omit<Schemas["WorkItemServiceUpdateWorkItemBody"], "updatedAt">,
): Promise<void> {
  await asUser(request, actor, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${id}`;
    const answer = await request.get(`${root}/work-item-addresses/${key}`, { headers });
    const item: Schemas["v1WorkItemView"] = await answer.json();
    const data = { ...changes, updatedAt: item.updatedAt };
    const change = await request.patch(`${root}/work-items/${item.id}`, { headers, data });
    expect(change.status()).toBe(200);
  });
}

/** What the API has of the work item with the key now, as `actor` finds it. */
export async function readWorkItem(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  actor: Account,
  key: string,
): Promise<Schemas["v1WorkItemView"]> {
  return asUser(request, actor, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/work-item-addresses/${key}`;
    const answer = await request.get(url, { headers });
    expect(answer.status()).toBe(200);
    return answer.json();
  });
}

/** Creates one more work item, as somebody else would while a page is open. */
export async function createWorkItem(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  item: Schemas["WorkItemServiceCreateWorkItemBody"],
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${id}/work-items`;
    expect((await request.post(url, { headers, data: item })).status()).toBe(201);
  });
}

/**
 * Turns the wheel once and waits until the page has moved and drawn what is there now. On a busy machine, several
 * turns would otherwise add up to a jump over rows that nobody sees.
 */
async function scrollDown(page: Page): Promise<void> {
  const before = await page.evaluate(() => window.scrollY);
  await page.mouse.wheel(0, 300);
  await page.waitForFunction((from) => {
    const { scrollHeight } = document.documentElement;
    return window.scrollY !== from || window.scrollY + window.innerHeight >= scrollHeight - 1;
  }, before);
  await page.evaluate(
    () =>
      new Promise((resolve) => {
        requestAnimationFrame(() => requestAnimationFrame(resolve));
      }),
  );
}

/**
 * Scrolls a List from the top until `last` is there, as somebody with a wheel does, and returns each text of
 * `shown` in the order in which it appeared. Only the rows near the screen are on the page. None of them is there
 * twice, and none comes again at another position further down.
 */
export async function scrollThrough(page: Page, shown: Locator, last: string): Promise<string[]> {
  const positions = new Map<string, string | undefined>();
  const loading = page.getByRole("main").getByRole("table").getByRole("status");
  await page.evaluate(() => window.scrollTo(0, 0));
  await expect(async () => {
    const rows = await shown.evaluateAll((elements: HTMLElement[]) =>
      elements.map((element) => ({
        text: element.innerText,
        position: element.closest("[aria-rowindex]")?.getAttribute("aria-rowindex") ?? undefined,
      })),
    );
    expect(new Set(rows.map(({ text }) => text)).size).toBe(rows.length);
    expect(rows.length).toBeLessThan(80);
    for (const { text, position } of rows) {
      expect(positions.has(text) ? positions.get(text) : position).toBe(position);
      positions.set(text, position);
    }
    // What loads below the last row comes in above the next group, where nobody would see it any more.
    expect(await loading.count()).toBe(0);
    await scrollDown(page);
    expect([...positions.keys()]).toContain(last);
  }).toPass({ intervals: [30], timeout: 30_000 });
  return [...positions.keys()];
}
