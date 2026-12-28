import { expect, test } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { openLive } from "./support/boards";
import { findFaintParts } from "./support/contrast";
import { PHONE, smallTargets } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { addMemberWith, assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

const JANUARY: [string, string] = ["2027-01-04", "2027-01-15"];
const FEBRUARY: [string, string] = ["2027-02-01", "2027-02-12"];
const MARCH: [string, string] = ["2027-03-01", "2027-03-12"];

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    regions: {
      progress: "Progress",
      workload: "Workload",
      scope: "Scope changes",
      results: "Results",
      items: "Work items",
    },
    live: "Counts the work items of the cycle that you may view, without the archived ones.",
    recorded: /^Counts the work items as they were when the cycle was closed/,
    counts: ["Completed2", "In progress1", "Not started0", "Cancelled0"],
    shared: /A work item with several assignees counts for each of them\./,
    workload: [
      /^Ada Lovelace\s*2 work items\s*Completed: 1\s*In progress: 1\s*Points: 3 of 8 completed$/,
      /^Alan Turing\s*1 work item\s*In progress: 1\s*Points: 0 of 5 completed$/,
      /^Nobody assigned\s*1 work item\s*Completed: 1\s*Without an estimate: 1$/,
    ],
    scope: [
      /^At the start\s*3 work items\s*Points: 10$/,
      /^Added since\s*1 work item\s*Points: 0$/,
      /^Removed since\s*1 work item\s*Points: 2$/,
    ],
    added: "Added since",
    removed: "Removed since",
    close: "Close cycle",
    question: "Close January?",
    unfinished: "1 work item that you may view is unfinished.",
    irreversible: /^You cannot undo this\./,
    destination: "Transfer unfinished work to",
    choices: [
      "Choose",
      "No cycle, leave it as it is",
      "February (1 Feb 2027 to 12 Feb 2027, Planned)",
    ],
    missing: "Choose what happens to the unfinished work.",
    outcome: "January is closed. 1 work item moved to February.",
    closed: "Closed",
    transferredTo: "Unfinished work went to",
    results: [
      /^WEB-4\s*Fix the typos\s*Done\s*Added after the start\s*Category: Completed$/,
      /^WEB-2\s*Take the photos\s*Doing\s*Transferred\s*Category: Started · Estimate: 5 · Assignees: Ada Lovelace, Alan Turing$/,
      /^WEB-1\s*Write the copy\s*Done\s*Category: Completed · Estimate: 3 · Assignees: Ada Lovelace$/,
    ],
    addItems: "Add work items",
    edit: "Edit cycle",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    regions: {
      progress: "Kemajuan",
      workload: "Beban kerja",
      scope: "Perubahan cakupan",
      results: "Hasil",
      items: "Item kerja",
    },
    live: "Menghitung item kerja dalam siklus ini yang dapat Anda lihat, tanpa yang diarsipkan.",
    recorded: /^Menghitung item kerja seperti keadaannya saat siklus ditutup/,
    counts: ["Selesai2", "Sedang berjalan1", "Belum dimulai0", "Dibatalkan0"],
    shared: /Item kerja dengan beberapa penerima tugas dihitung untuk masing-masing\./,
    workload: [
      /^Ada Lovelace\s*2 item kerja\s*Selesai: 1\s*Sedang berjalan: 1\s*Poin: 3 dari 8 selesai$/,
      /^Alan Turing\s*1 item kerja\s*Sedang berjalan: 1\s*Poin: 0 dari 5 selesai$/,
      /^Belum ditugaskan\s*1 item kerja\s*Selesai: 1\s*Tanpa estimasi: 1$/,
    ],
    scope: [
      /^Saat dimulai\s*3 item kerja\s*Poin: 10$/,
      /^Ditambahkan sesudahnya\s*1 item kerja\s*Poin: 0$/,
      /^Dikeluarkan sesudahnya\s*1 item kerja\s*Poin: 2$/,
    ],
    added: "Ditambahkan sesudahnya",
    removed: "Dikeluarkan sesudahnya",
    close: "Tutup siklus",
    question: "Tutup January?",
    unfinished: "1 item kerja yang dapat Anda lihat belum selesai.",
    irreversible: /^Ini tidak dapat Anda urungkan\./,
    destination: "Pindahkan pekerjaan yang belum selesai ke",
    choices: [
      "Pilih",
      "Tidak ke siklus mana pun, biarkan apa adanya",
      "February (1 Feb 2027 sampai 12 Feb 2027, Direncanakan)",
    ],
    missing: "Pilih apa yang terjadi dengan pekerjaan yang belum selesai.",
    outcome: "January sudah ditutup. 1 item kerja dipindahkan ke February.",
    closed: "Ditutup",
    transferredTo: "Pekerjaan yang belum selesai dipindahkan ke",
    results: [
      /^WEB-4\s*Fix the typos\s*Done\s*Ditambahkan setelah dimulai\s*Kategori: Completed$/,
      /^WEB-2\s*Take the photos\s*Doing\s*Dipindahkan\s*Kategori: Started · Estimasi: 5 · Penerima tugas: Ada Lovelace, Alan Turing$/,
      /^WEB-1\s*Write the copy\s*Done\s*Kategori: Completed · Estimasi: 3 · Penerima tugas: Ada Lovelace$/,
    ],
    addItems: "Tambahkan item kerja",
    edit: "Ubah siklus",
  },
] as const;

