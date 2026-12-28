import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { submitSignInForm } from "./support/signIn";
import { createWorkspace } from "./support/workspaces";

test("keeps the same work and search when switching between list and status board", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner, "Atlas");
  await page.goto("/login");
  await submitSignInForm(page, owner);
  await page.getByRole("main").getByRole("link", { name: "Atlas" }).click();
  const items = ["Review copy", "Review layout", "Review icons"].map((title, i) => ({
    id: String(i),
    key: "ATL-" + (i + 1),
    title,
    statusId: i === 1 ? "done" : "open",
    status:
      i === 1
        ? { name: "Done", color: "#208862", effect: "completed" }
        : { name: "Open", color: "#6174df", effect: "not_started" },
    listId: "design",
    projectId: "website",
    editableFields: [],
    transitions: [],
    assignees: [],
    labelIds: [],
  }));
  await page.route("**/api/v1/workspaces/*/work-item-query", (route) => {
    // As the API does: groups only when somebody asks for them, and `group` limits the work items alone.
    const { groupBy, group } = route.request().postDataJSON();
    const groups = [
      { value: "open", count: 2 },
      { value: "done", count: 1 },
    ];
    const found = items.filter(({ statusId }) => group === undefined || statusId === group);
    return route.fulfill({ json: { items: found, total: 3, groups: groupBy ? groups : [] } });
  });
  await page.goto("/" + workspace.slug + "/work-items?search=Review");
  const main = page.getByRole("main");
  await expect(main.getByRole("link", { name: "Review copy" })).toBeVisible();
  await main.getByRole("button", { name: "Board", exact: true }).click();
  await expect(main.getByRole("region", { name: "Open" }).getByRole("link")).toHaveText([
    "Review copy",
    "Review icons",
  ]);
  await expect(main.getByRole("region", { name: "Done" }).getByRole("link")).toHaveText([
    "Review layout",
  ]);
  await expect(main.getByRole("link", { name: "Show my drafts" })).toHaveCSS(
    "color",
    "rgb(11, 104, 203)",
  );
  const active = main.getByText("Active", { exact: true });
  await expect(active).toHaveCSS("background-color", "rgb(240, 241, 255)");
  await expect(active).toHaveCSS("color", "rgb(90, 67, 214)");
  await expect(active).toHaveCSS("border-color", "rgb(217, 218, 255)");
  await expect(main.getByRole("button", { name: "Board", exact: true })).toHaveCSS(
    "border-bottom-color",
    "rgb(32, 32, 32)",
  );
  await expect(page.getByRole("banner")).toHaveCSS("height", "40px");
  await expect(main.getByRole("region", { name: "Done" })).toHaveCSS("width", "264px");
  await expect(main.getByRole("region", { name: "Done" }).getByRole("listitem")).toHaveCSS(
    "border-radius",
    "10px",
  );
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(main.getByRole("region", { name: "Open" })).toHaveCSS("width", "264px");
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
  await expect(page).toHaveURL(/search=Review&view=board/);
  await page.reload();
  await expect(main.getByRole("region", { name: "Open" })).toBeVisible();
  await main.getByRole("button", { name: "List", exact: true }).click();
  await expect(main.getByRole("region", { name: "Open" })).toHaveCount(0);
  await expect(main.getByRole("searchbox")).toHaveValue("Review");
});
