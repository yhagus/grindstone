import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { PHONE, smallTargets } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { addMemberWith, assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    pages: "Project pages",
    cycles: "Cycles",
    empty: "There are no cycles yet.",
    name: "Name",
    description: "Description (optional)",
    owner: "Owner",
    firstDay: "First day",
    lastDay: "Last day",
    planTitle: "Plan a cycle",
    plan: "Plan cycle",
    planned: (cycle: string) => `${cycle} is planned.`,
    invalidDate: "Enter a valid date.",
    invalidEnd: "Enter a valid date that is not before the start date.",
    states: { planned: "Planned", active: "Active" },
    summary: "4 Jan 2027 to 15 Jan 2027 · Owner: Ada Lovelace",
    completed: "0 of 2 work items completed",
    progress: "Progress",
    counts: ["Completed0", "In progress0", "Not started2", "Cancelled0"],
    items: "Work items",
    addItems: "Add work items",
    search: "Search by title or key",
    addChosen: "Add chosen work items",
    itemsAdded: "2 work items are added.",
    remove: "Remove",
    removed: "WEB-1: Write the copy is removed.",
    overlap:
      "Nothing is saved yet, because another cycle that is not closed has one of these days. Choose other dates, or allow parallel cycles on the page Cycles. That takes the permission to change the project.",
    parallel: "Parallel cycles",
    saveSetting: "Save setting",
    settingSaved: "The setting is saved.",
    startCycle: "Start cycle",
    start: "Start",
    started: (cycle: string) => `${cycle} is active now.`,
    conflict:
      "Nothing was changed. A work item can be in only one active cycle, and these are in another one already:",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    pages: "Halaman proyek",
    cycles: "Siklus",
    empty: "Belum ada siklus.",
    name: "Nama",
    description: "Deskripsi (opsional)",
    owner: "Penanggung jawab",
    firstDay: "Hari pertama",
    lastDay: "Hari terakhir",
    planTitle: "Rencanakan siklus",
    plan: "Rencanakan siklus",
    planned: (cycle: string) => `${cycle} sudah direncanakan.`,
    invalidDate: "Masukkan tanggal yang valid.",
    invalidEnd: "Masukkan tanggal valid yang tidak mendahului tanggal mulai.",
    states: { planned: "Direncanakan", active: "Aktif" },
    summary: "4 Jan 2027 sampai 15 Jan 2027 · Penanggung jawab: Ada Lovelace",
    completed: "0 dari 2 item kerja selesai",
    progress: "Kemajuan",
    counts: ["Selesai0", "Sedang berjalan0", "Belum dimulai2", "Dibatalkan0"],
    items: "Item kerja",
    addItems: "Tambahkan item kerja",
    search: "Cari menurut judul atau kunci",
    addChosen: "Tambahkan yang dipilih",
    itemsAdded: "2 item kerja sudah ditambahkan.",
    remove: "Keluarkan",
    removed: "WEB-1: Write the copy sudah dikeluarkan.",
    overlap:
      "Belum ada yang disimpan, karena siklus lain yang belum ditutup mencakup salah satu hari ini. Pilih tanggal lain, atau izinkan siklus paralel di halaman Siklus. Untuk itu diperlukan izin mengubah proyek.",
    parallel: "Siklus paralel",
    saveSetting: "Simpan pengaturan",
    settingSaved: "Pengaturan sudah disimpan.",
    startCycle: "Mulai siklus",
    start: "Mulai",
    started: (cycle: string) => `${cycle} sekarang aktif.`,
    conflict:
      "Tidak ada yang diubah. Item kerja hanya dapat berada di satu siklus aktif, dan item berikut sudah berada di siklus aktif lain:",
  },
] as const;
type Text = (typeof LANGUAGES)[number];
const [ENGLISH] = LANGUAGES;

function creationForm(page: Page, text: Text = ENGLISH): Locator {
  return page.getByRole("region", { name: text.planTitle }).locator("form");
}

function itemsOf(page: Page, text: Text = ENGLISH): Locator {
  return page.getByRole("region", { name: text.items, exact: true });
}