function region(page: Page, name: string): Locator {
  return page.getByRole("region", { name, exact: true });
}

function countsOf(page: Page, name = "Progress"): Locator {
  return region(page, name).locator("dl > div");
}

async function closeInDialog(page: Page, choice: string): Promise<void> {
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("combobox").selectOption({ label: choice });
  await dialog.getByRole("button", { name: "Close cycle" }).click();
}

/** An active cycle with a completed and an unfinished work item, and two later ones. */
async function planJanuary(request: APIRequestContext, owner: Account) {
  const workspace = await createWorkspace(request, owner);
  const plan = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    const copy = await planner.createItem(website, "Write the copy", { status: "Done" });
    const photos = await planner.createItem(website, "Take the photos", { status: "Doing" });
    const planned = await planner.createCycle(website, "January", JANUARY, [copy, photos]);
    const january = await planner.startCycle(website, planned);
    const february = await planner.createCycle(website, "February", FEBRUARY);
    const march = await planner.createCycle(website, "March", MARCH);
    return { website, copy, photos, january, february, march };
  });
  return { workspace, ...plan, path: `/${workspace.slug}/projects/WEB/cycles/${plan.january.id}` };
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("closes a cycle and carries its unfinished work into the next one", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"], "Grace Hopper");
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const alan = await createUser(request, ["user"], "Alan Turing");
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, ada, ["folder.view", "work_item.view"]);
      await addMemberWith(request, workspace, owner, alan, ["folder.view", "work_item.view"]);
      const january = await planWork(request, workspace, owner, async (planner) => {
        const website = await planner.createProject("Website", "WEB", "Fibonacci");
        const copy = await planner.createItem(website, "Write the copy", {
          status: "Done",
          estimate: "3",
          assignees: ["Ada Lovelace"],
        });
        const photos = await planner.createItem(website, "Take the photos", {
          status: "Doing",
          estimate: "5",
          assignees: ["Ada Lovelace", "Alan Turing"],
        });
        const prices = await planner.createItem(website, "Write the prices", { estimate: "2" });
        const typos = await planner.createItem(website, "Fix the typos", { status: "Done" });
        await planner.createCycle(website, "February", FEBRUARY);
        const items = [copy, photos, prices];
        const cycle = await planner.createCycle(website, "January", JANUARY, items);
        await planner.startCycle(website, cycle);
        await planner.addToCycle(website, cycle, [typos]);
        await planner.removeFromCycle(website, cycle, prices);
        return cycle;
      });
      await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
      await submitSignInForm(page, owner, text);

      const { regions } = text;
      const progress = region(page, regions.progress);
      await expect(progress.getByText(text.live)).toBeVisible();
      await expect(countsOf(page, regions.progress).first()).toHaveText(text.counts[0]);
      const workload = region(page, regions.workload);
      await expect(workload.getByText(text.shared)).toBeVisible();
      const shares = workload.getByRole("listitem").filter({ has: page.locator("p") });
      await expect(shares).toHaveText([...text.workload]);
      const scope = region(page, regions.scope);
      await expect(scope.locator("dl > div")).toHaveText([...text.scope]);
      const added = scope.getByRole("list", { name: text.added });
      await expect(added.getByRole("link")).toHaveText(["WEB-4: Fix the typos"]);
      const removed = scope.getByRole("list", { name: text.removed });
      await expect(removed.getByRole("link")).toHaveText(["WEB-3: Write the prices"]);

      await page.getByRole("button", { name: text.close }).click();
      const dialog = page.getByRole("dialog", { name: text.question });
      await expect(dialog.getByText(text.irreversible)).toBeVisible();
      await expect(dialog.getByText(text.unfinished)).toBeVisible();
      const destination = dialog.getByRole("combobox", { name: text.destination });
      await expect(destination.locator("option")).toHaveText([...text.choices]);
      await dialog.getByRole("button", { name: text.close }).click();
      await expect(destination).toHaveAccessibleDescription(text.missing);
      await destination.selectOption({ label: text.choices[2] });
      await dialog.getByRole("button", { name: text.close }).click();
      await expect(page.getByText(text.outcome)).toBeVisible();
      await expect(page.getByRole("heading", { name: "January", level: 1 })).toBeFocused();

      await expect(progress.getByText(text.recorded)).toBeVisible();
      await expect(shares).toHaveText([...text.workload]);
      await expect(scope.locator("dl > div")).toHaveText([...text.scope]);
      const results = region(page, regions.results);
      await expect(results.getByRole("listitem")).toHaveText([...text.results]);
      await expect(region(page, regions.items)).toHaveCount(0);
      await expect(page.getByRole("button", { name: text.edit })).toHaveCount(0);
      await expect(page.getByRole("button", { name: text.close })).toHaveCount(0);
      await expect(page.getByRole("term").filter({ hasText: text.closed })).toBeVisible();
      await expect(page.getByRole("term").filter({ hasText: text.transferredTo })).toBeVisible();

      await page.getByRole("main").getByRole("link", { name: "February" }).click();
      await expect(page.getByRole("heading", { name: "February", level: 1 })).toBeVisible();
      const items = region(page, regions.items);
      await expect(items.getByRole("link")).toHaveText(["Take the photos"]);
    });
  });
}

