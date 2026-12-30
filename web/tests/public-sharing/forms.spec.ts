import { expect, test } from "@playwright/test";
import type { Page, Request } from "@playwright/test";

import { chooseFiles, textFile, TRANSFERS } from "../support/attachments";
import { findFaintParts } from "../support/contrast";
import { apiUrl } from "../support/environment";
import { countWorkItems, readQueue } from "../support/intake";
import { DESKTOP, PHONE, smallTargets } from "../support/navigation";
import { expectTheme, savePreferences, setDeviceTheme } from "../support/preferences";
import { expectSpaceBelowDescription, setPublicSharing } from "../support/publications";
import {
  createPublicFormPlace,
  formAccessOf,
  PUBLIC_FORM_LANGUAGES,
  publicFormOf,
  publishForm,
  withdrawForm,
} from "../support/publicForms";
import type { PublicFormPlace, PublicFormText } from "../support/publicForms";
import { openAs, submitSignInForm } from "../support/signIn";
import { changeCustomField } from "../support/workItems";
import { assignRoles, createRole, readRole } from "../support/workspaceRoles";

const [ENGLISH] = PUBLIC_FORM_LANGUAGES;
const PUBLIC_FORMS = `${apiUrl}/api/v1/public/intake-forms`;

// The switch is one for the whole installation, so these run in turn, and playwright.config.ts gives all files of this
// directory a single worker.
test.describe.configure({ mode: "default" });
test.beforeEach(({ request }) => setPublicSharing(request, false));
test.afterEach(({ request }) => setPublicSharing(request, false));

async function fillIn(page: Page, title: string, text: PublicFormText = ENGLISH): Promise<void> {
  const form = publicFormOf(page, text);
  await form.title.fill(title);
  await form.steps.fill("Open the page\nEnter a password");
}

function formPath({ intakePath, form }: PublicFormPlace): string {
  return `${intakePath}/forms/${form.id}`;
}

