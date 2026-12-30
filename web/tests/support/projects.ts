import { expect } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

type Schemas = components["schemas"];
type Workspace = Schemas["v1WorkspaceView"];
type Workflow = Schemas["v1WorkflowView"];
type Effect = Schemas["v1StatusCategoryView"]["effect"];
export type WorkItem = Schemas["v1WorkItemView"];
export type Cycle = Schemas["v1CycleView"];
export type CycleClosure = Schemas["v1CycleClosure"];
export type Module = Schemas["v1ModuleView"];
export type EstimationScale = Schemas["v1EstimationScaleView"];

/** Statuses of the workflow that `openPlanner()` makes, each with a category of the same effect. */
const STATUSES = {
  Planned: "not_started",
  Doing: "in_progress",
  Done: "completed",
  Dropped: "cancelled",
} as const satisfies Record<string, Effect>;
type StatusName = keyof typeof STATUSES;

export interface PlannedProject {
  id: string;
  identifier: string;
  listId: string;
}

/** Sets up projects and work items in one workspace, as its owner, with a single session. */
export interface Planner {
  /** Creates a project with one list. Without `scale`, it does not estimate. */
  createProject(name: string, identifier: string, scale?: string): Promise<PlannedProject>;
  /**
   * Creates a folder with a list of its own. `project` is the same one, with that list. The folder is at the
   * top of the project or in `parentId`. Roles from above it do not count in a restricted one.
   */
  createFolder(
    project: PlannedProject,
    name: string,
    options?: { parentId?: string; isRestricted?: boolean },
  ): Promise<{ id: string; project: PlannedProject }>;
  /** Finds a scale of the workspace, such as "Fibonacci" that each one starts with. */
  findScale(name: string): Promise<EstimationScale>;
  chooseScale(project: PlannedProject, scale: string | undefined): Promise<void>;
  /**
   * `estimate` is the label of a value of the scale that the project uses. `assignees` are names of
   * members of the workspace.
   */
  createItem(
    project: PlannedProject,
    title: string,
    options?: { estimate?: string; status?: StatusName; assignees?: string[] },
  ): Promise<WorkItem>;
  /** Moves a planned or started work item to the status "Done". */
  finishItem(key: string): Promise<void>;
  /** Moves the work item to the Trash. */
  trashItem(item: WorkItem): Promise<void>;
  /** Moves the work item to the list of `project`, where nothing of it gets lost. */
  moveItem(key: string, project: PlannedProject): Promise<void>;
  readItem(key: string): Promise<WorkItem>;
  /** Plans a cycle from the first to the last day, with these work items. */
  createCycle(
    project: PlannedProject,
    name: string,
    days: [first: string, last: string],
    items?: WorkItem[],
  ): Promise<Cycle>;
  startCycle(project: PlannedProject, cycle: Cycle): Promise<Cycle>;
  addToCycle(project: PlannedProject, cycle: Cycle, items: WorkItem[]): Promise<Cycle>;
  removeFromCycle(project: PlannedProject, cycle: Cycle, item: WorkItem): Promise<void>;
  /** Closes the cycle. Its unfinished work goes to `destination`, if there is one. */
  closeCycle(project: PlannedProject, cycle: Cycle, destination?: Cycle): Promise<CycleClosure>;
  deleteCycle(project: PlannedProject, cycle: Cycle): Promise<void>;
  /** Makes statuses that counted as completed count as in progress. */
  reopenCompletedCategory(): Promise<void>;
  renameCycle(project: PlannedProject, cycle: Cycle, name: string): Promise<Cycle>;
  describeCycle(project: PlannedProject, cycle: Cycle, description: string): Promise<Cycle>;
  allowParallelCycles(project: PlannedProject): Promise<void>;
  /** Creates a module with these work items. The owner of the workspace leads it. */
  createModule(
    project: PlannedProject,
    content: { name: string } & Partial<
      Pick<Module, "description" | "status" | "startDate" | "dueDate" | "links">
    >,
    items?: WorkItem[],
  ): Promise<Module>;
  renameModule(project: PlannedProject, module: Module, name: string): Promise<Module>;
  archiveModule(project: PlannedProject, module: Module): Promise<Module>;
  /** Asks the API to give the work item the estimate, and returns the status and what it refused. */
  tryEstimate(key: string, estimateId: string): Promise<{ status: number; fields: string[] }>;
}

/** Finds the ID of the value with this label. */
export function findEstimate(scale: EstimationScale | undefined, label: string): string {
  const id = scale?.values.find((value) => value.label === label)?.id;
  if (!id) throw new Error(`The scale has no value ${label}.`);
  return id;
}

