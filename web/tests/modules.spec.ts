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
    modules: "Modules",
    empty: "There are no active modules.",
    createTitle: "Create a module",
    create: "Create module",
    created: (module: string) => `${module} is created.`,
    name: "Name",
    description: "Description (optional)",
    status: "Status",
    inProgress: "In progress",
    planned: "Planned",
    lead: "Lead",
    members: "Members",
    startDate: "Start date (optional)",
    dueDate: "Due date (optional)",
    invalidDue: "Enter a valid date that is not before the start date.",
    addLink: "Add link",
    linkTitle: "Title",
    linkUrl: "Address",
    invalidUrl: "Enter an address that starts with http:// or https://.",
    launchRow: "4 Jan 2027 to 15 Jan 2027 · Lead: Ada Lovelace",
    guideRow: "Until 29 Jan 2027 · Lead: Grace Hopper",
    details: "Details",
    detailTexts: ["4 Jan 2027 to 15 Jan 2027", "Ada Lovelace", "Ada Lovelace, Grace Hopper"],
    links: "Links",
    items: "Work items",
    addItems: "Add work items",
    search: "Search by title or key",
    addChosen: "Add chosen work items",
    itemsAdded: "2 work items are added.",
    completed: (total: number) => `0 of ${total} work items completed`,
    addToModule: "Add to a module",
    module: "Module",
    guideOption: "Guide (Planned)",
    add: "Add",
    added: "Added to Guide.",
    remove: "Remove",
    removed: "Removed from Launch.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    pages: "Halaman proyek",
    modules: "Modul",
    empty: "Tidak ada modul yang aktif.",
    createTitle: "Buat modul",
    create: "Buat modul",
    created: (module: string) => `${module} sudah dibuat.`,
    name: "Nama",
    description: "Deskripsi (opsional)",
    status: "Status",
    inProgress: "Sedang berjalan",
    planned: "Direncanakan",
    lead: "Penanggung jawab",
    members: "Anggota",
    startDate: "Tanggal mulai (opsional)",
    dueDate: "Tenggat (opsional)",
    invalidDue: "Masukkan tanggal valid yang tidak mendahului tanggal mulai.",
    addLink: "Tambahkan tautan",
    linkTitle: "Judul",
    linkUrl: "Alamat",
    invalidUrl: "Masukkan alamat yang diawali dengan http:// atau https://.",
    launchRow: "4 Jan 2027 sampai 15 Jan 2027 · Penanggung jawab: Ada Lovelace",
    guideRow: "Sampai 29 Jan 2027 · Penanggung jawab: Grace Hopper",
    details: "Rincian",
    detailTexts: ["4 Jan 2027 sampai 15 Jan 2027", "Ada Lovelace", "Ada Lovelace, Grace Hopper"],
    links: "Tautan",
    items: "Item kerja",
    addItems: "Tambahkan item kerja",
    search: "Cari menurut judul atau kunci",
    addChosen: "Tambahkan yang dipilih",
    itemsAdded: "2 item kerja sudah ditambahkan.",
    completed: (total: number) => `0 dari ${total} item kerja selesai`,
    addToModule: "Tambahkan ke modul",
    module: "Modul",
    guideOption: "Guide (Direncanakan)",
    add: "Tambahkan",
    added: "Sudah ditambahkan ke Guide.",
    remove: "Keluarkan",
    removed: "Sudah dikeluarkan dari Launch.",
  },
] as const;
type Text = (typeof LANGUAGES)[number];
const [ENGLISH] = LANGUAGES;

function creationForm(page: Page, text: Text = ENGLISH): Locator {
  return page.getByRole("region", { name: text.createTitle, exact: true }).locator("form");
}

function itemsOf(page: Page, text: Text = ENGLISH): Locator {
  return page.getByRole("region", { name: text.items, exact: true });
}

/** The modules in the list of the project. */
function rowsOf(page: Page, text: Text = ENGLISH): Locator {
  return page
    .getByRole("main")
    .getByRole("list", { name: text.modules, exact: true })
    .getByRole("listitem");
}

