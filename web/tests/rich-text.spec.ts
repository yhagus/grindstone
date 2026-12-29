import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { asAdministrator, asUser, createUser, findUserId } from "./support/accounts";
import type { Account } from "./support/accounts";
import {
  attachFile,
  attachmentsOf,
  ATTACHMENT_LANGUAGES,
  chooseFiles,
  readAttachments,
  saveFile,
  textFile,
} from "./support/attachments";
import { findFaintParts } from "./support/contrast";
import { apiUrl } from "./support/environment";
import { createItemIn, createPlace } from "./support/itemLifecycle";
import type { WorkPlace } from "./support/itemLifecycle";
import { PHONE } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import {
  descriptionOf,
  ENGLISH,
  fillDescription,
  RICH_TEXT_LANGUAGES,
  saveDescription,
} from "./support/richText";
import type { RichTextText } from "./support/richText";
import { submitSignInForm } from "./support/signIn";
import { changeWorkItem, readWorkItem } from "./support/workItems";
import { addMemberWith, assignRoles, grantOf } from "./support/workspaceRoles";

const READER = [grantOf("folder.view"), grantOf("work_item.view"), grantOf("work_item.view_field")];

/** Text from before descriptions had formatting, with much that means something in Markdown. */
const PLAIN_TEXT = [
  "Costs 2 * 3 * 4, see snake_case_name",
  "#4 is no heading, *this* is slanted",
  "",
  "    indented line",
  "  - and [ ] boxes",
  "",
  "",
  "<b>no markup</b> &amp; C:\\temp\\*.txt",
  "* one",
  "* two",
  "",
  "Last line",
].join("\n");

/** Creates "ATL-1: Ship it" with the description in a workspace of a new user. */
async function createDescribed(request: APIRequestContext, description: string) {
  const owner = await createUser(request, ["user"]);
  const place = await createPlace(request, owner);
  const item = await createItemIn(request, place, "Ship it");
  if (description) await changeWorkItem(request, place.workspace, owner, "ATL-1", { description });
  return { owner, place, item };
}

/** The same with a description that mentions "Secret Agent", who may no longer view the work item. */
async function createMentioningFormer(
  request: APIRequestContext,
  describe: (formerId: string) => string,
) {
  const created = await createDescribed(request, "");
  const { owner, place } = created;
  const former = await createUser(request, ["user"], "Secret Agent");
  await addMemberWith(request, place.workspace, owner, former, READER);
  const formerId = await readUserId(request, former);
  const description = describe(formerId);
  await changeWorkItem(request, place.workspace, owner, "ATL-1", { description });
  await assignRoles(request, place.workspace, owner, former, []);
  return { ...created, formerId };
}

function readUserId(request: APIRequestContext, account: Account): Promise<string> {
  return asAdministrator(request, (headers) => findUserId(request, headers, account));
}

async function openItem(
  page: Page,
  account: Account,
  { workspace }: WorkPlace,
  text: RichTextText = ENGLISH,
): Promise<void> {
  await page.goto(`/${workspace.slug}/work-items/ATL-1`);
  await submitSignInForm(page, account, text);
}

async function readDescription(
  request: APIRequestContext,
  { workspace, owner }: WorkPlace,
): Promise<string | undefined> {
  return (await readWorkItem(request, workspace, owner, "ATL-1")).description;
}

/** Records every change of a work item that the page sends. */
function watchChanges(page: Page): string[] {
  const changes: string[] = [];
  page.on("request", (request) => {
    if (request.method() === "PATCH") changes.push(request.url());
  });
  return changes;
}

