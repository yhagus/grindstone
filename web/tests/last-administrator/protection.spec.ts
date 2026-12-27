import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import {
  confirmAction,
  findUser,
  LANGUAGES,
  openPage,
  signInAsAdministrator,
} from "../support/accessManagement";
import { asAdministrator } from "../support/accounts";
import { administrator, apiUrl } from "../support/environment";

// These make the seeded administrator the last active one, so no spec that needs another
// administrator may run beside them. The administrator itself stays as it is.

const USERS_URL = `${apiUrl}/api/v1/users`;

/** Disables the Administrator identity of everyone else, whom earlier specs left behind. */
async function demoteEveryoneElse(request: APIRequestContext): Promise<void> {
  await asAdministrator(request, async (headers) => {
    const holders: components["schemas"]["v1UserView"][] = [];
    let total = 1;
    for (let page = 1; holders.length < total; page += 1) {
      const params = { identity: "administrator", limit: 100, page };
      const response = await request.get(USERS_URL, { headers, params });
      const list: components["schemas"]["v1ListUsersResponse"] = await response.json();
      holders.push(...list.items);
      total = list.total;
    }
    for (const { id, email } of holders) {
      if (email === administrator.email) continue;
      const url = `${USERS_URL}/${id}/identities/administrator`;
      expect((await request.put(url, { headers, data: { enabled: false } })).status()).toBe(200);
    }
  });
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("keeps the last active administrator", async ({ page, request }) => {
      await demoteEveryoneElse(request);
      await signInAsAdministrator(page, administrator, text);

      for (const name of [text.identities, text.administrators]) {
        await openPage(page, name, text);
        const row = await findUser(page, administrator.email, text);
        await confirmAction(row, text.disableAdministrator);
        await expect(row.getByRole("alert")).toHaveText(text.lastAdministrator);
        await expect(row).toContainText(text.administratorEnabled);
      }

      const refusals = await page.evaluate(async (email) => {
        const { $api } = window.useNuxtApp();
        const { data } = await $api.GET("/api/v1/users", { params: { query: { search: email } } });
        const id = data?.items[0]?.id ?? "";
        const answers = [
          await $api.PUT("/api/v1/users/{id}/identities/{identityType}", {
            params: { path: { id, identityType: "administrator" } },
            body: { enabled: false },
          }),
          await $api.PATCH("/api/v1/users/{id}", {
            params: { path: { id } },
            body: { roleIds: [] },
          }),
        ];
        return answers.map(({ error, response }) => [response.status, error?.errorCode]);
      }, administrator.email);
      expect(refusals).toEqual([
        [409, "USER_LAST_ADMINISTRATOR"],
        [409, "USER_LAST_ADMINISTRATOR"],
      ]);

      await page.reload();
      await openPage(page, text.administrators, text);
      const row = await findUser(page, administrator.email, text);
      await expect(row).toContainText(text.administratorEnabled);
    });
  });
}