/** The property of the open work item. */
function modulesOf(page: Page, text: Text = ENGLISH): Locator {
  return page.getByRole("main").getByRole("group", { name: text.modules, exact: true });
}

function readCounts(page: Page): Locator {
  return page.getByRole("region", { name: "Progress", exact: true }).locator("dl > div");
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("creates two modules and has one work item in both", async ({ page, request }) => {
      const owner = await createUser(request, ["user"], "Grace Hopper");
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, ada, ["folder.view"]);
      await planWork(request, workspace, owner, async (planner) => {
        const website = await planner.createProject("Website", "WEB");
        const copy = await planner.createFolder(website, "Copy");
        await planner.createItem(copy.project, "Write the copy");
        await planner.createItem(website, "Take the photos");
      });
      await page.goto(`/${workspace.slug}/projects/WEB`);
      await submitSignInForm(page, owner, text);
      const tab = page
        .getByRole("navigation", { name: text.pages })
        .getByRole("link", { name: text.modules, exact: true });
      await tab.click();
      await expect(page.getByText(text.empty)).toBeVisible();

      const form = creationForm(page, text);
      const name = form.getByLabel(text.name, { exact: true });
      await name.fill("Launch");
      await form.getByLabel(text.description).fill("The first public version");
      const status = form.getByRole("combobox", { name: text.status });
      await status.selectOption({ label: text.inProgress });
      const adaName = `Ada Lovelace (${ada.email})`;
      const lead = form.getByRole("combobox", { name: text.lead });
      await lead.selectOption({ label: adaName });
      const members = form.getByRole("group", { name: text.members });
      await members.getByRole("checkbox", { name: adaName }).click();
      await members.getByRole("checkbox", { name: `Grace Hopper (${owner.email})` }).click();
      await form.getByLabel(text.startDate).fill("2027-01-04");
      const dueDate = form.getByLabel(text.dueDate);
      await dueDate.fill("2027-01-03");
      await form.getByRole("button", { name: text.create }).click();
      await expect(dueDate).toHaveAccessibleDescription(text.invalidDue);
      await expect(dueDate).toBeFocused();
      await dueDate.fill("2027-01-15");
      await form.getByRole("button", { name: text.addLink }).click();
      await form.getByLabel(text.linkTitle).fill("Design");
      const address = form.getByLabel(text.linkUrl);
      await address.fill("javascript:alert(1)");
      await form.getByRole("button", { name: text.create }).click();
      await expect(address).toHaveAccessibleDescription(text.invalidUrl);
      await expect(name).toHaveValue("Launch");
      await address.fill("https://example.com/design");
      await form.getByRole("button", { name: text.create }).click();
      await expect(form.getByText(text.created("Launch"))).toBeVisible();

      await name.fill("Guide");
      await status.selectOption({ label: text.planned });
      await dueDate.fill("2027-01-29");
      await form.getByRole("button", { name: text.create }).click();
      await expect(form.getByText(text.created("Guide"))).toBeVisible();
      const rows = rowsOf(page, text);
      await expect(rows).toHaveCount(2);
      await expect(rows.nth(0)).toContainText(text.planned);
      await expect(rows.nth(0)).toContainText(text.guideRow);
      await expect(rows.nth(1)).toContainText(text.inProgress);
      await expect(rows.nth(1)).toContainText(text.launchRow);

      await rows.getByRole("link", { name: "Launch" }).click();
      await expect(page.getByRole("heading", { name: "Launch", level: 1 })).toBeVisible();
      await expect(tab).toHaveAttribute("aria-current", "true");
      await expect(page.getByText("The first public version")).toBeVisible();
      const details = page.getByRole("region", { name: text.details, exact: true });
      await expect(details.locator("dd")).toHaveText([...text.detailTexts]);
      const link = page
        .getByRole("region", { name: text.links, exact: true })
        .getByRole("link", { name: "Design" });
      await expect(link).toHaveAttribute("href", "https://example.com/design");
      await expect(link).toHaveAttribute("rel", "noopener noreferrer");

      const items = itemsOf(page, text);
      await items.getByRole("button", { name: text.addItems }).click();
      const search = items.getByRole("searchbox", { name: text.search });
      await search.fill("write");
      await search.press("Enter");
      await items.getByRole("checkbox", { name: "WEB-1: Write the copy" }).check();
      await search.fill("photos");
      await search.press("Enter");
      await items.getByRole("checkbox", { name: "WEB-2: Take the photos" }).check();
      await items.getByRole("button", { name: text.addChosen }).click();
      await expect(items.getByText(text.itemsAdded)).toBeVisible();
      await expect(items.getByRole("link")).toHaveText(["Take the photos", "Write the copy"]);

      // The same work item joins the other module from its own page.
      await page.goto(`/${workspace.slug}/work-items/WEB-1`);
      const property = modulesOf(page, text);
      await expect(property.getByRole("link")).toHaveText(["Launch"]);
      await property.getByRole("button", { name: text.addToModule }).click();
      const choice = property.getByRole("combobox", { name: text.module });
      await choice.selectOption({ label: text.guideOption });
      await property.getByRole("button", { name: text.add, exact: true }).click();
      await expect(property.getByText(text.added)).toBeVisible();
      await expect(property.getByRole("link")).toHaveText(["Guide", "Launch"]);

      await page.goto(`/${workspace.slug}/projects/WEB/modules`);
      await expect(rows.nth(0)).toContainText(text.completed(1));
      await expect(rows.nth(1)).toContainText(text.completed(2));

      await page.goto(`/${workspace.slug}/work-items/WEB-1`);
      await property.getByRole("button", { name: `${text.remove}: Launch` }).click();
      await expect(property.getByText(text.removed)).toBeVisible();
      await expect(property.getByRole("link")).toHaveText(["Guide"]);
      await expect(page).toHaveURL(`/${workspace.slug}/work-items/WEB-1`);
      await expect(
        page.getByRole("main").getByRole("link", { name: "List of Copy" }).first(),
      ).toBeVisible();
      await page.goto(`/${workspace.slug}/projects/WEB/modules`);
      await expect(rows.nth(0)).toContainText(text.completed(1));
      await expect(rows.nth(1)).toContainText(text.completed(1));
    });
  });
}