test("says in a second tab what the first one did", async ({ page, context, request }) => {
  const owner = await createUser(request, ["user"]);
  const { path } = await planJanuary(request, owner);
  await page.goto(path);
  await submitSignInForm(page, owner);
  await expect(page.getByRole("button", { name: "Close cycle" })).toBeVisible();
  const [second, third] = [await context.newPage(), await context.newPage()];
  for (const tab of [second, third]) {
    // The user can be faster than the message about the closure. No message arrives here.
    await tab.routeWebSocket(/\/api\/v1\/live/, () => undefined);
    await tab.goto(path);
    await tab.getByRole("button", { name: "Close cycle" }).click();
  }

  await page.getByRole("button", { name: "Close cycle" }).click();
  await closeInDialog(page, "February (1 Feb 2027 to 12 Feb 2027, Planned)");
  const outcome = "January is closed. 1 work item moved to February.";
  await expect(page.getByText(outcome)).toBeVisible();

  await closeInDialog(second, "February (1 Feb 2027 to 12 Feb 2027, Planned)");
  await expect(second.getByText(outcome)).toBeVisible();
  await closeInDialog(third, "March (1 Mar 2027 to 12 Mar 2027, Planned)");
  await expect(
    third.getByText(
      "Nothing was changed, because somebody already transferred the unfinished work to another cycle. This page now shows which one.",
    ),
  ).toBeVisible();
  for (const tab of [page, second, third]) {
    await expect(region(tab, "Results").getByRole("listitem")).toHaveText([
      /^WEB-2\s*Take the photos\s*Doing\s*Transferred/,
      /^WEB-1\s*Write the copy\s*Done/,
    ]);
    await expect(tab.getByRole("main").getByRole("link", { name: "February" })).toBeVisible();
  }

  await second.getByRole("main").getByRole("link", { name: "February" }).click();
  await expect(region(second, "Work items").getByRole("link")).toHaveText(["Take the photos"]);
});