for (const text of RICH_TEXT_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("formats a description with the keyboard, Markdown and the toolbar", async ({
      page,
      request,
    }) => {
      const { owner, place } = await createDescribed(request, "");
      await openItem(page, owner, place, text);
      const { editor, control } = descriptionOf(page, text);

      await editor.pressSequentially("## Plan");
      await editor.press("Enter");
      await editor.pressSequentially("Do ");
      await editor.press("ControlOrMeta+b");
      await editor.pressSequentially("this");
      await editor.press("ControlOrMeta+b");
      await editor.pressSequentially(" *first*, not 2*3*4 # or _x");
      await editor.press("Enter");
      await editor.pressSequentially("[ ] Ask");
      await editor.press("Enter");
      await editor.pressSequentially("Tell");
      await editor.getByRole("checkbox", { name: "Tell" }).click();
      await editor.press("Enter");
      await editor.press("Enter");
      await control(text.heading1).click();
      await expect(control(text.heading1)).toHaveAttribute("aria-pressed", "true");
      await editor.pressSequentially("End");
      await saveDescription(page, text);

      expect(await readDescription(request, place)).toBe(
        "## Plan\n\nDo **this** *first*, not 2\\*3\\*4 # or \\_x\n\n- [ ] Ask\n- [x] Tell\n\n# End",
      );
      await page.reload();
      await expect(editor.getByRole("heading", { name: "Plan", level: 2 })).toBeVisible();
      await expect(editor.locator("strong")).toHaveText("this");
      await expect(editor.locator("em")).toHaveText("first");
      await expect(editor.getByRole("checkbox", { name: "Tell" })).toBeChecked();
      await expect(editor.getByRole("checkbox", { name: "Ask" })).not.toBeChecked();
    });

    test("adds a link and refuses an address that is none", async ({ page, request }) => {
      const { owner, place } = await createDescribed(request, "Read the guide");
      await openItem(page, owner, place, text);
      const { editor, control } = descriptionOf(page, text);
      await editor.getByText("guide").dblclick();
      await control(text.link).click();
      const address = page.getByRole("textbox", { name: text.address });
      await expect(address).toBeFocused();

      await address.fill("javascript://alert(1)");
      await address.press("Enter");
      await expect(address).toHaveAccessibleDescription(text.invalidAddress);
      await address.fill("example.com/guide");
      await page.getByRole("button", { name: text.apply }).click();
      await expect(editor.getByRole("link", { name: "guide" })).toHaveAttribute(
        "href",
        "https://example.com/guide",
      );
      await expect(editor).toBeFocused();
      await saveDescription(page, text);

      expect(await readDescription(request, place)).toBe(
        "Read the [guide](https://example.com/guide)",
      );
    });

    test("mentions somebody with the keyboard and never shows an unknown name", async ({
      page,
      request,
    }) => {
      const { owner, place, formerId } = await createMentioningFormer(
        request,
        (id) => `Ask [@Secret Agent](mention:${id})`,
      );
      const ada = await createUser(request, ["user"]);
      await addMemberWith(request, place.workspace, owner, ada, READER);
      await openItem(page, owner, place, text);
      const { editor } = descriptionOf(page, text);
      await expect(editor).toHaveText(`Ask ${text.someone}`);

      await editor.press("ControlOrMeta+End");
      await editor.pressSequentially(" or @zzz");
      await expect(page.getByText(text.nobody)).toBeVisible();
      await editor.press("Backspace");
      await editor.press("Backspace");
      await editor.press("Backspace");
      const people = page.getByRole("listbox", { name: text.people });
      await expect(people.getByRole("option")).toHaveCount(2);
      await editor.pressSequentially(ada.email.slice(0, 12));
      await expect(people.getByRole("option")).toHaveCount(1);
      await expect(people.getByRole("option")).toContainText(ada.email);
      await editor.press("Enter");
      await expect(people).toHaveCount(0);
      await expect(editor).toHaveText(`Ask ${text.someone} or @${ada.name} `);
      await editor.pressSequentially("today");
      await saveDescription(page, text);

      const saved = await readDescription(request, place);
      expect(saved).toMatch(
        new RegExp(
          `^Ask \\[@Secret Agent\\]\\(mention:${formerId}\\) or \\[@${ada.name}\\]\\(mention:[0-9a-f-]{36}\\) today$`,
        ),
      );
      await expect(page.getByText("Secret Agent")).toHaveCount(0);
    });

    test("refers to a file that was just attached, which a reader can download", async ({
      page,
      request,
    }) => {
      const { owner, place, item } = await createDescribed(request, "See ");
      const reader = await createUser(request, ["user"]);
      await addMemberWith(request, place.workspace, owner, reader, READER);
      await openItem(page, owner, place, text);
      const { editor, control } = descriptionOf(page, text);
      await expect(editor).toHaveText("See ");
      const words = ATTACHMENT_LANGUAGES.find(({ locale }) => locale === text.locale);
      const { choose, files } = attachmentsOf(page, words);
      await chooseFiles(page, choose, [textFile("notes.txt")]);
      await expect(files).toHaveCount(1);

      await editor.press("ControlOrMeta+End");
      await control(text.attach).click();
      const offered = page.getByRole("listbox", { name: text.files });
      await expect(offered.getByRole("option")).toHaveText(["notes.txt"]);
      await offered.getByRole("option").click();
      await expect(editor.getByRole("button", { name: text.download("notes.txt") })).toBeVisible();
      await saveDescription(page, text);
      const [attached] = (await readAttachments(request, place, item)).items;
      expect(await readDescription(request, place)).toBe(
        `See [notes.txt](attachment:${attached?.id})`,
      );

      await page.context().clearCookies();
      await openItem(page, reader, place, text);
      await expect(page.getByRole("heading", { name: "Ship it" })).toBeVisible();
      const description = page.getByRole("region", { name: text.description });
      await expect(editor).toHaveCount(0);
      const download = description.getByRole("button", { name: text.download("notes.txt") });
      const saved = await saveFile(page, download);
      expect(saved.name).toBe("notes.txt");
      expect(saved.bytes.toString()).toBe("Known bytes");
    });
  });
}