test("archives a module, whose work items stay in use, restores it and deletes it", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    const copy = await planner.createItem(website, "Write the copy", { status: "Done" });
    const photos = await planner.createItem(website, "Take the photos");
    await planner.createModule(website, { name: "Launch" }, [copy, photos]);
  });
  await page.goto(`/${workspace.slug}/projects/WEB/modules`);
  await submitSignInForm(page, owner);
  await rowsOf(page).getByRole("link", { name: "Launch" }).click();
  await page.getByRole("button", { name: "Archive: Launch" }).click();
  await expect(page.getByText("Launch is archived.")).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toBeFocused();
  await expect(page.getByRole("note")).toContainText(
    "Nobody can change this module. Its work items stay in the project and can be used.",
  );
  await expect(page.getByRole("button", { name: "Edit module" })).toHaveCount(0);
  const items = itemsOf(page);
  await expect(items.getByRole("button", { name: "Add work items" })).toHaveCount(0);
  await expect(items.getByRole("button", { name: /^Remove/ })).toHaveCount(0);

  await items.getByRole("link", { name: "Take the photos" }).click();
  const panel = page.getByRole("region", { name: "WEB-2: Take the photos" });
  await panel.getByRole("combobox", { name: "Priority" }).selectOption({ label: "High" });
  await expect(panel.getByRole("region", { name: "History" })).toContainText("from None to High");
  await expect(panel.getByRole("group", { name: "Modules", exact: true })).toContainText("None");

  await page.goto(`/${workspace.slug}/projects/WEB/modules`);
  await expect(page.getByText("There are no active modules.")).toBeVisible();
  await page.getByRole("radio", { name: "Archived" }).click();
  await rowsOf(page).getByRole("link", { name: "Launch" }).click();
  await page.getByRole("button", { name: "Restore: Launch" }).click();
  await expect(page.getByText("Launch is restored.")).toBeVisible();
  await expect(items.getByRole("link")).toHaveText(["Take the photos", "Write the copy"]);
  await expect(readCounts(page)).toHaveText([
    "Completed1",
    "In progress0",
    "Not started1",
    "Cancelled0",
  ]);

  await page.getByRole("button", { name: "Delete: Launch" }).click();
  await expect(
    page.getByText(
      "Delete Launch? Its work items stay in the project. You cannot get the module back.",
    ),
  ).toBeVisible();
  await page.getByRole("button", { name: "Delete", exact: true }).click();
  await expect(page.getByText("There are no active modules.")).toBeVisible();
  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await expect(page.getByRole("textbox", { name: "Title", exact: true })).toHaveValue(
    "Write the copy",
  );
});