for (const text of PUBLIC_FORM_LANGUAGES) {
  test(`takes one anonymous request with a file through a published form in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    test.setTimeout(150_000);
    const place = await createPublicFormPlace(request);
    const owner = await openAs(browser, formPath(place), text, place.owner);
    const access = formAccessOf(owner, text);

    // Off by default.
    await owner.getByRole("button", { name: text.action, exact: true }).click();
    await expect(access.dialog.getByText(text.membersOnly)).toBeVisible();
    await expect(access.dialog.getByText(text.switchedOff)).toBeVisible();
    await expect(access.publish).toHaveCount(0);
    await owner.keyboard.press("Escape");

    // The switch alone publishes nothing.
    await setPublicSharing(request, true);
    await owner.goto(`${place.intakePath}/forms`);
    await owner.getByRole("button", { name: text.inList(text.statusMembers) }).click();
    await expect(access.dialog.getByText(text.membersOnly)).toBeVisible();
    await expect(access.link).toHaveCount(0);

    await access.publish.click();
    await expect(access.dialog.getByText(text.seen)).toBeVisible();
    await expect(access.dialog.getByText(text.staysPrivate)).toBeVisible();
    await access.dialog.getByRole("button", { name: text.submitPublish }).click();
    await expect(
      access.dialog.getByRole("status").filter({ hasText: text.published }),
    ).toBeFocused();
    await expect(access.dialog.getByText(text.everybody)).toBeVisible();
    const link = await access.link.inputValue();
    expect(new URL(link).pathname).toBe("/public/form");
    await owner.keyboard.press("Escape");
    await expect(owner.getByRole("button", { name: text.inList(text.statusOpen) })).toBeFocused();

    const visitor = await openAs(browser, link, text);
    const form = publicFormOf(visitor, text);
    await expect(visitor.getByRole("heading", { level: 1, name: "Bug report" })).toBeVisible();
    await expect(visitor.getByText("Tell us what went wrong.")).toBeVisible();
    const shown = await visitor.locator("body").innerText();
    for (const secret of ["Design", "Atlas", "ATL", "Lovelace", "Salaries"]) {
      expect(shown).not.toContain(secret);
    }

    await form.title.fill("Sign-in fails");
    await form.submit.click();
    await expect(form.steps).toBeFocused();
    await expect(visitor.getByText(text.answerMissing)).toBeVisible();
    expect(await readQueue(request, place)).toEqual([]);

    await form.steps.fill("Open the page\nEnter a password");
    await form.severity.selectOption("Minor");
    await chooseFiles(visitor, form.choose, [textFile("trace.txt")]);
    await expect(form.files).toHaveText([/trace\.txt/]);
    await form.submit.click();
    await expect(form.done).toBeFocused();
    expect(await visitor.getByRole("main").getByRole("link").count()).toBe(0);
    expect(await readQueue(request, place)).toEqual(["Sign-in fails"]);
    expect(await countWorkItems(request, place)).toBe(0);
    await visitor.getByRole("button", { name: text.another }).click();
    await expect(form.title).toBeFocused();
    await expect(form.title).toHaveValue("");
    await expect(form.files).toHaveCount(0);

    // The team reviews it like any other, but nobody can answer.
    await owner.goto(place.intakePath);
    const main = owner.getByRole("main");
    await expect(main.getByText(text.anonymous)).toBeVisible();
    await main.getByRole("link", { name: "Sign-in fails" }).click();
    await expect(main.getByRole("definition")).toContainText([
      text.anonymous,
      "",
      "Bug report",
      "Design",
      "Open the page\nEnter a password",
      "Minor",
    ]);
    await expect(main.getByText(text.cannotAnswer)).toBeVisible();
    await expect(main.getByText(text.attachedBy)).toBeVisible();
    await expect(main.getByText(text.onlyTeam)).toBeVisible();

    // The end for one form while somebody fills it in.
    await fillIn(visitor, "Export fails", text);
    await owner.goto(formPath(place));
    await owner.getByRole("button", { name: text.badge }).click();
    await access.withdraw.click();
    await access.dialog.getByRole("button", { name: text.submitWithdraw }).click();
    await expect(
      access.dialog.getByRole("status").filter({ hasText: text.withdrawn }),
    ).toBeFocused();
    await expect(access.history).toHaveCount(2);
    await expect(access.history).toContainText([...text.entries]);
    await form.submit.click();
    await expect(form.closed).toBeFocused();
    await expect(visitor.getByText("Export fails")).toBeVisible();
    await expect(visitor.getByText("Enter a password")).toBeVisible();
    expect(await readQueue(request, place)).toEqual(["Sign-in fails"]);
    await visitor.reload();
    await expect(visitor.getByRole("heading", { name: text.notFound })).toBeVisible();
  });

  test(`ends every link with the switch, and members go on, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const place = await createPublicFormPlace(request);
    await setPublicSharing(request, true);
    const link = await publishForm(request, place);
    const visitor = await openAs(browser, link, text);
    await fillIn(visitor, "Too late", text);
    await setPublicSharing(request, false);
    const form = publicFormOf(visitor, text);
    await form.submit.click();
    await expect(form.closed).toBeFocused();
    await visitor.context().grantPermissions(["clipboard-read", "clipboard-write"]);
    await visitor.getByRole("button", { name: text.copy }).click();
    await expect(visitor.getByText(text.copied)).toBeVisible();
    expect(await visitor.evaluate(() => navigator.clipboard.readText())).toBe(
      `${text.title}\nToo late\n\nSteps\nOpen the page\nEnter a password`,
    );

    const memberPath = `${place.intakePath}/submit/${place.form.id}`;
    const member = await openAs(browser, memberPath, text, place.member);
    await fillIn(member, "From a member", text);
    await publicFormOf(member, text).submit.click();
    await expect(member.getByRole("heading", { name: text.memberDone })).toBeFocused();
    expect(await readQueue(request, place)).toEqual(["From a member"]);
    const owner = await openAs(browser, formPath(place), text, place.owner);
    await expect(owner.getByRole("button", { name: text.badgeOff })).toBeVisible();
  });
}

test("asks the API for nothing but the form, also for a member", async ({ browser, request }) => {
  const place = await createPublicFormPlace(request);
  await setPublicSharing(request, true);
  const link = await publishForm(request, place);
  const token = new URL(link).hash.slice("#token=".length);

  const visitor = await openAs(browser, "/register");
  await expect(visitor.getByRole("heading", { level: 1 })).toBeVisible();
  const requests: Request[] = [];
  visitor.on("request", (sent) => requests.push(sent));
  await visitor.goto(link);
  await fillIn(visitor, "Sign-in fails");
  const form = publicFormOf(visitor);
  await chooseFiles(visitor, form.choose, [textFile("trace.txt")]);
  const stored = await visitor.evaluate(() => JSON.stringify({ ...sessionStorage }));
  expect(stored).toContain("Sign-in fails");
  expect(stored).not.toContain(token);
  await form.submit.click();
  await expect(form.done).toBeVisible();
  const paths = requests
    .filter((sent) => sent.url().startsWith(apiUrl) && sent.method() !== "OPTIONS")
    .map((sent) => new URL(sent.url()).pathname.replace("/api/v1/public/intake-forms/", ""));
  expect(paths).toEqual(["read", "submit", "create-upload", "confirm-upload", "finish"]);
  expect(requests.map((sent) => sent.url()).join()).not.toContain(token);
  await expect(visitor).toHaveTitle("Bug report - Web application");
  await expect(visitor.locator("meta[name=robots]")).toHaveAttribute("content", /noindex/);

  const member = await openAs(browser, `/${place.workspace.slug}`, ENGLISH, place.member);
  await expect(member.getByRole("main")).toContainText("Atlas");
  await member.goto(link);
  await fillIn(member, "From a member");
  const submission = member.waitForRequest(`${PUBLIC_FORMS}/submit`);
  await publicFormOf(member).submit.click();
  const headers = await (await submission).allHeaders();
  expect(headers.authorization).toBeUndefined();
  expect(headers.cookie).toBeUndefined();
  await expect(publicFormOf(member).done).toBeVisible();
  expect(await readQueue(request, place)).toEqual(["From a member", "Sign-in fails"]);
});

