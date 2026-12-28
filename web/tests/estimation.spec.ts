import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { PHONE, smallTargets } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { findEstimate, planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    scales: "Estimation scales",
    readable: "Fibonacci points: 1, 2, 3, 5, 8, 13, 21",
    kinds: ["Fibonacci points", "Linear points", "T-shirt sizes", "Hours", "Days", "Custom values"],
    name: "Name",
    kind: "Kind",
    kindFixed: "Kind: Fibonacci points. This cannot be changed.",
    addValue: "Add value",
    label: "Label",
    amount: "Amount (optional)",
    remove: "Remove",
    create: "Create estimation scale",
    created: "The estimation scale Risk is created.",
    risk: "Custom values: Low (1), High (5.5)",
    edit: "Edit",
    save: "Save changes",
    saved: (scale: string) => `The changes to ${scale} are saved.`,
    amountsIncomplete:
      "Give every value a number that is not below 0, such as 0.5, or leave the amount of every value empty.",
    valueInUse:
      "Nothing is saved yet. Work items have a value that you removed or gave another amount, possibly some in the Trash, some that you cannot open or some in a project that has another scale now. You can change the labels at any time.",
    delete: "Delete",
    scaleInUse:
      "This scale is still needed. A project uses it, or work items have one of its values, possibly some in the Trash, some that you cannot open or some in a project that has another scale now.",
    estimation: "Estimation",
    scale: "Scale",
    noEstimation: "No estimation",
    saveScale: "Save scale",
    scaleSaved: "The scale is saved.",
    estimate: "Estimate",
    priority: "Priority",
    none: "None",
    itemSaved: "All changes are saved.",
    progress: "Progress",
    counts: ["Completed2", "In progress1", "Not started2", "Cancelled1"],
    sum: ["Points5 of 10 completed", "Without an estimate2"],
    noSum: ["Without an estimate4"],
    withoutSum: "The estimates of this scale have no amounts, so there is no sum of them.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    scales: "Skala estimasi",
    readable: "Poin Fibonacci: 1, 2, 3, 5, 8, 13, 21",
    kinds: ["Poin Fibonacci", "Poin linear", "Ukuran kaus", "Jam", "Hari", "Nilai khusus"],
    name: "Nama",
    kind: "Jenis",
    kindFixed: "Jenis: Poin Fibonacci. Ini tidak dapat diubah.",
    addValue: "Tambah nilai",
    label: "Label",
    amount: "Jumlah (opsional)",
    remove: "Hapus",
    create: "Buat skala estimasi",
    created: "Skala estimasi Risk sudah dibuat.",
    risk: "Nilai khusus: Low (1), High (5,5)",
    edit: "Ubah",
    save: "Simpan perubahan",
    saved: (scale: string) => `Perubahan pada ${scale} sudah disimpan.`,
    amountsIncomplete:
      "Beri setiap nilai angka yang tidak kurang dari 0, misalnya 0.5, atau kosongkan jumlah semua nilai.",
    valueInUse:
      "Belum ada yang disimpan. Ada item kerja dengan nilai yang Anda hapus atau beri jumlah lain, mungkin di Sampah, yang tidak dapat Anda buka, atau di proyek yang sekarang memakai skala lain. Label dapat Anda ubah kapan saja.",
    delete: "Hapus",
    scaleInUse:
      "Skala ini masih diperlukan. Ada proyek yang memakainya, atau ada item kerja dengan salah satu nilainya, mungkin di Sampah, yang tidak dapat Anda buka, atau di proyek yang sekarang memakai skala lain.",
    estimation: "Estimasi",
    scale: "Skala",
    noEstimation: "Tanpa estimasi",
    saveScale: "Simpan skala",
    scaleSaved: "Skala sudah disimpan.",
    estimate: "Estimasi",
    priority: "Prioritas",
    none: "Tidak ada",
    itemSaved: "Semua perubahan sudah disimpan.",
    progress: "Kemajuan",
    counts: ["Selesai2", "Sedang berjalan1", "Belum dimulai2", "Dibatalkan1"],
    sum: ["Poin5 dari 10 selesai", "Tanpa estimasi2"],
    noSum: ["Tanpa estimasi4"],
    withoutSum: "Estimasi pada skala ini tidak memiliki jumlah, jadi tidak ada totalnya.",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

/** The pairs of a name and a number in a region, each as one text. */
function listNumbers(region: Locator): Locator {
  return region.locator("dl > div");
}

function estimateOf(page: Page, text: Text): Locator {
  return page.getByRole("main").getByRole("combobox", { name: text.estimate, exact: true });
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("creates a scale, changes its labels and keeps what work items use", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await planWork(request, workspace, owner, async (planner) => {
        const website = await planner.createProject("Website", "WEB", "Fibonacci");
        await planner.createItem(website, "Write the copy", { estimate: "5" });
      });
      await page.goto(`/${workspace.slug}/work-item-settings/estimation`);
      await submitSignInForm(page, owner, text);

      const section = page.getByRole("region", { name: text.scales, exact: true });
      await expect(section.getByText(text.readable)).toBeVisible();
      const creation = section.locator("form").last();
      await expect(
        creation.getByRole("combobox", { name: text.kind }).locator("option"),
      ).toHaveText([...text.kinds]);

      // A scale of one's own has an amount for every value or for none.
      await creation.getByLabel(text.name, { exact: true }).fill("Risk");
      await creation.getByRole("button", { name: text.addValue }).click();
      await expect(creation.getByLabel(text.label, { exact: true })).toBeFocused();
      await page.keyboard.type("Low");
      await creation.getByLabel(text.amount).fill("1");
      await creation.getByRole("button", { name: text.addValue }).click();
      await page.keyboard.type("High");
      await creation.getByRole("button", { name: text.create }).click();
      const highAmount = creation.getByLabel(text.amount).last();
      await expect(highAmount).toHaveAccessibleDescription(text.amountsIncomplete);
      await expect(creation.getByLabel(text.label, { exact: true }).last()).toHaveValue("High");
      await highAmount.fill("5.5");
      await creation.getByRole("button", { name: text.create }).click();
      await expect(creation.getByText(text.created)).toBeVisible();
      await expect(section.getByText(text.risk)).toBeVisible();

      // The value 5 is in use. Its label can change, but it cannot go.
      await section.getByRole("button", { name: `${text.edit}: Fibonacci` }).click();
      const form = section.getByRole("group", { name: `${text.edit} Fibonacci` });
      await expect(form.getByText(text.kindFixed)).toBeVisible();
      await expect(form.getByRole("combobox")).toHaveCount(0);
      await form.getByRole("group", { name: "5", exact: true }).getByLabel(text.label).fill("Five");
      await form.getByRole("button", { name: `${text.remove} Five` }).click();
      await form.getByRole("button", { name: text.save }).click();
      await expect(form.getByRole("alert")).toHaveText(text.valueInUse);
      await expect(form.getByRole("button", { name: `${text.remove} Five` })).toHaveCount(0);
      await form.getByRole("button", { name: `${text.remove} 21` }).click();
      await expect(form.getByRole("group", { name: "21" })).toHaveCount(0);
      await page.reload();
      await expect(section.getByText(text.readable)).toBeVisible();
      await section.getByRole("button", { name: `${text.edit}: Fibonacci` }).click();
      await form.getByRole("group", { name: "5", exact: true }).getByLabel(text.label).fill("Five");
      await form.getByRole("button", { name: text.save }).click();
      await expect(section.getByText(text.saved("Fibonacci"))).toBeVisible();
      await expect(section.getByText("1, 2, 3, Five (5), 8, 13, 21")).toBeVisible();

      const fibonacci = section
        .getByRole("listitem")
        .filter({ has: page.getByRole("button", { name: `${text.edit}: Fibonacci` }) });
      await fibonacci.getByRole("button", { name: text.delete }).click();
      await fibonacci.getByRole("button", { name: text.delete }).first().click();
      await expect(fibonacci.getByText(text.scaleInUse)).toBeVisible();
    });

    test("offers the values of the scale of each project and none without one", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const foreign = await planWork(request, workspace, owner, async (planner) => {
        const website = await planner.createProject("Website", "WEB");
        const shop = await planner.createProject("Shop", "SHOP", "T-shirt sizes");
        const office = await planner.createProject("Office", "OFF");
        await planner.createItem(website, "Write the copy");
        await planner.createItem(shop, "Take the photos");
        await planner.createItem(office, "Order the chairs");
        return findEstimate(await planner.findScale("T-shirt sizes"), "XL");
      });
      await page.goto(`/${workspace.slug}/projects/WEB/settings`);
      await submitSignInForm(page, owner, text);

      const estimation = page.getByRole("region", { name: text.estimation, exact: true }).first();
      const scale = estimation.getByRole("combobox", { name: text.scale });
      await expect(scale.locator("option:checked")).toHaveText(text.noEstimation);
      await scale.selectOption({ label: "Fibonacci" });
      await expect(scale).toHaveAccessibleDescription(text.readable);
      await estimation.getByRole("button", { name: text.saveScale }).click();
      await expect(estimation.getByRole("status")).toHaveText(text.scaleSaved);

      await page.goto(`/${workspace.slug}/work-items/WEB-1`);
      const estimate = estimateOf(page, text);
      await expect(estimate.locator("option")).toHaveText([
        text.none,
        "1",
        "2",
        "3",
        "5",
        "8",
        "13",
        "21",
      ]);
      await estimate.selectOption({ label: "5" });
      await expect(page.getByText(text.itemSaved)).toBeVisible();
      await page.reload();
      await expect(estimate.locator("option:checked")).toHaveText("5");

      const answers = await planWork(request, workspace, owner, async (planner) => {
        const { estimateLabel } = await planner.readItem("WEB-1");
        const refused = await planner.tryEstimate("WEB-1", foreign);
        const disabled = await planner.tryEstimate("OFF-1", foreign);
        return { estimateLabel, refused, disabled };
      });
      expect(answers).toEqual({
        estimateLabel: "5",
        refused: { status: 400, fields: ["estimateId"] },
        disabled: { status: 400, fields: ["estimateId"] },
      });

      await page.goto(`/${workspace.slug}/work-items/SHOP-1`);
      await expect(estimate.locator("option")).toHaveText([
        text.none,
        "XS",
        "S",
        "M",
        "L",
        "XL",
        "XXL",
      ]);
      await page.goto(`/${workspace.slug}/work-items/OFF-1`);
      await expect(page.getByRole("combobox", { name: text.priority })).toBeVisible();
      await expect(estimate).toHaveCount(0);
    });

    test("sums points up and only counts sizes", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const website = await planWork(request, workspace, owner, async (planner) => {
        const project = await planner.createProject("Website", "WEB", "Fibonacci");
        await planner.createItem(project, "Write", { estimate: "2", status: "Done" });
        await planner.createItem(project, "Draw", { estimate: "3", status: "Done" });
        await planner.createItem(project, "Build", { estimate: "5", status: "Doing" });
        await planner.createItem(project, "Test");
        await planner.createItem(project, "Print", { estimate: "8", status: "Dropped" });
        await planner.chooseScale(project, "T-shirt sizes");
        await planner.createItem(project, "Launch", { estimate: "M" });
        return project;
      });
      await page.goto(`/${workspace.slug}/projects/WEB`);
      await submitSignInForm(page, owner, text);

      const progress = page.getByRole("region", { name: text.progress, exact: true });
      await expect(listNumbers(progress)).toHaveText([...text.counts, ...text.noSum]);
      await expect(progress.getByText(text.withoutSum)).toBeVisible();

      await planWork(request, workspace, owner, (planner) =>
        planner.chooseScale(website, "Fibonacci"),
      );
      await page.reload();
      await expect(listNumbers(progress)).toHaveText([...text.counts, ...text.sum]);
    });
  });
}