test("keeps an edit of a module that somebody else changed or archived", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { website, launch } = await planWork(request, workspace, owner, async (planner) => {
    const project = await planner.createProject("Website", "WEB");
    const links = [{ title: "Design", url: "https://example.com/design" }];
    return {
      website: project,
      launch: await planner.createModule(project, { name: "Launch", links }),
    };
  });
  await page.goto(`/${workspace.slug}/projects/WEB/modules/${launch.id}`);
  await submitSignInForm(page, owner);
  await page.getByRole("button", { name: "Edit module" }).click();
  const form = page.getByRole("group", { name: "Edit module" });
  const name = form.getByLabel("Name", { exact: true });
  await name.fill("Release");
  await form.getByRole("button", { name: "Add link" }).click();
  await form.getByRole("textbox", { name: "Title" }).last().fill("Plan");
  await form.getByLabel("Address").last().fill("https://example.com/plan");
  const renamed = await planWork(request, workspace, owner, (planner) =>
    planner.renameModule(website, launch, "Version 1"),
  );
  const save = form.getByRole("button", { name: "Save changes" });
  await save.click();
  await expect(form.getByRole("alert")).toContainText(
    "Somebody changed this module in the meantime, so nothing is saved yet.",
  );
  await expect(name).toHaveValue("Release");
  await expect(name).toHaveAccessibleDescription("Saved now: Version 1");

  await planWork(request, workspace, owner, (planner) => planner.archiveModule(website, renamed));
  await save.click();
  await expect(form.getByRole("alert")).toContainText("this module is archived");
  await expect(name).toHaveValue("Release");
  await page.getByRole("button", { name: "Restore: Version 1" }).click();
  await expect(page.getByText("Version 1 is restored.")).toBeVisible();
  await save.click();
  await expect(page.getByText("The changes are saved.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Release", level: 1 })).toBeVisible();
  const links = page.getByRole("region", { name: "Links", exact: true });
  await expect(links.getByRole("link")).toHaveText(["Design", "Plan"]);
});

test("names a module in the history and among what a move loses", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    await planner.createProject("Shop", "SHOP");
    const copy = await planner.createItem(website, "Write the copy");
    await planner.createModule(website, { name: "Launch" }, [copy]);
  });
  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await submitSignInForm(page, owner);
  await expect(page.getByText("set to Launch", { exact: false }).first()).toContainText("Modules");
  await page.getByRole("button", { name: "Move", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("combobox", { name: "To list" }).selectOption({ index: 1 });
  const losses = dialog.getByRole("group", { name: "What is lost" });
  await expect(losses.getByRole("listitem")).toHaveText(["Module: Launch1 work item"]);
});

