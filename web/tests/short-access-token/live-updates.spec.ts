import { expect, test } from "@playwright/test";

import { createUser } from "../support/accounts";
import { expectSubscribed, watchLiveLine } from "../support/liveUpdates";
import { submitSignInForm } from "../support/signIn";
import { changeWorkItem, createWorkplace } from "../support/workItems";
import { createWorkspace } from "../support/workspaces";

// These need an API with ACCESS_TOKEN_TTL=3s, as those in session-expiry.spec.ts do.

test("keeps the live connection while access tokens come and go", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { listId } = await createWorkplace(request, workspace, owner, [], () => [
    { title: "Sign in fails" },
  ]);
  const line = await watchLiveLine(page);
  await page.goto(`/${workspace.slug}/lists/${listId}`);
  await submitSignInForm(page, owner);
  await expectSubscribed(line);

  const countAuthentications = () =>
    line.sent.filter((message) => message.includes('"authenticate"')).length;
  await expect.poll(countAuthentications, { timeout: 15_000 }).toBeGreaterThanOrEqual(4);
  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });

  await expect(page.getByRole("main").locator("[data-item-id]")).toHaveText(["Sign in is slow"]);
  expect(line.addresses).toHaveLength(1);
});