test("ends the question about a cycle that somebody else closes", async ({ browser, request }) => {
  const owner = await createUser(request, ["user"]);
  const { workspace, website, january, february, path } = await planJanuary(request, owner);
  const text = { locale: "en-US", password: "Password", signIn: "Sign in" };
  const { page } = await openLive(browser, owner, path, text);
  await page.getByRole("button", { name: "Close cycle" }).click();
  await expect(page.getByRole("dialog").getByRole("combobox")).toBeVisible();

  await planWork(request, workspace, owner, (planner) =>
    planner.closeCycle(website, january, february),
  );
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Somebody closed January in the meantime.")).toBeVisible();
  await expect(region(page, "Results").getByRole("listitem")).toHaveCount(2);
  await expect(page.getByRole("main").getByRole("link", { name: "February" })).toBeVisible();
  await expect(page.locator("body")).not.toBeFocused();
});

test("keeps the numbers of a closed cycle when a category counts otherwise", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const { workspace, website, january, february, path } = await planJanuary(request, owner);
  await planWork(request, workspace, owner, async (planner) => {
    await planner.closeCycle(website, january, february);
    const typos = await planner.createItem(website, "Fix the typos", { status: "Done" });
    await planner.addToCycle(website, february, [typos]);
    await planner.startCycle(website, february);
  });
  const livePath = `/${workspace.slug}/projects/WEB/cycles/${february.id}`;
  await page.goto(livePath);
  await submitSignInForm(page, owner);
  const before = ["Completed1", "In progress1", "Not started0", "Cancelled0"];
  await expect(countsOf(page)).toHaveText(before);

  await planWork(request, workspace, owner, (planner) => planner.reopenCompletedCategory());
  await page.reload();
  await expect(countsOf(page)).toHaveText([
    "Completed0",
    "In progress2",
    "Not started0",
    "Cancelled0",
  ]);
  await page.goto(path);
  await expect(countsOf(page)).toHaveText(before);
});

test("counts for somebody who reaches only a folder what they may view", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const guest = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const plan = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    const folder = await planner.createFolder(website, "Copy");
    const items = [
      await planner.createItem(folder.project, "Write the copy", { status: "Done" }),
      await planner.createItem(website, "Take the photos", { status: "Done" }),
      await planner.createItem(website, "Write the prices", { status: "Done" }),
    ];
    const january = await planner.createCycle(website, "January", JANUARY, items);
    await planner.startCycle(website, january);
    await planner.closeCycle(website, january);
    return { folder, website, january };
  });
  await addMember(request, workspace, owner, guest);
  const permissions = ["folder.view", "work_item.view", "work_item.view_field"] as const;
  const role = await createRole(request, workspace, owner, "Copywriter", [...permissions]);
  await assignRoles(request, workspace, owner, guest, [role], plan.folder.id);
  const cycles = `/${workspace.slug}/projects`;

  await page.goto(`${cycles}/${plan.website.id}/cycles/${plan.january.id}`);
  await submitSignInForm(page, guest);
  await expect(countsOf(page).first()).toHaveText("Completed1");
  await expect(region(page, "Results").getByRole("link")).toHaveText(["Write the copy"]);
  await expect(
    region(page, "Scope changes").getByText("1 work item", { exact: true }),
  ).toBeVisible();
  await expect(page.getByText("Write the prices")).toHaveCount(0);

  await page.context().clearCookies();
  await page.goto(`${cycles}/WEB/cycles/${plan.january.id}`);
  await submitSignInForm(page, owner);
  await expect(countsOf(page).first()).toHaveText("Completed3");
});