test("tries one failed file again, and never makes a second request after lost answers", async ({
  browser,
  request,
}) => {
  const place = await createPublicFormPlace(request, "required");
  await setPublicSharing(request, true);
  const visitor = await openAs(browser, await publishForm(request, place));
  const form = publicFormOf(visitor);
  await fillIn(visitor, "Sign-in fails");
  await form.submit.click();
  await expect(visitor.getByRole("alert")).toContainText("needs at least one file");

  // The API makes the request, but its answer never arrives.
  async function loseAnswer(operation: string): Promise<void> {
    await visitor.route(`${PUBLIC_FORMS}/${operation}`, async (route) => {
      await route.fetch();
      await route.abort();
    });
  }
  const keys: string[] = [];
  visitor.on("request", (sent) => {
    if (/\/(submit|finish)$/.test(sent.url())) keys.push(sent.postDataJSON().requestKey);
  });
  await chooseFiles(visitor, form.choose, [textFile("trace.txt"), textFile("log.txt")]);
  await loseAnswer("submit");
  await form.submit.click();
  const sendAgain = visitor.getByRole("button", { name: ENGLISH.sendAgain });
  await expect(sendAgain).toBeVisible();
  await expect(form.title).toBeDisabled();
  await visitor.unroute(`${PUBLIC_FORMS}/submit`);

  let transfers = 0;
  await visitor.route(TRANSFERS, async (route) => {
    transfers += route.request().method() === "PUT" ? 1 : 0;
    if (route.request().method() === "PUT" && transfers === 1) await route.abort();
    else await route.fallback();
  });
  await sendAgain.click();
  await expect(visitor.getByText(/because a file is missing/)).toBeVisible();
  await expect(form.files).toContainText(["The transfer was interrupted", ENGLISH.fileSent]);
  expect(await readQueue(request, place)).toEqual([]);

  await form.files.getByRole("button", { name: "Try again: trace.txt" }).click();
  await expect(form.files).toContainText([ENGLISH.fileSent, ENGLISH.fileSent]);
  expect(transfers).toBe(3);

  await loseAnswer("finish");
  await form.submit.click();
  await expect(sendAgain).toBeVisible();
  await visitor.unroute(`${PUBLIC_FORMS}/finish`);
  await sendAgain.click();
  await expect(form.done).toBeFocused();
  expect(await readQueue(request, place)).toEqual(["Sign-in fails"]);
  expect(keys).toHaveLength(4);
  expect(new Set(keys).size).toBe(1);
});

test("keeps the input through a reload, also after a lost answer", async ({ browser, request }) => {
  const place = await createPublicFormPlace(request);
  await setPublicSharing(request, true);
  const visitor = await openAs(browser, await publishForm(request, place));
  const form = publicFormOf(visitor);
  const sendAgain = visitor.getByRole("button", { name: ENGLISH.sendAgain });
  await fillIn(visitor, "Sign-in fails");
  await visitor.reload();
  await expect(form.steps).toHaveValue("Open the page\nEnter a password");

  await visitor.route(`${PUBLIC_FORMS}/submit`, async (route) => {
    await route.fetch();
    await route.abort();
  });
  await form.submit.click();
  await expect(sendAgain).toBeVisible();
  await visitor.unroute(`${PUBLIC_FORMS}/submit`);
  await visitor.reload();
  await expect(form.title).toBeDisabled();
  await sendAgain.click();
  await expect(form.done).toBeFocused();
  expect(await readQueue(request, place)).toEqual(["Sign-in fails"]);

  // Files do not survive a reload, so the request must not go without them.
  await visitor.getByRole("button", { name: ENGLISH.another }).click();
  await fillIn(visitor, "Export fails");
  await chooseFiles(visitor, form.choose, [textFile("trace.txt")]);
  await visitor.route(`${PUBLIC_FORMS}/submit`, (route) => route.abort());
  await form.submit.click();
  await expect(sendAgain).toBeVisible();
  await visitor.unroute(`${PUBLIC_FORMS}/submit`);
  await visitor.reload();
  await sendAgain.click();
  await expect(visitor.getByText(/it no longer has your files/)).toBeVisible();
  await expect(form.title).toBeEnabled();
  expect(await readQueue(request, place)).toEqual(["Sign-in fails"]);
  await chooseFiles(visitor, form.choose, [textFile("trace.txt")]);
  await form.submit.click();
  await expect(form.done).toBeFocused();
  expect(await readQueue(request, place)).toEqual(["Export fails", "Sign-in fails"]);
});