/** The property of the open work item. */
function cyclesOf(page: Page): Locator {
  return page.getByRole("main").getByRole("group", { name: "Cycles", exact: true });
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("plans a cycle and fills it with work from two folders", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, ada, ["folder.view"]);
      await planWork(request, workspace, owner, async (planner) => {
        const website = await planner.createProject("Website", "WEB");
        const copy = await planner.createFolder(website, "Copy");
        const pictures = await planner.createFolder(website, "Pictures");
        const shop = await planner.createProject("Shop", "SHOP");
        await planner.createItem(copy.project, "Write the copy");
        await planner.createItem(pictures.project, "Take the photos");
        await planner.createItem(shop, "Write the prices");
      });
      await page.goto(`/${workspace.slug}/projects/WEB`);
      await submitSignInForm(page, owner, text);
      await page
        .getByRole("navigation", { name: text.pages })
        .getByRole("link", { name: text.cycles })
        .click();
      await expect(page.getByText(text.empty)).toBeVisible();

      const form = creationForm(page, text);
      await form.getByLabel(text.name, { exact: true }).fill("January");
      await form.getByLabel(text.description).fill("The first texts");
      await form
        .getByRole("combobox", { name: text.owner })
        .selectOption({ label: `Ada Lovelace (${ada.email})` });
      await form.getByRole("button", { name: text.plan }).click();
      const firstDay = form.getByLabel(text.firstDay);
      await expect(firstDay).toHaveAccessibleDescription(text.invalidDate);
      await firstDay.fill("2027-01-04");
      const lastDay = form.getByLabel(text.lastDay);
      await lastDay.fill("2027-01-03");
      await form.getByRole("button", { name: text.plan }).click();
      await expect(lastDay).toHaveAccessibleDescription(text.invalidEnd);
      await expect(lastDay).toBeFocused();
      await expect(form.getByLabel(text.description)).toHaveValue("The first texts");
      await lastDay.fill("2027-01-15");
      await form.getByRole("button", { name: text.plan }).click();
      await expect(form.getByText(text.planned("January"))).toBeVisible();

      const planned = page.getByRole("region", { name: text.states.planned, exact: true });
      await expect(planned.getByText(text.summary)).toBeVisible();
      await planned.getByRole("link", { name: "January" }).click();
      await expect(page.getByRole("heading", { name: "January", level: 1 })).toBeVisible();
      await expect(page.getByText("The first texts")).toBeVisible();

      const items = itemsOf(page, text);
      await items.getByRole("button", { name: text.addItems }).click();
      const search = items.getByRole("searchbox", { name: text.search });
      await search.fill("write");
      await search.press("Enter");
      await items.getByRole("checkbox", { name: "WEB-1: Write the copy" }).check();
      await expect(items.getByRole("checkbox", { name: /Write the prices/ })).toHaveCount(0);
      await search.fill("photos");
      await search.press("Enter");
      await items.getByRole("checkbox", { name: "WEB-2: Take the photos" }).check();
      await items.getByRole("button", { name: text.addChosen }).click();
      await expect(items.getByText(text.itemsAdded)).toBeVisible();
      await expect(items.getByRole("link")).toHaveText(["Take the photos", "Write the copy"]);
      const progress = page.getByRole("region", { name: text.progress, exact: true });
      await expect(progress.locator("dl > div")).toHaveText([...text.counts]);

      await page.goto(`/${workspace.slug}/projects/WEB/cycles`);
      await expect(planned.getByText(text.completed)).toBeVisible();
      await planned.getByRole("link", { name: "January" }).click();
      await items.getByRole("button", { name: `${text.remove}: WEB-1: Write the copy` }).click();
      await expect(items.getByText(text.removed)).toBeVisible();
      await expect(items.getByRole("link")).toHaveText(["Take the photos"]);
    });

    test("lets cycles overlap only after the project allows it, but no work item in two active ones", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await planWork(request, workspace, owner, async (planner) => {
        const website = await planner.createProject("Website", "WEB");
        const copy = await planner.createItem(website, "Write the copy");
        await planner.createItem(website, "Take the photos");
        const days = ["2027-01-04", "2027-01-15"] as const;
        const writers = await planner.createCycle(website, "Writers", [...days], [copy]);
        await planner.startCycle(website, writers);
      });
      await page.goto(`/${workspace.slug}/projects/WEB/cycles`);
      await submitSignInForm(page, owner, text);

      const form = creationForm(page, text);
      await form.getByLabel(text.name, { exact: true }).fill("Photographers");
      await form.getByLabel(text.firstDay).fill("2027-01-15");
      await form.getByLabel(text.lastDay).fill("2027-01-29");
      await form.getByRole("button", { name: text.plan }).click();
      await expect(form.getByRole("alert")).toHaveText(text.overlap);

      const setting = page.getByRole("region", { name: text.parallel, exact: true });
      await setting.getByRole("radio", { name: text.parallel }).click();
      await setting.getByRole("button", { name: text.saveSetting }).click();
      await expect(setting.getByRole("status")).toHaveText(text.settingSaved);
      await expect(form.getByLabel(text.name, { exact: true })).toHaveValue("Photographers");
      await expect(form.getByLabel(text.firstDay)).toHaveValue("2027-01-15");
      await expect(form.getByLabel(text.lastDay)).toHaveValue("2027-01-29");
      await form.getByRole("button", { name: text.plan }).click();
      await expect(form.getByText(text.planned("Photographers"))).toBeVisible();

      await page.getByRole("link", { name: "Photographers" }).click();
      const items = itemsOf(page, text);
      await items.getByRole("button", { name: text.addItems }).click();
      const search = items.getByRole("searchbox", { name: text.search });
      await search.fill("WEB-1");
      await search.press("Enter");
      await items.getByRole("checkbox", { name: "WEB-1: Write the copy" }).check();
      await search.fill("photos");
      await search.press("Enter");
      await items.getByRole("checkbox", { name: "WEB-2: Take the photos" }).check();
      await items.getByRole("button", { name: text.addChosen }).click();
      await expect(items.getByText(text.itemsAdded)).toBeVisible();

      await page.getByRole("button", { name: text.startCycle }).click();
      await page.getByRole("button", { name: text.start, exact: true }).click();
      const refusal = page.getByRole("alert");
      await expect(refusal).toContainText(text.conflict);
      await expect(refusal.getByRole("listitem")).toHaveText(["WEB-1: Write the copy"]);

      await items.getByRole("button", { name: `${text.remove}: WEB-1: Write the copy` }).click();
      await expect(items.getByText(text.removed)).toBeVisible();
      await page.getByRole("button", { name: text.start, exact: true }).click();
      await expect(page.getByText(text.started("Photographers"))).toBeVisible();
      await expect(page.getByRole("heading", { level: 1 })).toBeFocused();
      await page.goto(`/${workspace.slug}/projects/WEB/cycles`);
      const active = page.getByRole("region", { name: text.states.active, exact: true });
      await expect(active.getByRole("link")).toHaveText(["Writers", "Photographers"]);
    });
  });
}