test("says how many of the moved work items somebody may not view", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const planner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { folder, january } = await planWork(request, workspace, owner, async (work) => {
    const website = await work.createProject("Website", "WEB");
    const branch = await work.createFolder(website, "Copy");
    const items = [
      await work.createItem(branch.project, "Write the copy"),
      await work.createItem(website, "Take the photos"),
      await work.createItem(website, "Write the prices"),
    ];
    const cycle = await work.createCycle(website, "January", JANUARY, items);
    await work.startCycle(website, cycle);
    await work.createCycle(website, "February", FEBRUARY);
    return { folder: branch, january: cycle };
  });
  await addMemberWith(request, workspace, owner, planner, ["folder.view", "cycle.manage"]);
  const permissions = ["folder.view", "work_item.view", "work_item.view_field"] as const;
  const role = await createRole(request, workspace, owner, "Copywriter", [...permissions]);
  await assignRoles(request, workspace, owner, planner, [role], folder.id);

  await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
  await submitSignInForm(page, planner);
  await page.getByRole("button", { name: "Close cycle" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByText("1 work item that you may view is unfinished.")).toBeVisible();
  await expect(
    dialog.getByText("Unfinished work items that you may not view are transferred too."),
  ).toBeVisible();
  await dialog.getByRole("combobox").selectOption({ index: 2 });
  await dialog.getByRole("button", { name: "Close cycle" }).click();
  await expect(
    page.getByText(
      "January is closed. 3 work items moved to February. You may not view 2 of them.",
    ),
  ).toBeVisible();
});

test("transfers later, once there is a cycle that can take the work", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const plan = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    const photos = await planner.createItem(website, "Take the photos");
    const typos = await planner.createItem(website, "Fix the typos");
    const prices = await planner.createItem(website, "Write the prices");
    const items = [photos, typos, prices];
    const january = await planner.createCycle(website, "January", JANUARY, items);
    await planner.startCycle(website, january);
    return { website, typos, january };
  });
  await page.goto(`/${workspace.slug}/projects/WEB/cycles/${plan.january.id}`);
  await submitSignInForm(page, owner);
  const dialog = page.getByRole("dialog");
  await page.getByRole("button", { name: "Close cycle" }).click();
  await expect(
    dialog.getByText("This project has no later cycle that could take the unfinished work."),
  ).toBeVisible();
  await expect(dialog.getByRole("link", { name: "Plan a cycle first" })).toHaveAttribute(
    "href",
    `/${workspace.slug}/projects/WEB/cycles`,
  );
  await dialog.getByRole("button", { name: "Close cycle" }).click();
  await expect(
    page.getByText(
      "January is closed. The unfinished work was not transferred. You can still do that.",
    ),
  ).toBeVisible();

  const february = await planWork(request, workspace, owner, async (planner) => {
    await planner.trashItem(plan.typos);
    await planner.createCycle(plan.website, "March", MARCH);
    // The results stay as they were at the closure.
    await planner.finishItem("WEB-3");
    return planner.createCycle(plan.website, "February", FEBRUARY);
  });
  await page.getByRole("button", { name: "Transfer unfinished work" }).click();
  await expect(
    dialog.getByText("3 work items that you may view were unfinished at the closure."),
  ).toBeVisible();
  const destination = dialog.getByRole("combobox", { name: "Transfer unfinished work to" });
  await destination.selectOption({ label: "February (1 Feb 2027 to 12 Feb 2027, Planned)" });
  await planWork(request, workspace, owner, (planner) =>
    planner.deleteCycle(plan.website, february),
  );
  await dialog.getByRole("button", { name: "Transfer", exact: true }).click();
  await expect(destination).toHaveAccessibleDescription(
    "Nothing was changed, because that cycle can no longer take the work. It may be closed or deleted, or it no longer starts later. Choose again.",
  );
  await expect(destination).toBeFocused();
  await destination.selectOption({ label: "March (1 Mar 2027 to 12 Mar 2027, Planned)" });
  await dialog.getByRole("button", { name: "Transfer", exact: true }).click();
  await expect(
    page.getByText(
      "1 work item moved to March. 2 work items stayed behind, because they are finished by now, archived, in the Trash, in another project or in another active cycle.",
    ),
  ).toBeVisible();
  const results = region(page, "Results");
  await expect(results.getByRole("listitem")).toHaveText([
    /^WEB-3\s*Write the prices\s*Planned/,
    /^WEB-2\s*Fix the typos\s*Planned\s*In the Trash now/,
    /^WEB-1\s*Take the photos\s*Planned\s*Transferred/,
  ]);
  await expect(results.getByRole("link")).toHaveText(["Write the prices", "Take the photos"]);
  await expect(page.getByRole("button", { name: "Transfer unfinished work" })).toHaveCount(0);
});