const [ENGLISH] = LANGUAGES;

test("shows a renamed label in the work items that have it", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB", "T-shirt sizes");
    await planner.createItem(website, "Write the copy", { estimate: "M" });
  });
  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await submitSignInForm(page, owner);
  const estimate = estimateOf(page, ENGLISH);
  await expect(estimate.locator("option:checked")).toHaveText("M");
  const before = await estimate.inputValue();

  await page.goto(`/${workspace.slug}/work-item-settings/estimation`);
  await page.getByRole("button", { name: "Edit: T-shirt sizes" }).click();
  const form = page.getByRole("group", { name: "Edit T-shirt sizes" });
  await expect(form.getByLabel(/^Amount/)).toHaveCount(0);
  await form.getByRole("group", { name: "M", exact: true }).getByLabel("Label").fill("Medium");
  await form.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("The changes to T-shirt sizes are saved.")).toBeVisible();

  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await expect(estimate.locator("option:checked")).toHaveText("Medium");
  await expect(estimate).toHaveValue(before);
});

test("brings estimates back with their scale", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB", "Hours");
    await planner.createItem(website, "Write the copy", { estimate: "0.5" });
  });
  await page.goto(`/${workspace.slug}/projects/WEB/settings`);
  await submitSignInForm(page, owner);
  const estimation = page.getByRole("region", { name: "Estimation", exact: true }).first();
  const scale = estimation.getByRole("combobox", { name: "Scale" });
  await scale.selectOption({ label: "Days" });
  await estimation.getByRole("button", { name: "Save scale" }).click();
  await expect(estimation.getByRole("status")).toHaveText("The scale is saved.");
  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  const estimate = estimateOf(page, ENGLISH);
  await expect(estimate.locator("option:checked")).toHaveText("None");

  await planWork(request, workspace, owner, async (planner) => {
    const { projectId, listId } = await planner.readItem("WEB-1");
    await planner.chooseScale({ id: projectId, identifier: "WEB", listId }, "Hours");
  });
  await page.reload();
  await expect(estimate.locator("option:checked")).toHaveText("0.5");
});