test("shows somebody who reaches only a folder their part of a module", async ({
  page,
  request,
  browser,
}) => {
  const owner = await createUser(request, ["user"]);
  const guest = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { folder, website, launch } = await planWork(request, workspace, owner, async (planner) => {
    const project = await planner.createProject("Website", "WEB");
    const branch = await planner.createFolder(project, "Copy");
    const texts = [
      await planner.createItem(branch.project, "Write the copy", { status: "Done" }),
      await planner.createItem(branch.project, "Check the copy"),
    ];
    const photos = await planner.createItem(project, "Take the photos");
    await planner.createModule(project, { name: "Secret" }, [photos]);
    const links = [{ title: "Design", url: "https://example.com/design" }];
    const content = { name: "Launch", description: "The first public version", links };
    const module = await planner.createModule(project, content, [...texts, photos]);
    return { folder: branch, website: project, launch: module };
  });
  await addMember(request, workspace, owner, guest);
  const role = await createRole(request, workspace, owner, "Reader", [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
  ]);
  await assignRoles(request, workspace, owner, guest, [role], folder.id);

  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await submitSignInForm(page, guest);
  await modulesOf(page).getByRole("link", { name: "Launch" }).click();
  await expect(page).toHaveURL(`/${workspace.slug}/projects/${website.id}/modules/${launch.id}`);
  await expect(page.getByText(/^You can open only a part of this project\./)).toBeVisible();
  await expect(itemsOf(page).getByRole("link")).toHaveText(["Check the copy", "Write the copy"]);
  await expect(readCounts(page)).toHaveText([
    "Completed1",
    "In progress0",
    "Not started1",
    "Cancelled0",
  ]);
  await expect(page.getByRole("region", { name: "Links", exact: true })).toHaveCount(0);
  await expect(page.getByText("The first public version")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Edit module" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Archive: Launch" })).toHaveCount(0);
  await page
    .getByRole("navigation", { name: "Breadcrumbs" })
    .getByRole("link", { name: "Modules" })
    .click();
  await expect(rowsOf(page).getByRole("link")).toHaveText(["Launch"]);
  await expect(rowsOf(page)).toContainText("1 of 2 work items completed");
  await expect(creationForm(page)).toHaveCount(0);

  // The lead sees everything.
  const context = await browser.newContext({ locale: "en-US" });
  const leadPage = await context.newPage();
  await leadPage.goto(`/${workspace.slug}/projects/WEB/modules/${launch.id}`);
  await submitSignInForm(leadPage, owner);
  await expect(readCounts(leadPage)).toHaveText([
    "Completed1",
    "In progress0",
    "Not started2",
    "Cancelled0",
  ]);
  await expect(leadPage.getByRole("link", { name: "Design" })).toBeVisible();
  await expect(leadPage.getByText("The first public version")).toBeVisible();
  await context.close();
});

test("marks the section of a project whose page or part is open", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const january = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    return planner.createCycle(website, "January", ["2027-01-04", "2027-01-15"]);
  });
  await page.goto(`/${workspace.slug}/projects/WEB/cycles`);
  await submitSignInForm(page, owner);
  const tabs = page.getByRole("navigation", { name: "Project pages" });
  const current = tabs.locator("[aria-current]");
  await expect(current).toHaveText(["Cycles"]);
  await expect(current).toHaveAttribute("aria-current", "page");
  await page.getByRole("link", { name: "January" }).click();
  await expect(page).toHaveURL(new RegExp(`/cycles/${january.id}$`));
  await expect(current).toHaveText(["Cycles"]);
  await expect(current).toHaveAttribute("aria-current", "true");
  await tabs.getByRole("link", { name: "Overview" }).click();
  await expect(current).toHaveText(["Overview"]);
});

test("says why nothing was added when the only other module is gone", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { website, launch } = await planWork(request, workspace, owner, async (planner) => {
    const project = await planner.createProject("Website", "WEB");
    await planner.createItem(project, "Write the copy");
    return { website: project, launch: await planner.createModule(project, { name: "Launch" }) };
  });
  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await submitSignInForm(page, owner);
  const property = modulesOf(page);
  await property.getByRole("button", { name: "Add to a module" }).click();
  await property.getByRole("combobox", { name: "Module" }).selectOption({ index: 1 });
  await planWork(request, workspace, owner, (planner) => planner.archiveModule(website, launch));
  await property.getByRole("button", { name: "Add", exact: true }).click();
  await expect(
    property.getByText("There is no other module that you could add this work item to."),
  ).toBeVisible();
  await expect(property.getByRole("alert")).toContainText("this module is archived");
});