test("shows and changes the cycles of a work item in its editor", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    await planner.createProject("Shop", "SHOP");
    const copy = await planner.createItem(website, "Write the copy");
    await planner.allowParallelCycles(website);
    await planner.createCycle(website, "February", ["2027-02-01", "2027-02-12"]);
    const january = await planner.createCycle(
      website,
      "January",
      ["2027-01-04", "2027-01-15"],
      [copy],
    );
    const other = await planner.createCycle(website, "Texts", ["2027-01-04", "2027-01-15"]);
    await planner.startCycle(website, january);
    await planner.startCycle(website, other);
  });
  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await submitSignInForm(page, owner);
  const cycles = cyclesOf(page);
  await expect(cycles.getByRole("listitem")).toHaveText([/January\s*Active\s*Remove/]);

  await cycles.getByRole("button", { name: "Add to a cycle" }).click();
  const choice = cycles.getByRole("combobox", { name: "Cycle" });
  await expect(choice.locator("option")).toHaveText([
    "Choose a cycle",
    "Texts (Active)",
    "February (Planned)",
  ]);
  await choice.selectOption({ label: "Texts (Active)" });
  await cycles.getByRole("button", { name: "Add", exact: true }).click();
  await expect(choice).toHaveAccessibleDescription(
    "Nothing was changed. This work item is in another active cycle already, and it can be in only one.",
  );
  await choice.selectOption({ label: "February (Planned)" });
  await cycles.getByRole("button", { name: "Add", exact: true }).click();
  await expect(cycles.getByText("Added to February.")).toBeVisible();
  await expect(cycles.getByRole("link")).toHaveText(["January", "February"]);

  // The change of the cycles is no conflict for the next edit of a field.
  await page.getByRole("combobox", { name: "Priority" }).selectOption({ index: 1 });
  await expect(page.getByText("All changes are saved.")).toBeVisible();
  await expect(page.getByText("set to January", { exact: false }).first()).toBeVisible();

  await page.getByRole("button", { name: "Move", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("combobox", { name: "To list" }).selectOption({ index: 1 });
  const losses = dialog.getByRole("group", { name: "What is lost" });
  await expect(losses.getByRole("listitem")).toHaveText([
    "Cycle: February1 work item",
    "Cycle: January1 work item",
  ]);
  await page.keyboard.press("Escape");

  await cycles.getByRole("button", { name: "Remove: January" }).click();
  await expect(cycles.getByText("Removed from January.")).toBeVisible();
  await cycles.getByRole("link", { name: "February" }).click();
  await expect(page.getByRole("heading", { name: "February", level: 1 })).toBeVisible();
  await itemsOf(page).getByRole("link", { name: "Write the copy" }).click();
  await expect(page.getByRole("region", { name: "WEB-1: Write the copy" })).toBeVisible();
});

