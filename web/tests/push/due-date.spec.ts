import { expect, test } from "@playwright/test";

import { createUser } from "../support/accounts";
import { openLive } from "../support/boards";
import { createTeam, INBOX_LANGUAGES, inboxOf } from "../support/inbox";
import { SETTINGS_LANGUAGES } from "../support/notificationSettings";
import { createWorkItem } from "../support/workItems";

// The settings of this group make the worker look for due dates every second instead of every minute.

const DAY_MS = 86_400_000;

for (const [index, { due }] of SETTINGS_LANGUAGES.entries()) {
  const text = INBOX_LANGUAGES[index] ?? INBOX_LANGUAGES[0];
  test(`the inbox names an approaching due date in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const team = await createTeam(request, {
      ada: await createUser(request, ["user"], "Ada Lovelace"),
      ben: await createUser(request, ["user"], "Ben Carter"),
      cem: await createUser(request, ["user"], "Cem Demir"),
    });
    const { workspace, ada, ben, listId, members } = team;
    const { page } = await openLive(browser, ben, `/${workspace.slug}/inbox`, text);
    const tomorrow = new Date(Date.now() + DAY_MS);
    await createWorkItem(request, workspace, ada, {
      listId,
      title: "Ship it",
      assignees: [members[ben.email] ?? ""],
      dueDate: tomorrow.toISOString().slice(0, "2026-12-31".length),
    });

    const row = inboxOf(page, text).row("ATL-1: Ship it");
    const year = tomorrow.getUTCFullYear();
    const day = tomorrow.getUTCDate();
    await expect(row).toContainText(new RegExp(`${due}${day} \\p{L}+ ${year}`, "u"), {
      timeout: 15_000,
    });
  });
}