test("reads out what is wrong with the links as a whole", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await planWork(request, workspace, owner, (planner) => planner.createProject("Website", "WEB"));
  await page.goto(`/${workspace.slug}/projects/WEB/modules`);
  await submitSignInForm(page, owner);
  const form = creationForm(page);
  await form.getByLabel("Name", { exact: true }).fill("Launch");
  const addLink = form.getByRole("button", { name: "Add link" });
  await addLink.click();
  await form.getByLabel("Address").fill("https://example.com/design");
  await form.getByRole("button", { name: "Create module" }).click();
  await expect(addLink).toBeFocused();
  await expect(addLink).toHaveAccessibleDescription(
    "Give every link a title of up to 200 characters and an address.",
  );
});

test("keeps one work item the same in two modules and two cycles", async ({
  page,
  request,
  browser,
}) => {
  const owner = await createUser(request, ["user"], "Grace Hopper");
  const guest = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const plan = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    const shop = await planner.createProject("Shop", "SHOP");
    const folder = await planner.createFolder(website, "Copy");
    const copy = await planner.createItem(folder.project, "Write the copy", {
      assignees: ["Grace Hopper"],
    });
    const photos = await planner.createItem(website, "Take the photos");
    await planner.createItem(shop, "Write the prices");
    await planner.createItem(website, "Write the terms");
    const items = [copy, photos];
    const january = await planner.createCycle(
      website,
      "January",
      ["2027-01-04", "2027-01-15"],
      items,
    );
    await planner.createCycle(website, "February", ["2027-02-01", "2027-02-12"], items);
    const launch = await planner.createModule(website, { name: "Launch" }, items);
    const guide = await planner.createModule(website, { name: "Guide" }, items);
    return { website, folder, copy, january, launch, guide };
  });
  await addMember(request, workspace, owner, guest);
  const role = await createRole(request, workspace, owner, "Reader", [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
  ]);
  await assignRoles(request, workspace, owner, guest, [role], plan.folder.id);
  const project = `/${workspace.slug}/projects/${plan.website.id}`;
  const launchPath = `${project}/modules/${plan.launch.id}`;
  const guidePath = `${project}/modules/${plan.guide.id}`;
  const cyclePath = `${project}/cycles/${plan.january.id}`;
  const context = await browser.newContext({ locale: "en-US" });
  const guestPage = await context.newPage();
  await guestPage.goto(launchPath);
  await submitSignInForm(guestPage, guest);
  await expect(readCounts(guestPage).nth(2)).toHaveText("Not started1");

  // It leaves one module. The other one, the cycles and its place stay.
  await page.goto(launchPath);
  await submitSignInForm(page, owner);
  await itemsOf(page).getByRole("button", { name: "Remove: WEB-1: Write the copy" }).click();
  await expect(itemsOf(page).getByText("WEB-1: Write the copy is removed.")).toBeVisible();
  await expect(readCounts(page).nth(2)).toHaveText("Not started1");
  await guestPage.goto(guidePath);
  await expect(readCounts(guestPage).nth(2)).toHaveText("Not started1");
  await guestPage.goto(launchPath);
  await expect(
    guestPage.getByRole("heading", { name: "This module is not available" }),
  ).toBeVisible();

  // The other one is archived and restored.
  await page.goto(guidePath);
  await page.getByRole("button", { name: "Archive: Guide" }).click();
  await expect(page.getByText("Guide is archived.")).toBeVisible();
  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  const cycles = page.getByRole("main").getByRole("group", { name: "Cycles", exact: true });
  await expect(modulesOf(page)).toContainText("None");
  await expect(cycles.getByRole("link")).toHaveText(["January", "February"]);
  await expect(
    page.getByRole("main").getByRole("link", { name: "List of Copy" }).first(),
  ).toBeVisible();
  await page.goto(guidePath);
  await page.getByRole("button", { name: "Restore: Guide" }).click();
  await expect(page.getByText("Guide is restored.")).toBeVisible();
  await expect(readCounts(page).nth(2)).toHaveText("Not started2");
  await guestPage.goto(guidePath);
  await expect(readCounts(guestPage).nth(2)).toHaveText("Not started1");
  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await expect(modulesOf(page).getByRole("link")).toHaveText(["Guide"]);

  await page.goto(cyclePath);
  await expect(readCounts(page).nth(2)).toHaveText("Not started2");
  const workload = page.getByRole("region", { name: "Workload", exact: true });
  await expect(workload.getByText("Grace Hopper").locator("..")).toHaveText(
    /Grace Hopper\s*1 work item$/,
  );
  await expect(workload.getByText("Nobody assigned").locator("..")).toHaveText(
    /Nobody assigned\s*1 work item$/,
  );
  await context.close();

  // A work item of another project is never on offer.
  await page.goto(guidePath);
  const items = itemsOf(page);
  await items.getByRole("button", { name: "Add work items" }).click();
  const search = items.getByRole("searchbox", { name: "Search by title or key" });
  await search.fill("write");
  await search.press("Enter");
  await expect(items.getByRole("checkbox", { name: /^(WEB|SHOP)-/ })).toHaveCount(1);
  await expect(items.getByRole("checkbox", { name: "WEB-3: Write the terms" })).toBeVisible();
});