test("keeps an edit of a cycle that somebody else changed, and deletes a planned one", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { website, january } = await planWork(request, workspace, owner, async (planner) => {
    const project = await planner.createProject("Website", "WEB");
    const days: [string, string] = ["2027-01-04", "2027-01-15"];
    return { website: project, january: await planner.createCycle(project, "January", days) };
  });
  await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
  await submitSignInForm(page, owner);
  await page.getByRole("button", { name: "Edit cycle" }).click();
  const form = page.getByRole("group", { name: "Edit cycle" });
  await form.getByLabel("Name", { exact: true }).fill("Launch");
  await form.getByLabel("Last day").fill("2027-01-22");
  await planWork(request, workspace, owner, (planner) =>
    planner.renameCycle(website, january, "Texts"),
  );
  await form.getByRole("button", { name: "Save changes" }).click();
  await expect(form.getByRole("alert")).toHaveText(
    "Somebody changed this cycle in the meantime, so nothing is saved yet. The form now shows the current state with your changes on top. Check it, then save again.",
  );
  await expect(form.getByLabel("Name", { exact: true })).toHaveValue("Launch");
  await expect(form.getByLabel("Name", { exact: true })).toHaveAccessibleDescription(
    "Saved now: Texts",
  );
  await form.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("The changes are saved.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Launch", level: 1 })).toBeVisible();
  await expect(page.getByText("4 Jan 2027 to 22 Jan 2027")).toBeVisible();

  await page.getByRole("button", { name: "Delete: Launch" }).click();
  await page.getByRole("button", { name: "Delete", exact: true }).click();
  await expect(page.getByText("There are no cycles yet.")).toBeVisible();
});

