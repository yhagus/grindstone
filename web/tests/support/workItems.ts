import { expect } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

type Schemas = components["schemas"];
type NewItem = Omit<Schemas["WorkItemServiceCreateWorkItemBody"], "listId">;
type NewField = Pick<Schemas["v1CustomFieldView"], "key" | "name" | "type"> & {
  config?: { options: readonly { name: string; color: string }[] };
};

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
 * Creates the project ATL with the list Design and the workflow Delivery as the owner, activates `fields` in it
 * and creates what `describeItems` returns, in this order, so that the first is ATL-1.
 */
export async function createWorkplace(
  request: APIRequestContext,
  { id }: Schemas["v1WorkspaceView"],
  owner: Account,
  fields: readonly NewField[],
  describeItems: (choices: Choices) => NewItem[],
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
    const toStatus = (name: string, effect: Schemas["v1StatusCategoryView"]["effect"]) => ({
      name,
      color: "#646464",
      categoryId: categories.find((category) => category.effect === effect)?.id,
    });
    const workflow = await create<Schemas["v1WorkflowView"]>("workflows", {
      name: "Delivery",
      statuses: [
        toStatus("Pending", "not_started"),
        toStatus("Waiting", "not_started"),
        toStatus("Done", "completed"),
      ],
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
    for (const field of fields) customFields.push(await create("custom-fields", field));
    if (customFields.length > 0) {
      const place = `${root}/projects/${project.id}/fields`;
      const { revision } = await read<{ revision: string }>(`projects/${project.id}/fields`);
      const active = customFields.map((field) => ({
        fieldId: field.id,
        isEnabled: true,
        isRequired: false,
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
    for (const item of describeItems(choices)) await create("work-items", { listId, ...item });
    return { ...choices, projectId: project.id, listId };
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