test("names a work item in the Trash among the scope changes without a link", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const { workspace, website, copy, photos, january, path } = await planJanuary(request, owner);
  await planWork(request, workspace, owner, async (planner) => {
    await planner.removeFromCycle(website, january, copy);
    await planner.removeFromCycle(website, january, photos);
    await planner.closeCycle(website, january);
    await planner.trashItem(copy);
  });
  await page.goto(path);
  await submitSignInForm(page, owner);

  const removed = region(page, "Scope changes").getByRole("list", { name: "Removed since" });
  await expect(removed.getByRole("listitem")).toHaveText([
    /^WEB-1: Write the copy\s*· In the Trash now$/,
    "WEB-2: Take the photos",
  ]);
  await expect(removed.getByRole("link")).toHaveText(["WEB-2: Take the photos"]);
});

for (const theme of ["light", "dark"] as const) {
  test(`fits the closure of a cycle on a phone in the ${theme} theme`, async ({
    page,
    request,
  }) => {
    const owner = await createUser(request, ["user"], "Grace Hopper");
    const workspace = await createWorkspace(request, owner);
    const january = await planWork(request, workspace, owner, async (planner) => {
      const website = await planner.createProject("Website", "WEB", "Hours");
      const mine = { estimate: "0.5", assignees: ["Grace Hopper"] };
      const copy = await planner.createItem(website, "Write the copy", { ...mine, status: "Done" });
      const photos = await planner.createItem(website, "Take the photos", {
        ...mine,
        status: "Doing",
      });
      const typos = await planner.createItem(website, "Fix the typos", { status: "Dropped" });
      const cycle = await planner.createCycle(website, "January", JANUARY, [copy, typos]);
      await planner.createCycle(website, "February", FEBRUARY);
      await planner.startCycle(website, cycle);
      await planner.addToCycle(website, cycle, [photos]);
      await planner.removeFromCycle(website, cycle, typos);
      return cycle;
    });
    await savePreferences(request, owner, { theme });
    await page.setViewportSize(PHONE);
    await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
    await submitSignInForm(page, owner);
    await expect(region(page, "Workload").getByText("Grace Hopper")).toBeVisible();
    const readWidth = () => page.evaluate(() => document.documentElement.scrollWidth);
    expect(await readWidth()).toBe(320);
    // The outline shows for somebody who uses the keyboard.
    await page.keyboard.press("Tab");
    await page.getByRole("button", { name: "Close cycle" }).focus();
    expect(await findFaintParts(page, "main")).toEqual([]);

    await page.getByRole("button", { name: "Close cycle" }).click();
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByRole("combobox")).toBeVisible();
    expect(await smallTargets(page, "[role=dialog]")).toEqual([]);
    expect(await findFaintParts(page, "[role=dialog]")).toEqual([]);
    await dialog.getByRole("combobox").selectOption({ index: 2 });
    await dialog.getByRole("button", { name: "Close cycle" }).click();

    await expect(region(page, "Results").getByRole("listitem")).toHaveCount(2);
    expect(await readWidth()).toBe(320);
    await page.keyboard.press("Tab");
    await expect(page.getByRole("link", { name: "February" })).toBeFocused();
    expect(await findFaintParts(page, "main")).toEqual([]);
  });
}