test("shows somebody who reaches only a folder their part of a cycle", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const guest = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { folder, website, january } = await planWork(
    request,
    workspace,
    owner,
    async (planner) => {
      const project = await planner.createProject("Website", "WEB");
      const branch = await planner.createFolder(project, "Copy");
      const texts = [
        await planner.createItem(branch.project, "Write the copy", { status: "Done" }),
        await planner.createItem(branch.project, "Check the copy"),
      ];
      const photos = await planner.createItem(project, "Take the photos");
      await planner.createItem(branch.project, "Translate the copy");
      const days: [string, string] = ["2027-01-04", "2027-01-15"];
      await planner.createCycle(project, "Secret", ["2027-02-01", "2027-02-12"], [photos]);
      const cycle = await planner.createCycle(project, "January", days, [...texts, photos]);
      return { folder: branch, website: project, january: cycle };
    },
  );
  await addMember(request, workspace, owner, guest);
  const permissions = [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
    "work_item.edit_field",
  ] as const;
  const role = await createRole(request, workspace, owner, "Copywriter", [...permissions]);
  await assignRoles(request, workspace, owner, guest, [role], folder.id);

  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await submitSignInForm(page, guest);
  await cyclesOf(page).getByRole("link", { name: "January" }).click();
  await expect(page).toHaveURL(`/${workspace.slug}/projects/${website.id}/cycles/${january.id}`);
  await expect(page.getByRole("heading", { name: "January", level: 1 })).toBeVisible();
  await expect(page.getByText(/^You can open only a part of this project\./)).toBeVisible();
  const items = itemsOf(page);
  await expect(items.getByRole("link")).toHaveText(["Check the copy", "Write the copy"]);
  const progress = page.getByRole("region", { name: "Progress", exact: true });
  await expect(progress.locator("dl > div")).toHaveText([
    "Completed1",
    "In progress0",
    "Not started1",
    "Cancelled0",
  ]);
  await expect(page.getByRole("button", { name: "Edit cycle" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Start cycle" })).toHaveCount(0);

  // They plan with what they can edit.
  await items.getByRole("button", { name: "Add work items" }).click();
  const search = items.getByRole("searchbox", { name: "Search by title or key" });
  await search.fill("translate");
  await search.press("Enter");
  await items.getByRole("checkbox", { name: "WEB-4: Translate the copy" }).check();
  await items.getByRole("button", { name: "Add chosen work items" }).click();
  await expect(items.getByText("1 work item is added.")).toBeVisible();

  await page
    .getByRole("navigation", { name: "Breadcrumbs" })
    .getByRole("link", { name: "Cycles" })
    .click();
  const planned = page.getByRole("region", { name: "Planned", exact: true });
  await expect(planned.getByRole("link")).toHaveText(["January"]);
  await expect(planned.getByText("1 of 3 work items completed")).toBeVisible();
  await expect(page.getByRole("region", { name: "Plan a cycle" })).toHaveCount(0);

  // A page that needs the whole project stays closed to them.
  await page.goto(`/${workspace.slug}/projects/${website.id}/settings`);
  await expect(page.getByRole("heading", { name: "This project is not available" })).toBeVisible();
});

test("offers a member of the project what a role in one of its folders lets them add", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMemberWith(request, workspace, owner, member, [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
  ]);
  const { copy, january, launch } = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    await planner.createFolder(website, "Pictures");
    const folder = await planner.createFolder(website, "Copy");
    await planner.createItem(folder.project, "Write the copy");
    await planner.createItem(website, "Take the photos");
    return {
      copy: folder,
      january: await planner.createCycle(website, "January", ["2027-01-04", "2027-01-15"]),
      launch: await planner.createModule(website, { name: "Launch" }),
    };
  });
  // It takes the place of the role in the project there.
  const role = await createRole(request, workspace, owner, "Copywriter", [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
    "work_item.edit_field",
  ]);
  await assignRoles(request, workspace, owner, member, [role], copy.id);

  await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
  await submitSignInForm(page, member);
  // It comes after the rest and moves the button.
  await expect(page.getByRole("region", { name: "Workload" })).toBeVisible();
  const items = itemsOf(page);
  await items.getByRole("button", { name: "Add work items" }).click();
  const photos = items.getByRole("checkbox", { name: "WEB-2: Take the photos" });
  await expect(photos).toBeDisabled();
  await expect(photos).toHaveAccessibleDescription(/You may not add this one/);
  await items.getByRole("checkbox", { name: "WEB-1: Write the copy" }).check();
  await items.getByRole("button", { name: "Add chosen work items" }).click();
  await expect(items.getByText("1 work item is added.")).toBeVisible();

  await page.goto(`/${workspace.slug}/projects/WEB/modules/${launch.id}`);
  await items.getByRole("button", { name: "Add work items" }).click();
  await items.getByRole("checkbox", { name: "WEB-1: Write the copy" }).check();
  await items.getByRole("button", { name: "Add chosen work items" }).click();
  await expect(items.getByText("1 work item is added.")).toBeVisible();
});

test("offers no management to a member of the project without the permissions for it", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMemberWith(request, workspace, owner, member, [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
    "work_item.edit_field",
  ]);
  const { january, february, launch } = await planWork(
    request,
    workspace,
    owner,
    async (planner) => {
      const website = await planner.createProject("Website", "WEB");
      await planner.createItem(website, "Write the copy");
      const active = await planner.createCycle(website, "January", ["2027-01-04", "2027-01-15"]);
      await planner.startCycle(website, active);
      return {
        january: active,
        february: await planner.createCycle(website, "February", ["2027-02-01", "2027-02-12"]),
        launch: await planner.createModule(website, { name: "Launch" }),
      };
    },
  );
  const project = `/${workspace.slug}/projects/WEB`;
  const main = page.getByRole("main");
  const addItems = main.getByRole("button", { name: "Add work items" });
  const management = main.getByRole("button", {
    name: /^(Edit cycle|Start cycle|Close cycle|Edit module|Archive|Delete)/,
  });

  await page.goto(`${project}/cycles/${january.id}`);
  await submitSignInForm(page, member);
  await expect(addItems).toBeVisible();
  await expect(management).toHaveCount(0);
  await page.goto(`${project}/cycles/${february.id}`);
  await expect(addItems).toBeVisible();
  await expect(management).toHaveCount(0);
  await page.goto(`${project}/modules/${launch.id}`);
  await expect(addItems).toBeVisible();
  await expect(management).toHaveCount(0);

  await page.goto(`${project}/cycles`);
  await expect(main.getByRole("link", { name: "February" })).toBeVisible();
  await expect(main.locator("form")).toHaveCount(0);
  await page.goto(`${project}/modules`);
  await expect(main.getByRole("link", { name: "Launch" })).toBeVisible();
  await expect(main.locator("form")).toHaveCount(0);
});