for (const theme of ["light", "dark"] as const) {
  test(`fits modules on a phone in the ${theme} theme`, async ({ page, request }) => {
    const owner = await createUser(request, ["user"]);
    const workspace = await createWorkspace(request, owner);
    const launch = await planWork(request, workspace, owner, async (planner) => {
      const website = await planner.createProject("Website", "WEB");
      const copy = await planner.createItem(website, "Write the copy", { status: "Doing" });
      const links = [{ title: "Design", url: "https://example.com/design" }];
      await planner.createModule(website, { name: "Guide", status: "PAUSED" }, [copy]);
      const dates = { startDate: "2027-01-04", dueDate: "2027-01-15" };
      const content = { name: "Launch", status: "IN_PROGRESS", links, ...dates } as const;
      return planner.createModule(website, content, [copy]);
    });
    await savePreferences(request, owner, { theme });
    await page.setViewportSize(PHONE);
    await page.goto(`/${workspace.slug}/projects/WEB/modules`);
    await submitSignInForm(page, owner);
    await expect(rowsOf(page)).toHaveCount(2);
    await creationForm(page).getByRole("button", { name: "Add link" }).click();
    const readWidth = () => page.evaluate(() => document.documentElement.scrollWidth);
    expect(await readWidth()).toBe(320);
    expect(await smallTargets(page, "main form")).toEqual([]);
    expect(await findFaintParts(page, "main")).toEqual([]);
    await creationForm(page).getByRole("button", { name: "Remove: Link 1" }).click();

    await page.goto(`/${workspace.slug}/projects/WEB/modules/${launch.id}`);
    await page.getByRole("button", { name: "Edit module" }).click();
    await expect(page.getByRole("button", { name: "Save changes" })).toBeVisible();
    await expect(itemsOf(page).getByRole("link", { name: "Write the copy" })).toBeVisible();
    expect(await readWidth()).toBe(320);
    expect(await smallTargets(page, "main form")).toEqual([]);
    expect(await findFaintParts(page, "main")).toEqual([]);
    await page.getByRole("button", { name: "Cancel" }).click();
    await page.getByRole("button", { name: "Archive: Launch" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(page.getByRole("button", { name: "Restore: Launch" })).toBeFocused();
    expect(await readWidth()).toBe(320);
    expect(await findFaintParts(page, "main")).toEqual([]);

    await page.goto(`/${workspace.slug}/work-items/WEB-1`);
    await modulesOf(page).getByRole("button", { name: "Add to a module" }).click();
    await expect(modulesOf(page).getByRole("listitem")).toHaveCount(1);
    await page.getByRole("textbox", { name: "Title", exact: true }).focus();
    expect(await readWidth()).toBe(320);
    expect(await findFaintParts(page, "main")).toEqual([]);
  });
}