test("creates an estimated work item from a draft and says that a move loses the estimate", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const website = await planWork(request, workspace, owner, async (planner) => {
    await planner.createProject("Shop", "SHOP", "Days");
    return planner.createProject("Website", "WEB", "Fibonacci");
  });
  await page.goto(`/${workspace.slug}/lists/${website.listId}`);
  await submitSignInForm(page, owner);
  await page.getByRole("main").getByRole("button", { name: "Create a work item" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Title").fill("Write the copy");
  await dialog.getByRole("combobox", { name: "Estimate" }).selectOption({ label: "8" });
  await dialog.getByRole("button", { name: "Save as draft" }).click();
  await expect(page.getByText("The draft is saved. Only you can see it.").first()).toBeVisible();
  await page.goto(`/${workspace.slug}/work-items/drafts`);
  await page.getByRole("button", { name: /^Continue/ }).click();
  await expect(
    dialog.getByRole("combobox", { name: "Estimate" }).locator("option:checked"),
  ).toHaveText("8");
  await dialog.getByRole("button", { name: "Create work item" }).click();
  await expect(page.getByText("WEB-1 is created.").first()).toBeVisible();

  await page.goto(`/${workspace.slug}/work-items/WEB-1`);
  await expect(estimateOf(page, ENGLISH).locator("option:checked")).toHaveText("8");
  await page.getByRole("button", { name: "Move", exact: true }).click();
  await dialog.getByRole("combobox", { name: "To list" }).selectOption({ index: 1 });
  const losses = dialog.getByRole("group", { name: "What is lost" });
  await expect(losses.getByRole("listitem")).toHaveText(["Estimate: 81 work item"]);
});

test("starts a work item with the estimate of a template", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const website = await planWork(request, workspace, owner, (planner) =>
    planner.createProject("Website", "WEB", "Fibonacci"),
  );
  await page.goto(`/${workspace.slug}/projects/WEB/settings`);
  await submitSignInForm(page, owner);
  const templates = page.getByRole("region", { name: "Templates", exact: true });
  await templates.getByLabel("Name", { exact: true }).fill("Article");
  await templates.getByRole("combobox", { name: "Estimate" }).selectOption({ label: "3" });
  await templates.getByRole("button", { name: "Create template" }).click();
  await expect(templates.getByText("Fills in: Estimate")).toBeVisible();

  await page.goto(`/${workspace.slug}/lists/${website.listId}`);
  await page.getByRole("main").getByRole("button", { name: "Create a work item" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("combobox", { name: "Template" }).selectOption({ label: "Article" });
  await expect(
    dialog.getByRole("combobox", { name: "Estimate" }).locator("option:checked"),
  ).toHaveText("3");
});

test("shows an estimate to somebody who reaches only a folder of the project", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const guest = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const folder = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB", "Fibonacci");
    const branch = await planner.createFolder(website, "Copy");
    await planner.createItem(branch.project, "Write the copy", { estimate: "5" });
    return branch;
  });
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
  const estimate = estimateOf(page, ENGLISH);
  await expect(estimate.locator("option:checked")).toHaveText("5");
  await expect(estimate).toHaveAccessibleDescription(
    "You cannot open the project, so its estimates are not available here.",
  );
});