test("keeps what somebody typed or chose when somebody else closes the cycle", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { website, january } = await planWork(request, workspace, owner, async (planner) => {
    const project = await planner.createProject("Website", "WEB");
    await planner.createItem(project, "Write the copy");
    const cycle = await planner.createCycle(project, "January", ["2027-01-04", "2027-01-15"]);
    return { website: project, january: await planner.startCycle(project, cycle) };
  });
  await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
  await submitSignInForm(page, owner);
  // It comes after the rest and moves the button.
  await expect(page.getByRole("region", { name: "Workload" })).toBeVisible();
  const items = itemsOf(page);
  await items.getByRole("button", { name: "Add work items" }).click();
  await items.getByRole("checkbox", { name: "WEB-1: Write the copy" }).check();
  await page.getByRole("button", { name: "Edit cycle" }).click();
  const form = page.getByRole("group", { name: "Edit cycle" });
  await form.getByLabel("Description (optional)").fill("What we learned");
  await planWork(request, workspace, owner, (planner) => planner.closeCycle(website, january));
  await form.getByRole("button", { name: "Save changes" }).click();

  await expect(form.getByRole("alert")).toHaveText(
    "This cycle is closed, so your changes cannot be saved. Copy what you still need, then cancel.",
  );
  await expect(form.getByLabel("Description (optional)")).toHaveValue("What we learned");
  const choice = page
    .getByRole("alert")
    .filter({ hasText: "You can no longer add work items here, so your choice is not saved." });
  await expect(choice).toContainText("WEB-1: Write the copy");

  await page.getByRole("link", { name: "Overview" }).click();
  await page.getByRole("button", { name: "Keep editing" }).click();
  await choice.getByRole("button", { name: "Discard my choice" }).click();
  await expect(choice).toHaveCount(0);
  await form.getByRole("button", { name: "Cancel" }).click();
  await expect(form).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "January", level: 1 })).toBeFocused();
});

test("shows the whole active cycle when somebody else started it first", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { website, january } = await planWork(request, workspace, owner, async (planner) => {
    const project = await planner.createProject("Website", "WEB");
    const days: [string, string] = ["2027-01-04", "2027-01-15"];
    return { website: project, january: await planner.createCycle(project, "January", days) };
  });
  await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
  await submitSignInForm(page, owner);
  await page.getByRole("button", { name: "Start cycle" }).click();
  await planWork(request, workspace, owner, (planner) => planner.startCycle(website, january));
  await page.getByRole("button", { name: "Start", exact: true }).click();
  await expect(
    page.getByText("Nothing was changed, because somebody already started this cycle."),
  ).toBeVisible();
  await expect(page.getByRole("region", { name: "Scope changes" })).toBeVisible();
});

test("says that somebody else emptied the description of a cycle", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { website, january } = await planWork(request, workspace, owner, async (planner) => {
    const project = await planner.createProject("Website", "WEB");
    const cycle = await planner.createCycle(project, "January", ["2027-01-04", "2027-01-15"]);
    return { website: project, january: await planner.describeCycle(project, cycle, "The texts") };
  });
  await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
  await submitSignInForm(page, owner);
  await page.getByRole("button", { name: "Edit cycle" }).click();
  const form = page.getByRole("group", { name: "Edit cycle" });
  const description = form.getByLabel("Description (optional)");
  await description.fill("The first texts");
  await planWork(request, workspace, owner, (planner) =>
    planner.describeCycle(website, january, ""),
  );
  await form.getByRole("button", { name: "Save changes" }).click();
  await expect(description).toHaveAccessibleDescription("Saved now: Nothing");
});