test("neither changes nor saves an older plain text that nobody edits", async ({
  page,
  request,
}) => {
  const { owner, place } = await createDescribed(request, PLAIN_TEXT);
  await openItem(page, owner, place);
  const { editor } = descriptionOf(page);
  const changes = watchChanges(page);
  await expect(editor).toContainText("Costs 2 * 3 * 4, see snake_case_name#4 is no");
  await expect(editor).toContainText("    indented line");
  await expect(editor).toContainText("<b>no markup</b> &amp; C:\\temp*.txt");
  await expect(editor.getByRole("heading")).toHaveCount(0);

  await editor.click();
  await editor.press("ControlOrMeta+End");
  await editor.press("ArrowUp");
  await editor.press("x");
  await editor.press("Backspace");
  await page.getByRole("textbox", { name: "Title", exact: true }).focus();
  // The change of the title would come after one of the description.
  await page.getByRole("textbox", { name: "Title", exact: true }).fill("Ship it now");
  await page.getByRole("textbox", { name: "Title", exact: true }).press("Enter");
  await expect.poll(() => changes.length).toBe(1);
  await expect(page.getByText("All changes are saved.")).toBeVisible();
  expect(await readDescription(request, place)).toBe(PLAIN_TEXT);

  await editor.getByText("Last line").click();
  await editor.press("End");
  await editor.pressSequentially("!");
  await saveDescription(page);
  expect(await readDescription(request, place)).toBe(`${PLAIN_TEXT}!`);
});