test("reads out that a scale needs a value", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await page.goto(`/${workspace.slug}/work-item-settings/estimation`);
  await submitSignInForm(page, owner);
  const creation = page
    .getByRole("region", { name: "Create an estimation scale", exact: true })
    .locator("form");
  await creation.getByLabel("Name", { exact: true }).fill("Risk");
  await creation.getByRole("button", { name: "Create" }).click();
  const addValue = creation.getByRole("button", { name: "Add value" });
  await expect(addValue).toBeFocused();
  await expect(addValue).toHaveAccessibleDescription(
    "Add at least one value, and give each one a label of up to 100 characters.",
  );
});

for (const theme of ["light", "dark"] as const) {
  test(`fits estimation on a phone in the ${theme} theme`, async ({ page, request }) => {
    const owner = await createUser(request, ["user"]);
    const workspace = await createWorkspace(request, owner);
    await planWork(request, workspace, owner, async (planner) => {
      const website = await planner.createProject("Website", "WEB", "Hours");
      await planner.createItem(website, "Write the copy", { estimate: "0.5", status: "Done" });
      await planner.createItem(website, "Take the photos", { estimate: "8", status: "Doing" });
    });
    await savePreferences(request, owner, { theme });
    await page.setViewportSize(PHONE);
    await page.goto(`/${workspace.slug}/work-item-settings/estimation`);
    await submitSignInForm(page, owner);
    await page.getByRole("button", { name: "Edit: Hours" }).click();
    await expect(page.getByLabel("Amount in hours")).toHaveCount(8);

    const readWidth = () => page.evaluate(() => document.documentElement.scrollWidth);
    expect(await readWidth()).toBe(320);
    expect(await smallTargets(page, "main form")).toEqual([]);
    expect(await findFaintParts(page, "main")).toEqual([]);

    await page.goto(`/${workspace.slug}/projects/WEB`);
    await expect(page.getByText("0.5 of 8.5 completed")).toBeVisible();
    expect(await readWidth()).toBe(320);
    expect(await findFaintParts(page, "main")).toEqual([]);
  });
}