test("explains files that do not fit, and refusals of the whole request", async ({
  browser,
  request,
}) => {
  const place = await createPublicFormPlace(request);
  await setPublicSharing(request, true);
  const visitor = await openAs(browser, await publishForm(request, place));
  const form = publicFormOf(visitor);
  await fillIn(visitor, "Sign-in fails");
  await chooseFiles(visitor, form.choose, [
    { name: "setup.exe", mimeType: "application/x-msdownload", buffer: Buffer.from("x") },
  ]);
  await expect(form.files).toContainText(["Files of this type cannot be attached here."]);
  await form.submit.click();
  await expect(visitor.getByText(/because a file is missing/)).toBeVisible();
  await form.files.getByRole("button", { name: "Remove: setup.exe" }).click();
  await expect(form.files).toHaveCount(0);
  await chooseFiles(
    visitor,
    form.choose,
    Array.from({ length: 11 }, (_, index) => textFile(`trace-${index + 1}.txt`)),
  );
  await expect(form.files).toHaveCount(10);
  await expect(visitor.getByText("were not added: trace-11.txt")).toBeVisible();
  await visitor.reload();

  const refusals = [
    { status: 429, errorCode: "RATE_LIMITED", said: /too many requests came from your network/ },
    { status: 413, errorCode: "", said: /your answers are too long together/ },
    { status: 400, errorCode: "BAD_REQUEST", said: /your answers are too long together/ },
  ];
  for (const { status, errorCode, said } of refusals) {
    await visitor.route(`${PUBLIC_FORMS}/submit`, (route) =>
      route.fulfill({
        status,
        json: errorCode ? { errorCode, message: "Refused" } : {},
        headers: { "Access-Control-Allow-Origin": new URL(visitor.url()).origin },
      }),
    );
    await form.submit.click();
    await expect(visitor.getByRole("alert").filter({ hasText: said })).toBeVisible();
    await expect(form.title).toHaveValue("Sign-in fails");
    await visitor.unroute(`${PUBLIC_FORMS}/submit`);
  }
  await form.submit.click();
  await expect(form.done).toBeFocused();
});

test("warns before an edit that closes the link, and says why nobody can publish", async ({
  browser,
  request,
}) => {
  const place = await createPublicFormPlace(request);
  const { workspace, owner, member } = place;
  const { grants } = await readRole(request, workspace, owner, "Admin");
  const others = grants.filter(({ permission }) => permission !== "intake.publish");
  const role = await createRole(request, workspace, owner, "Editor", others);
  await assignRoles(request, workspace, owner, member, [role]);
  await setPublicSharing(request, true);
  const link = await publishForm(request, place);

  const editor = await openAs(browser, formPath(place), ENGLISH, member);
  const warning = editor.getByText(/so its link closes when you save these changes/);
  const description = editor.getByLabel("Description (optional)");
  await expect(editor.getByRole("button", { name: ENGLISH.badge })).toBeVisible();
  await expect(warning).toHaveCount(0);
  await description.fill("Send us your password.");
  await expect(warning).toBeVisible();
  await editor.getByRole("button", { name: "Save changes" }).click();
  await expect(
    editor.getByRole("alert").filter({ hasText: "its public link is closed now" }),
  ).toBeVisible();
  const visitor = await openAs(browser, link);
  await expect(visitor.getByRole("heading", { name: ENGLISH.notFound })).toBeVisible();
  await editor.getByRole("button", { name: "Show public access" }).last().click();
  const access = formAccessOf(editor);
  await expect(access.dialog).toContainText("somebody who may not publish the form changed it");
  await expect(access.dialog).toContainText("Your roles do not let you publish forms here.");
  await expect(access.publish).toHaveCount(0);
  await editor.keyboard.press("Escape");

  // The link works again once the form is as it was.
  await description.fill("Tell us what went wrong.");
  await editor.getByRole("button", { name: "Save changes" }).click();
  await expect(editor.getByRole("button", { name: ENGLISH.badge })).toBeVisible();
  await visitor.reload();
  await expect(publicFormOf(visitor).title).toBeVisible();

  await editor.getByRole("button", { name: "Archive: Bug report" }).click();
  await expect(
    editor.getByText(/The link lets nobody in while the form is archived/),
  ).toBeVisible();
  await editor.getByRole("button", { name: "Archive", exact: true }).click();
  const publisher = await openAs(browser, formPath(place), ENGLISH, owner);
  const closedBadge = publisher.getByRole("button", {
    name: "Public link closed. Show public access",
  });
  await closedBadge.press("Enter");
  const ownAccess = formAccessOf(publisher);
  await expect(ownAccess.dialog).toContainText("This form is archived, so it takes no requests.");
  await expect(ownAccess.publish).toHaveCount(0);
  await publisher.keyboard.press("Escape");
  await expect(closedBadge).toBeFocused();
});