test("shows formatting, and markup as text, to somebody who may only read", async ({
  page,
  request,
}) => {
  const markdown = [
    "# Goal",
    "",
    "Line one",
    "line two **bold** ~~old~~ `a*b` [guide](https://example.com/g) [bad](javascript:alert(1))",
    "",
    "<img src=x onerror=\"document.title='hacked'\"> <script>alert(1)</script>",
    "",
    "1. First",
    "   - Inner",
    "2. Second",
    "",
    "> Quote",
    "",
    "```js",
    "let a = '<i>';",
    "```",
    "",
    "- [x] Done",
    "- [ ] Open",
    "",
    "---",
  ].join("\n");
  const { owner, place } = await createDescribed(request, markdown);
  const reader = await createUser(request, ["user"]);
  await addMemberWith(request, place.workspace, owner, reader, READER);
  await openItem(page, reader, place);
  const description = page.getByRole("region", { name: "Description" });

  await expect(description.getByRole("heading", { name: "Goal", level: 1 })).toBeVisible();
  await expect(description.getByText("Line one")).toHaveText(
    "Line oneline two bold old a*b guide [bad](javascript:alert(1))",
  );
  await expect(description.getByRole("link")).toHaveCount(1);
  await expect(description.getByRole("link", { name: "guide" })).toHaveAttribute(
    "rel",
    "noopener noreferrer",
  );
  await expect(description.getByText("<script>alert(1)</script>")).toBeVisible();
  await expect(description.locator("img, script")).toHaveCount(0);
  await expect(description.locator("ol > li")).toHaveText(["FirstInner", "Second"]);
  await expect(description.getByRole("blockquote")).toHaveText("Quote");
  await expect(description.locator("pre")).toHaveText("let a = '<i>';");
  await expect(description.getByRole("checkbox", { name: "Done" })).toBeChecked();
  await expect(description.getByRole("checkbox", { name: "Open" })).toBeDisabled();
  await expect(description.getByRole("separator")).toHaveCount(1);
});

test("shows the names that the API resolves, in place of those in the text", async ({
  page,
  request,
}) => {
  const { owner, place, item } = await createDescribed(request, "");
  const ben = await createUser(request, ["user"], "Ben Carter");
  await addMemberWith(request, place.workspace, owner, ben, READER);
  await attachFile(request, place, item, textFile("new.txt"));
  const [file] = (await readAttachments(request, place, item)).items;
  const benId = await readUserId(request, ben);
  await changeWorkItem(request, place.workspace, owner, "ATL-1", {
    description: `Ask [@Former Name](mention:${benId}) about [old.txt](attachment:${file?.id})`,
  });
  await openItem(page, ben, place);
  const description = page.getByRole("region", { name: "Description" });
  await expect(description).toContainText("Ask @Ben Carter about new.txt");

  // The API names only what the user may see now.
  await page.route("**/work-item-addresses/ATL-1", async (route) => {
    const response = await route.fetch();
    const json = {
      ...(await response.json()),
      descriptionMentions: [],
      descriptionAttachments: [],
    };
    await route.fulfill({ response, json });
  });
  await page.reload();
  await expect(description).toContainText("Ask someone about file");
  await expect(description).not.toContainText("old.txt");
});

test("keeps an edit after somebody else changed the description", async ({ page, request }) => {
  const { owner, place, formerId } = await createMentioningFormer(
    request,
    (id) => `[@Secret Agent](mention:${id})`,
  );
  await openItem(page, owner, place);
  const { editor } = descriptionOf(page);
  await editor.press("ControlOrMeta+End");
  await editor.pressSequentially(" mine");
  await changeWorkItem(request, place.workspace, owner, "ATL-1", {
    description: `**Theirs** [@Secret Agent](mention:${formerId})`,
  });
  const group = page.getByRole("group", { name: "Description", exact: true });
  const alert = group.getByRole("alert");
  await expect(alert).toContainText("Somebody changed this work item in the meantime");
  await expect(alert.locator("strong")).toHaveText("Theirs");
  await expect(alert).toContainText("Theirs someone");
  await expect(alert).not.toContainText("Secret Agent");
  await expect(editor).toHaveText("someone mine");
  expect(await findFaintParts(page, "[role=alert]")).toEqual([]);

  await alert.getByRole("button", { name: "Discard my input" }).click();
  await expect(editor).toHaveText("Theirs someone");
  await expect(alert).toHaveCount(0);
});