test("waits for the members before it shows who owns a cycle", async ({ page, request }) => {
  const owner = await createUser(request, ["user"], "Grace Hopper");
  const workspace = await createWorkspace(request, owner);
  const january = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    return planner.createCycle(website, "January", ["2027-01-04", "2027-01-15"]);
  });
  const slowNetwork = Promise.withResolvers<void>();
  await page.route(/\/members\?/, async (route) => {
    await slowNetwork.promise;
    await route.continue();
  });
  await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
  await submitSignInForm(page, owner);
  await page.getByRole("button", { name: "Edit cycle" }).click();
  const form = page.getByRole("group", { name: "Edit cycle" });
  await expect(form).toHaveText("Loading the members");
  slowNetwork.resolve();
  await expect(form.getByLabel("Name", { exact: true })).toBeFocused();
  await expect(form.getByRole("combobox", { name: "Owner" }).locator("option:checked")).toHaveText(
    `Grace Hopper (${owner.email})`,
  );
});

test("says in words what the bars in the lists of plans show", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    const items = [
      await planner.createItem(website, "Write the copy", { status: "Done" }),
      await planner.createItem(website, "Take the photos", { status: "Doing" }),
      await planner.createItem(website, "Fix the typos"),
    ];
    await planner.createCycle(website, "January", ["2027-01-04", "2027-01-15"], items);
    await planner.createModule(website, { name: "Launch" }, items);
  });
  await page.goto(`/${workspace.slug}/projects/WEB/cycles`);
  await submitSignInForm(page, owner);
  const row = page.getByRole("main").getByRole("listitem");
  await expect(row.filter({ hasText: "January" })).toContainText(
    /1 of 3 work items completed\s*1 in progress/,
  );
  await page.goto(`/${workspace.slug}/projects/WEB/modules`);
  await expect(row.filter({ hasText: "Launch" })).toContainText(
    /1 of 3 work items completed\s*1 in progress/,
  );
});

for (const theme of ["light", "dark"] as const) {
  test(`fits cycles on a phone in the ${theme} theme`, async ({ page, request }) => {
    const owner = await createUser(request, ["user"]);
    const workspace = await createWorkspace(request, owner);
    const january = await planWork(request, workspace, owner, async (planner) => {
      const website = await planner.createProject("Website", "WEB", "Hours");
      const copy = await planner.createItem(website, "Write the copy", { estimate: "0.5" });
      const photos = await planner.createItem(website, "Take the photos", { status: "Doing" });
      await planner.createCycle(website, "February", ["2027-02-01", "2027-02-12"], [photos]);
      const days: [string, string] = ["2027-01-04", "2027-01-15"];
      const cycle = await planner.createCycle(website, "January", days, [copy, photos]);
      return planner.startCycle(website, cycle);
    });
    await savePreferences(request, owner, { theme });
    await page.setViewportSize(PHONE);
    await page.goto(`/${workspace.slug}/projects/WEB/cycles`);
    await submitSignInForm(page, owner);
    await expect(page.getByRole("link", { name: "February" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Save setting" })).toBeVisible();
    await creationForm(page).getByLabel("Name", { exact: true }).fill("March");

    const readWidth = () => page.evaluate(() => document.documentElement.scrollWidth);
    expect(await readWidth()).toBe(320);
    expect(await smallTargets(page, "main form")).toEqual([]);
    expect(await findFaintParts(page, "main")).toEqual([]);

    await creationForm(page).getByLabel("Name", { exact: true }).fill("");
    await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
    await itemsOf(page).getByRole("button", { name: "Add work items" }).click();
    await expect(itemsOf(page).getByRole("link", { name: "Write the copy" })).toBeVisible();
    expect(await readWidth()).toBe(320);
    expect(await smallTargets(page, "main form")).toEqual([]);
    await expect(itemsOf(page).getByText("There are no other work items")).toBeVisible();
    await itemsOf(page).getByRole("searchbox").fill("photos");
    expect(await findFaintParts(page, "main")).toEqual([]);

    await page.goto(`/${workspace.slug}/work-items/WEB-2`);
    await cyclesOf(page).getByRole("button", { name: "Add to a cycle" }).click();
    await expect(cyclesOf(page).getByRole("listitem")).toHaveCount(2);
    await page.getByRole("textbox", { name: "Title", exact: true }).focus();
    expect(await readWidth()).toBe(320);
    expect(await findFaintParts(page, "main")).toEqual([]);
  });
}