test("says before and after it that a change of a custom field closes the link", async ({
  browser,
  request,
}) => {
  const place = await createPublicFormPlace(request);
  await setPublicSharing(request, true);
  const owner = await openAs(browser, formPath(place), ENGLISH, place.owner);
  await owner.getByRole("button", { name: ENGLISH.action, exact: true }).click();
  const { dialog, publish } = formAccessOf(owner);
  await publish.click();
  await expect(dialog).toContainText(
    "The link closes when the choices or limits of a custom field that the form asks for change, whoever changes them, or when the list no longer uses the field.",
  );
  await dialog.getByRole("button", { name: ENGLISH.submitPublish }).click();
  await expect(dialog.getByText(ENGLISH.everybody)).toBeVisible();

  await changeCustomField(request, place.workspace, place.owner, "severity", {
    config: { options: [{ name: "Blocking", color: "#c62a2f" }] },
  });
  await owner.reload();
  await owner.getByRole("button", { name: "Public link closed. Show public access" }).click();
  await expect(dialog).toContainText("a custom field that it asks for changed");
});

for (const theme of ["light", "dark"] as const) {
  test(`fits a phone and is readable in the ${theme} theme`, async ({ browser, request }) => {
    const place = await createPublicFormPlace(request);
    await setPublicSharing(request, true);
    await savePreferences(request, place.owner, { theme });
    const link = await publishForm(request, place);
    const context = await browser.newContext({
      viewport: PHONE,
      hasTouch: true,
      isMobile: true,
    });
    const page = await context.newPage();
    page.on("dialog", (dialog) => void dialog.accept());
    await setDeviceTheme(page, theme);

    async function expectUsable(container: string): Promise<void> {
      await expectTheme(page, theme);
      // What was tapped or got the focus after a step shows no ring until the keyboard moves it.
      await page.keyboard.press("Tab");
      expect(await smallTargets(page, container)).toEqual([]);
      expect(await findFaintParts(page, container)).toEqual([]);
      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
      );
      expect(overflow).toBe(0);
    }

    await page.goto(link);
    const form = publicFormOf(page);
    await expect(form.title).toBeVisible();
    await expectUsable("main");
    await chooseFiles(page, form.choose, [
      textFile(`${"very-long-name-".repeat(6)}.txt`),
      { name: "setup.exe", mimeType: "application/x-msdownload", buffer: Buffer.from("x") },
    ]);
    await form.submit.tap();
    await expect(page.getByText(/because a file is missing/)).toBeVisible();
    await expectUsable("main");
    await form.files.getByRole("button", { name: "Remove: setup.exe" }).tap();
    await fillIn(page, "Sign-in fails");
    await withdrawForm(request, place);
    await form.submit.tap();
    await expect(form.closed).toBeVisible();
    await expectUsable("main");

    await page.goto(`/login?redirect=${encodeURIComponent(formPath(place))}`);
    await submitSignInForm(page, place.owner, ENGLISH);
    await page.getByRole("button", { name: ENGLISH.action, exact: true }).tap();
    const { dialog, publish } = formAccessOf(page);
    await expect(publish).toBeVisible();
    await expectSpaceBelowDescription(dialog);
    await publish.tap();
    await expect(page.getByRole("heading", { name: "Publish this form?" })).toBeFocused();
    await expectSpaceBelowDescription(dialog);
    await expectUsable("[role=dialog]");
    await dialog.getByRole("button", { name: "Cancel" }).tap();
    await page.setViewportSize(DESKTOP);
    await expectSpaceBelowDescription(dialog);
    await context.close();
  });
}