test("counts the characters as the API does and refuses too many", async ({ page, request }) => {
  const { owner, place } = await createDescribed(request, `${"👍".repeat(49_998)}x`);
  await openItem(page, owner, place);
  const { editor } = descriptionOf(page);
  await expect(editor).toHaveAccessibleDescription("49,999 of 50,000 characters");
  await editor.press("ControlOrMeta+End");
  await editor.pressSequentially("yz");
  await expect(editor).toHaveAccessibleDescription(
    "This text has 50,001 characters. Shorten it to 50,000 or fewer.",
  );
  await expect(editor).toHaveAttribute("aria-invalid", "true");
  await editor.press("Backspace");
  await saveDescription(page);
  expect(await readDescription(request, place)).toBe(`${"👍".repeat(49_998)}xy`);
});

test("reads several pasted lines as Markdown", async ({ page, request, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  const { owner, place } = await createDescribed(request, "");
  await openItem(page, owner, place);
  const { editor } = descriptionOf(page);
  await expect(editor).toBeVisible();
  await page.evaluate(() => navigator.clipboard.writeText("## Steps\n\n- one\n- **two**"));
  await editor.press("ControlOrMeta+v");
  await expect(editor.getByRole("heading", { name: "Steps" })).toBeVisible();
  await saveDescription(page);
  expect(await readDescription(request, place)).toBe("## Steps\n\n- one\n- **two**");
});

test("creates a work item with a formatted description, also from a draft", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const place = await createPlace(request, owner);
  await page.goto(`/${place.workspace.slug}/lists/${place.listId}`);
  await submitSignInForm(page, owner);
  await page.getByRole("main").getByRole("button", { name: "Create a work item" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Title").fill("Write the copy");
  const { editor, toolbar } = descriptionOf(dialog);
  await expect(toolbar.getByRole("button", { name: ENGLISH.attach })).toHaveCount(0);
  await fillDescription(dialog, ["Ask @"]);
  const people = dialog.getByRole("listbox", { name: ENGLISH.people });
  await expect(people.getByRole("option")).toHaveCount(1);
  await editor.press("Escape");
  await expect(people).toHaveCount(0);
  await expect(dialog).toBeVisible();
  await editor.press("Backspace");
  await editor.pressSequentially("@");
  await editor.press("Enter");
  await expect(editor).toHaveText(`Ask @${owner.name} `);
  await dialog.getByRole("button", { name: "Save as draft" }).click();
  await expect(page.getByText("The draft is saved. Only you can see it.").first()).toBeVisible();

  await page.goto(`/${place.workspace.slug}/work-items/drafts`);
  await page.getByRole("button", { name: /^Continue/ }).click();
  await expect(editor).toHaveText(`Ask @${owner.name}`);
  await dialog.getByRole("button", { name: "Create work item" }).click();
  await expect(page.getByText("ATL-1 is created.").first()).toBeVisible();
  expect(await readDescription(request, place)).toMatch(
    new RegExp(`^Ask \\[@${owner.name}\\]\\(mention:[0-9a-f-]{36}\\) ?$`),
  );
});

test("creates a work item from a draft whose references are out of date", async ({
  page,
  request,
}) => {
  const { owner, place, formerId } = await createMentioningFormer(request, () => "");
  const values = {
    title: "Write the copy",
    description: `# Ask\n\n- [@Secret Agent](mention:${formerId}) about [old.txt](attachment:${formerId})`,
  };
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${place.workspace.id}/work-item-drafts`;
    const creation = await request.post(url, { headers, data: { listId: place.listId, values } });
    expect(creation.status(), await creation.text()).toBe(201);
  });
  await page.goto(`/${place.workspace.slug}/work-items/drafts`);
  await submitSignInForm(page, owner);
  await page.getByRole("button", { name: /^Continue/ }).click();
  const dialog = page.getByRole("dialog");
  await expect(descriptionOf(dialog).editor).toHaveText("Asksomeone about file");
  await expect(
    dialog.getByText(/^This text mentions somebody who cannot view this list/),
  ).toBeVisible();
  await dialog.getByRole("button", { name: "Create work item" }).click();
  await expect(page.getByText("ATL-2 is created.").first()).toBeVisible();
  const { description } = await readWorkItem(request, place.workspace, owner, "ATL-2");
  expect(description).toBe("# Ask\n\n- someone about file");
});

test("fills in a formatted description from a template", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const place = await createPlace(request, owner);
  await page.goto(`/${place.workspace.slug}/projects/ATL/settings`);
  await submitSignInForm(page, owner);
  const creation = page.getByRole("region", { name: "Create a template" });
  await creation.getByLabel("Name", { exact: true }).fill("Bug");
  const values = creation.getByRole("group", { name: "What it fills in" });
  await fillDescription(values, ["# Steps", "Do **this**"]);
  await expect(values.getByRole("button", { name: ENGLISH.mention })).toHaveCount(0);
  await creation.getByRole("button", { name: "Create template" }).click();
  await expect(page.getByRole("region", { name: "All templates" })).toContainText("Bug");

  await page.goto(`/${place.workspace.slug}/lists/${place.listId}`);
  await page.getByRole("main").getByRole("button", { name: "Create a work item" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("combobox", { name: "Template" }).selectOption({ label: "Bug" });
  const { editor } = descriptionOf(dialog);
  await expect(editor.getByRole("heading", { name: "Steps", level: 1 })).toBeVisible();
  await dialog.getByLabel("Title").fill("It breaks");
  await dialog.getByRole("button", { name: "Create work item" }).click();
  await expect(page.getByText("ATL-1 is created.").first()).toBeVisible();
  expect(await readDescription(request, place)).toBe("# Steps\n\nDo **this**");
});

test("reaches every control with the arrow keys and leaves with Tab", async ({ page, request }) => {
  const { owner, place } = await createDescribed(request, "Text");
  await openItem(page, owner, place);
  const { editor, control } = descriptionOf(page);
  await control(ENGLISH.bold).focus();
  await page.keyboard.press("Home");
  await expect(control(ENGLISH.heading1)).toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(control(ENGLISH.attach)).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowRight");
  await expect(control(ENGLISH.heading2)).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(editor).toBeFocused();
  await expect(editor.getByRole("heading", { name: "Text", level: 2 })).toBeVisible();
  await page.keyboard.press("Shift+Tab");
  await expect(control(ENGLISH.heading2)).toBeFocused();
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  await expect(editor).not.toBeFocused();
});

for (const theme of ["light", "dark"] as const) {
  test(`fits a phone and stays readable in the ${theme} theme`, async ({ page, request }) => {
    await page.setViewportSize(PHONE);
    const { owner, place, item } = await createMentioningFormer(
      request,
      (id) => `> Quote with \`code\`\n\n### Small\n\n[@X](mention:${id}) https://example.com/a`,
    );
    await savePreferences(request, owner, { theme });
    await attachFile(request, place, item, textFile("notes.txt"));
    await openItem(page, owner, place);
    const { editor, control } = descriptionOf(page);
    await editor.press("ControlOrMeta+End");
    await control(ENGLISH.attach).click();
    await expect(page.getByRole("listbox", { name: ENGLISH.files })).toBeVisible();
    await expect(control(ENGLISH.link)).toHaveAttribute("aria-pressed", "true");
    const region = "[role=group][aria-label=Description]";
    expect(await findFaintParts(page, region)).toEqual([]);
    const box = await control(ENGLISH.bold).boundingBox();
    expect(Math.min(box?.width ?? 0, box?.height ?? 0)).toBeGreaterThanOrEqual(44);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(320);
  });
}
