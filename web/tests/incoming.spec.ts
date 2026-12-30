import { expect, test } from "@playwright/test";

import { asUser, createUser } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { createWorkspace } from "./support/workspaces";

for (const text of [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    key: "Work item key",
    issue: "Create credential",
    save: "I saved the credential",
    revoke: "Revoke credential",
    done: "Every action was carried out.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    key: "Kunci item kerja",
    issue: "Buat kredensial",
    save: "Saya sudah menyimpan kredensial",
    revoke: "Cabut kredensial",
    done: "Semua tindakan sudah dilakukan.",
  },
]) {
  test.describe(text.locale, () => {
    test.use({ locale: text.locale });
    test("traces a retried incoming event after revocation", async ({ page, request }) => {
      const owner = await createUser(request, ["user"], "Ari Wijaya");
      const workspace = await createWorkspace(request, owner);
      await planWork(request, workspace, owner, async (planner) => {
        const project = await planner.createProject("Atlas", "ATL");
        const item = await planner.createItem(project, "Release checklist");
        const rules = apiUrl + "/api/v1/workspaces/" + workspace.id + "/automation-rules";
        const rule = await asUser(request, owner, async (headers) => {
          const response = await request.post(rules, {
            headers,
            data: {
              name: "Release",
              enabled: true,
              definition: {
                trigger: { kind: "webhook.received" },
                actions: [{ kind: "comment", text: "Ready" }],
              },
              grants: [
                { permission: "work_item.view", condition: "ALL", target: "" },
                { permission: "comment.create", condition: "ALL", target: "" },
              ],
            },
          });
          expect(response.status()).toBe(201);
          return (await response.json()) as { id: string };
        });
        await page.goto(`/${workspace.slug}/automation/${rule.id}`);
        await submitSignInForm(page, owner, text);
        const button = (name: string) => page.getByRole("button", { name, exact: true });
        await page.getByLabel(text.key, { exact: true }).fill(item.key);
        const issuing = page.waitForResponse("**/incoming");
        await button(text.issue).click();
        const { secret } = (await (await issuing).json()) as { secret: string };
        await button(text.save).click();
        const eventId = "ad79d9a8-243d-4a3e-84d6-cb81318bcb90";
        const send = () =>
          request.post(rules + "/" + rule.id + "/incoming/events", {
            headers: { Authorization: "Bearer " + secret },
            data: { eventId },
          });
        const response = await send();
        expect(response.status()).toBe(200);
        const { runId } = (await response.json()) as { runId: string };
        expect(await (await send()).json()).toEqual({ runId });
        await asUser(request, owner, async (headers) => {
          await expect
            .poll(
              async () => {
                const result = await request.get(
                  apiUrl + "/api/v1/workspaces/" + workspace.id + "/automation-runs/" + runId,
                  { headers },
                );
                return ((await result.json()) as { run: { state: string } }).run.state;
              },
              { timeout: 15000 },
            )
            .toBe("done");
        });
        await button(text.revoke + ": Release").click();
        await button(text.revoke).click();
        await expect(button(text.issue)).toBeVisible();
        expect((await send()).status()).toBe(401);
        await page.goto(`/${workspace.slug}/automation/runs/${runId}`);
        await expect(page.getByText(eventId)).toBeVisible();
        await expect(page.getByText(text.done, { exact: true })).toBeVisible();
      });
    });
  });
}