/** Runs `plan` with a workflow that leads from "Planned" to every other status. */
export async function planWork<Result>(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
  plan: (planner: Planner) => Promise<Result>,
): Promise<Result> {
  return asUser(request, owner, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${workspace.id}`;

    async function read<Answer>(path: string): Promise<Answer> {
      const response = await request.get(`${root}/${path}`, { headers });
      expect(response.status()).toBe(200);
      return response.json();
    }

    async function send<Answer>(
      method: "POST" | "PUT" | "PATCH",
      path: string,
      data: object,
    ): Promise<Answer> {
      const response = await request.fetch(`${root}/${path}`, { method, headers, data });
      expect(response.ok(), `${method} ${path}: ${await response.text()}`).toBe(true);
      return response.json();
    }

    async function remove(path: string): Promise<void> {
      const response = await request.delete(`${root}/${path}`, { headers });
      expect(response.ok(), `DELETE ${path}: ${await response.text()}`).toBe(true);
    }

    async function findMemberIds(names: string[]): Promise<string[]> {
      const { items } = await read<Schemas["v1ListMembersResponse"]>("members?limit=100");
      return names.map((name) => {
        const id = items.find(({ user }) => user.name === name)?.user.id;
        if (!id) throw new Error(`The workspace has no member ${name}.`);
        return id;
      });
    }

    async function createWorkflow(): Promise<Workflow> {
      const categories = await read<Schemas["v1StatusCategoryView"][]>("status-categories");
      const statuses = Object.entries(STATUSES).map(([name, effect]) => ({
        name,
        color: "#0880ea",
        categoryId: categories.find((category) => category.effect === effect)?.id,
      }));
      let current = await send<Workflow>("POST", "workflows", { name: "Delivery", statuses });
      const [first, ...others] = current.statuses;
      for (const { id } of others) {
        const { updatedAt } = current;
        const data = { updatedAt, fromStatusId: first?.id, toStatusId: id };
        current = await send("POST", `workflows/${current.id}/transitions`, data);
      }
      current = await send("POST", `workflows/${current.id}/transitions`, {
        updatedAt: current.updatedAt,
        fromStatusId: current.statuses.find(({ name }) => name === "Doing")?.id,
        toStatusId: current.statuses.find(({ name }) => name === "Done")?.id,
      });
      // Nobody has a transition before a role gets it.
      const roles = await read<Schemas["v1ListWorkspaceRolesResponse"]>("roles?limit=100");
      const roleId = roles.items.find(({ name }) => name === "Owner")?.id;
      const changes = current.transitions.map((transition) => ({
        roleId,
        transitionId: transition.id,
        conditions: ["ALL"],
        expectedConditions: [],
      }));
      await send("PUT", `workflows/${current.id}/grants`, { changes });
      return current;
    }
    const existing = await read<{ items: Workflow[] }>("workflows");
    const workflow =
      existing.items.find(({ name }) => name === "Delivery") ?? (await createWorkflow());

    async function changeStatus(item: WorkItem, status: StatusName): Promise<WorkItem> {
      const statusId = workflow.statuses.find(({ name }) => name === status)?.id;
      const { id, statusId: expectedStatusId, updatedAt } = item;
      return send("PATCH", `work-items/${id}`, { updatedAt, expectedStatusId, statusId });
    }

    const planner: Planner = {
      async createProject(name, identifier, scale) {
        const { id, updatedAt } = await send<Schemas["v1ProjectView"]>("POST", "projects", {
          name,
          identifier,
        });
        await send("PATCH", `projects/${id}`, { updatedAt, workflowId: workflow.id });
        const lists = await read<{ items: { id: string }[] }>(`projects/${id}/lists`);
        const project = { id, identifier, listId: lists.items[0]?.id ?? "" };
        if (scale) await planner.chooseScale(project, scale);
        return project;
      },
      async createFolder(project, name, { parentId, isRestricted = false } = {}) {
        const path = `projects/${project.id}`;
        const folder = await send<Schemas["v1NodeView"]>("POST", `${path}/folders`, {
          name,
          parentId,
        });
        if (isRestricted) {
          const { id, updatedAt } = folder;
          await send("PUT", `folders/${id}/restriction`, { updatedAt, restricted: true });
        }
        const data = { name: `List of ${name}`, parentId: folder.id };
        const list = await send<{ id: string }>("POST", `${path}/lists`, data);
        return { id: folder.id, project: { ...project, listId: list.id } };
      },
      async findScale(name) {
        const scales = await read<EstimationScale[]>("estimation-scales");
        const found = scales.find((scale) => scale.name === name);
        if (!found) throw new Error(`The workspace has no scale ${name}.`);
        return found;
      },
      async chooseScale({ id }, scale) {
        const scaleId = scale ? (await planner.findScale(scale)).id : "";
        const { updatedAt } = await read<Schemas["v1WorkItemSettings"]>(
          `projects/${id}/work-item-settings`,
        );
        await send("PUT", `projects/${id}/estimation`, { updatedAt, scaleId });
      },
      async createItem(
        { id, listId },
        title,
        { estimate, status = "Planned", assignees = [] } = {},
      ) {
        const settings = await read<Schemas["v1WorkItemSettings"]>(
          `projects/${id}/work-item-settings`,
        );
        const estimateId = estimate && findEstimate(settings.estimationScale, estimate);
        const item = await send<WorkItem>("POST", "work-items", {
          listId,
          title,
          estimateId,
          assignees: await findMemberIds(assignees),
        });
        return status === "Planned" ? item : changeStatus(item, status);
      },
      async finishItem(key) {
        await changeStatus(await planner.readItem(key), "Done");
      },
      trashItem: ({ id }) => remove(`work-items/${id}`),
      async moveItem(key, { listId }) {
        const { id, updatedAt } = await planner.readItem(key);
        const { revision } = await send<Schemas["v1WorkItemMoveImpact"]>(
          "POST",
          "work-item-moves/preview",
          { listId, itemIds: [id] },
        );
        const items = [{ id, updatedAt }];
        await send("POST", "work-item-moves", { listId, items, revision });
      },
      readItem: (key) => read(`work-item-addresses/${key}`),
      async createCycle({ id }, name, [startDate, endDate], items = []) {
        const path = `projects/${id}/cycles`;
        const cycle = await send<Cycle>("POST", path, { name, startDate, endDate });
        if (items.length === 0) return cycle;
        const itemIds = items.map((item) => item.id);
        return send("POST", `${path}/${cycle.id}/items`, { itemIds });
      },
      startCycle: ({ id }, cycle) => send("POST", `projects/${id}/cycles/${cycle.id}/start`, {}),
      addToCycle: ({ id }, cycle, items) =>
        send("POST", `projects/${id}/cycles/${cycle.id}/items`, {
          itemIds: items.map((item) => item.id),
        }),
      removeFromCycle: ({ id }, cycle, item) =>
        remove(`projects/${id}/cycles/${cycle.id}/items/${item.id}`),
      closeCycle: ({ id }, cycle, destination) =>
        send("POST", `projects/${id}/cycles/${cycle.id}/close`, {
          destinationId: destination?.id,
        }),
      deleteCycle: ({ id }, cycle) => remove(`projects/${id}/cycles/${cycle.id}`),
      async reopenCompletedCategory() {
        const categories = await read<Schemas["v1StatusCategoryView"][]>("status-categories");
        const category = categories.find(({ effect }) => effect === "completed");
        const { id, updatedAt } = category ?? {};
        const data = { updatedAt, isStarted: true, isCompleted: false };
        await send("PATCH", `status-categories/${id}`, data);
      },
      renameCycle: ({ id }, { id: cycleId, updatedAt }, name) =>
        send("PATCH", `projects/${id}/cycles/${cycleId}`, { updatedAt, name }),
      describeCycle: ({ id }, { id: cycleId, updatedAt }, description) =>
        send("PATCH", `projects/${id}/cycles/${cycleId}`, { updatedAt, description }),
      async allowParallelCycles({ id }) {
        const path = `projects/${id}/cycle-settings`;
        const { updatedAt } = await read<Schemas["v1CycleSettings"]>(path);
        await send("PUT", path, { updatedAt, allowsParallelCycles: true });
      },
      async createModule({ id }, content, items = []) {
        const path = `projects/${id}/modules`;
        const module = await send<Module>("POST", path, content);
        if (items.length === 0) return module;
        const itemIds = items.map((item) => item.id);
        return send("POST", `${path}/${module.id}/items`, { itemIds });
      },
      renameModule: ({ id }, { id: moduleId, updatedAt }, name) =>
        send("PATCH", `projects/${id}/modules/${moduleId}`, { updatedAt, name }),
      archiveModule: ({ id }, { id: moduleId, updatedAt }) =>
        send("POST", `projects/${id}/modules/${moduleId}/archive`, { updatedAt }),
      async tryEstimate(key, estimateId) {
        const { id, updatedAt } = await planner.readItem(key);
        const data = { updatedAt, estimateId };
        const response = await request.patch(`${root}/work-items/${id}`, { headers, data });
        const { details = [] }: Partial<Schemas["ErrorResponse"]> = await response.json();
        return { status: response.status(), fields: details.map(({ field }) => field) };
      },
    };
    return plan(planner);
  });
}
