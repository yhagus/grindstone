import { expect, test } from "@playwright/test";
import type { Browser, Page, Request } from "@playwright/test";

import { saveFile } from "../support/attachments";
import { findFaintParts } from "../support/contrast";
import { administrator, apiUrl } from "../support/environment";
import { DESKTOP, PHONE, smallTargets } from "../support/navigation";
import { expectTheme, savePreferences, setDeviceTheme } from "../support/preferences";
import {
  closePage,
  countPublications,
  createPublishingPlace,
  expectSpaceBelowDescription,
  openPublicAccess,
  pathOf,
  publicAccessOf,
  PUBLICATION_LANGUAGES,
  publishPage,
  setPublicSharing,
  writeText,
} from "../support/publications";
import type { PublicationText, PublishingPlace } from "../support/publications";
import { openAs } from "../support/signIn";
import { assignRoles, readRole } from "../support/workspaceRoles";

const [ENGLISH] = PUBLICATION_LANGUAGES;

// The switch is one for the whole installation, so these run in turn.
test.describe.configure({ mode: "default" });
test.beforeEach(({ request }) => setPublicSharing(request, false));
test.afterEach(({ request }) => setPublicSharing(request, false));

/** Turns the switch on its page, and expects that it says what this does first. */
async function turnSwitch(
  page: Page,
  text: PublicationText,
  { effect, outcome }: { effect: string; outcome: string },
): Promise<void> {
  await page.reload();
  const box = page.getByRole("checkbox", { name: text.setting });
  await expect(page.getByText(effect)).toBeVisible();
  await box.click();
  await page.getByRole("button", { name: text.save }).click();
  await expect(page.getByRole("status").filter({ hasText: outcome })).toBeVisible();
}

/** The requests to the API that `page` sends from now on. */
function watchApi(page: Page): Request[] {
  const requests: Request[] = [];
  page.on("request", (sent) => {
    if (sent.url().startsWith(apiUrl) && sent.method() !== "OPTIONS") requests.push(sent);
  });
  return requests;
}

function pathsOf(requests: Request[]): string[] {
  return requests.map((sent) => sent.url().slice(`${apiUrl}/api/v1/`.length));
}

async function publishThroughDialog(page: Page, text: PublicationText): Promise<string> {
  const { dialog, publish, link } = publicAccessOf(page, text);
  await publish.click();
  await expect(dialog.getByText(text.staysPrivate)).toBeVisible();
  await dialog.getByRole("button", { name: text.submitPublish }).click();
  await expect(dialog.getByRole("status").filter({ hasText: text.published })).toBeFocused();
  await expect(dialog.getByText(text.everybody)).toBeVisible();
  return link.inputValue();
}

for (const text of PUBLICATION_LANGUAGES) {
  test(`publishes and withdraws one page in ${text.locale}`, async ({ browser, request }) => {
    test.setTimeout(120_000);
    const place = await createPublishingPlace(request);
    const othersCount = await countPublications(request);
    const path = pathOf(place, place.page);
    const owner = await openAs(browser, path, text, place.owner);
    await writeText(owner, place);
    const settings = await openAs(browser, "/admin/public-sharing", text, administrator);
    const { dialog, publish, withdraw, link, history, badge } = publicAccessOf(owner, text);

    // Off by default.
    await openPublicAccess(owner, text);
    await expect(dialog.getByText(text.membersOnly)).toBeVisible();
    await expect(dialog.getByText(text.switchedOff)).toBeVisible();
    await expect(publish).toHaveCount(0);
    await owner.keyboard.press("Escape");

    // The switch alone publishes nothing.
    await turnSwitch(settings, text, { effect: text.opens(othersCount), outcome: text.turnedOn });
    await openPublicAccess(owner, text);
    await expect(dialog.getByText(text.membersOnly)).toBeVisible();
    await expect(link).toHaveCount(0);

    // Somebody without the permission.
    const member = await openAs(browser, path, text, place.member);
    await openPublicAccess(member, text);
    const memberAccess = publicAccessOf(member, text);
    await expect(memberAccess.dialog.getByText(text.noPermission)).toBeVisible();
    await expect(memberAccess.publish).toHaveCount(0);
    await member.keyboard.press("Escape");

    const firstLink = await publishThroughDialog(owner, text);
    expect(new URL(firstLink).pathname).toBe("/public/page");
    await owner.keyboard.press("Escape");
    await expect(badge).toBeVisible();
    // The other member learns it at once, and not the link.
    await expect(memberAccess.badge).toBeVisible();
    await memberAccess.badge.click();
    await expect(memberAccess.dialog.getByText(text.everybody)).toBeVisible();
    await expect(memberAccess.link).toHaveCount(0);
    await expect(memberAccess.withdraw).toHaveCount(0);
    await member.keyboard.press("Escape");

    const reader = await openAs(browser, "/login", text);
    await expect(reader.getByRole("button", { name: text.signIn })).toBeVisible();
    await reader.goto(firstLink);
    const content = reader.getByRole("main");
    await expect(reader.getByRole("heading", { name: "Release notes" })).toBeVisible();
    await expect(content).toContainText(`Version two is ready. See ${text.unavailablePage}.`);
    await expect(content).not.toContainText("Launch budget");
    await expect(content).not.toContainText("salaries.txt");
    const image = content.getByRole("img", { name: "Plan of the release" });
    await expect.poll(() => image.evaluate(isDrawn)).toBe(true);
    const file = content.getByRole("button", { name: /notes\.txt/ });
    const saved = await saveFile(reader, file);
    expect(saved.bytes.toString()).toBe("Shown to everybody");

    // The page that is still open gets no new link to a file.
    await badge.click();
    await withdraw.click();
    await dialog.getByRole("button", { name: text.submitWithdraw }).click();
    await expect(dialog.getByRole("status").filter({ hasText: text.withdrawn })).toBeFocused();
    await expect(history).toContainText([...text.entries]);
    await file.click();
    await expect(reader.getByText(text.notDownloaded)).toBeVisible();
    await reader.reload();
    await expect(reader.getByRole("heading", { name: text.notFound })).toBeVisible();

    const secondLink = await publishThroughDialog(owner, text);
    expect(secondLink).not.toBe(firstLink);
    await owner.keyboard.press("Escape");
    await reader.reload();
    await expect(reader.getByRole("heading", { name: text.notFound })).toBeVisible();
    // Only the fragment changes, so the page reads the other link without a load.
    await reader.goto(secondLink);
    await expect(reader.getByRole("heading", { name: "Release notes" })).toBeVisible();

    await turnSwitch(settings, text, {
      effect: text.closes(othersCount + 1),
      outcome: text.turnedOff,
    });
    await expect(settings.getByText(text.opens(othersCount + 1))).toBeVisible();
    await reader.reload();
    await expect(reader.getByRole("heading", { name: text.notFound })).toBeVisible();
    await member.reload();
    await expect(member.getByRole("button", { name: text.badgeOff })).toBeVisible();
    await expect(member.getByRole("main")).toContainText("Version two is ready.");
    await expect(member.getByRole("link", { name: "Launch budget" }).first()).toBeVisible();

    await owner.reload();
    await owner.getByRole("button", { name: text.badgeOff }).click();
    await withdraw.click();
    await dialog.getByRole("button", { name: text.submitWithdraw }).click();
    await expect(dialog.getByText(text.membersOnly)).toBeVisible();
  });
}

/** Turns the switch on and publishes "Release notes" with its text. */
async function publishNotes(
  browser: Browser,
  place: PublishingPlace,
  request: Parameters<typeof publishPage>[0],
): Promise<string> {
  await setPublicSharing(request, true);
  const owner = await openAs(browser, pathOf(place, place.page), ENGLISH, place.owner);
  await writeText(owner, place);
  await owner.context().close();
  return publishPage(request, place, place.page);
}

test("shows a visitor and a member the same, and asks the API for nothing else", async ({
  browser,
  request,
}) => {
  const place = await createPublishingPlace(request);
  const link = await publishNotes(browser, place, request);
  const token = new URLSearchParams(new URL(link).hash.slice(1)).get("token") ?? "no token";

  const reader = await openAs(browser, "/register");
  await expect(reader.getByRole("heading", { level: 1 })).toBeVisible();
  const everyRequest: Request[] = [];
  reader.on("request", (sent) => everyRequest.push(sent));
  const logged: string[] = [];
  reader.on("console", (message) => logged.push(message.text()));
  const apiRequests = watchApi(reader);
  await reader.goto(link);
  await expect(reader.getByRole("button", { name: /notes\.txt/ })).toBeVisible();
  await expect(reader.getByRole("img", { name: "Plan of the release" })).toBeVisible();

  expect(pathsOf(apiRequests)).toContain("public/pages/read");
  expect(pathsOf(apiRequests).filter((path) => !path.startsWith("public/"))).toEqual([]);
  expect(everyRequest.map((sent) => sent.url()).join()).not.toContain(token);
  expect(logged.join()).not.toContain(token);
  await expect(reader).toHaveTitle("Release notes - Web application");
  await expect(reader.locator("meta[name=robots]")).toHaveAttribute("content", /noindex/);
  const stored = await reader.evaluate(() =>
    JSON.stringify([{ ...localStorage }, { ...sessionStorage }, document.cookie]),
  );
  expect(stored).not.toContain(token);
  const shownToVisitor = await reader.getByRole("article").innerText();

  const member = await openAs(browser, pathOf(place, place.page), ENGLISH, place.member);
  await expect(member.getByRole("heading", { name: "Release notes" })).toBeVisible();
  // The requests of that page end with it.
  await member.goto("/public/page");
  await expect(member.getByRole("heading", { name: "Nothing to read here" })).toBeVisible();
  const memberRequests = watchApi(member);
  await member.goto(link);
  await member.reload();
  await expect(member.getByRole("button", { name: /notes\.txt/ })).toBeVisible();
  await expect(member.getByRole("img", { name: "Plan of the release" })).toBeVisible();
  expect(await member.getByRole("article").innerText()).toBe(shownToVisitor);
  expect(pathsOf(memberRequests).filter((path) => path.startsWith("workspaces"))).toEqual([]);
  const reading = memberRequests.find((sent) => sent.url().endsWith("/public/pages/read"));
  expect(await reading?.headerValue("authorization")).toBeNull();
  expect(await reading?.headerValue("cookie")).toBeNull();
});

test("gives the same answer to every link that leads nowhere", async ({ page }) => {
  for (const link of ["/public/page", "/public/page#token=", "/public/page#token=unknown"]) {
    await page.goto("about:blank");
    await page.goto(link);
    await expect(page.getByRole("heading", { name: "Nothing to read here" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Try again" })).toHaveCount(0);
  }
});

test("explains why it cannot read now, and tries again", async ({ browser, request }) => {
  const place = await createPublishingPlace(request);
  const link = await publishNotes(browser, place, request);
  const reader = await openAs(browser, "/public/page");
  await expect(reader.getByRole("heading", { name: "Nothing to read here" })).toBeVisible();
  const address = `${apiUrl}/api/v1/public/pages/read`;
  const json = { statusCode: 429, errorCode: "RATE_LIMITED", message: "Too many" };
  const headers = { "Access-Control-Allow-Origin": "*" };
  await reader.route(address, (route) => route.fulfill({ status: 429, headers, json }));
  await reader.goto(link);
  await expect(reader.getByRole("heading", { name: "Too many requests" })).toBeVisible();

  await reader.unroute(address);
  await reader.route(address, (route) => route.abort());
  await reader.getByRole("button", { name: "Try again" }).click();
  const unreachable = reader.getByRole("heading", { name: "The server could not be reached" });
  await expect(unreachable).toBeFocused();

  await reader.unroute(address);
  await reader.getByRole("button", { name: "Try again" }).click();
  await expect(reader.getByRole("heading", { name: "Release notes" })).toBeFocused();
});

test("says who decides about a private page and closes its link", async ({ browser, request }) => {
  const place = await createPublishingPlace(request);
  await setPublicSharing(request, true);
  const link = await publishPage(request, place, place.page);
  await closePage(request, place, place.page);
  const reader = await openAs(browser, link);
  await expect(reader.getByRole("heading", { name: "Nothing to read here" })).toBeVisible();

  const owner = await openAs(browser, pathOf(place, place.page), ENGLISH, place.owner);
  await owner.getByRole("button", { name: "Public link closed. Show public access" }).click();
  const { dialog } = publicAccessOf(owner);
  await expect(dialog).toContainText("its project or folder was made private or restricted");
  await dialog.getByRole("button", { name: "Publish again" }).click();
  await dialog.getByRole("button", { name: ENGLISH.submitPublish }).click();
  await expect(dialog.getByText(ENGLISH.everybody)).toBeVisible();
  expect(await publicAccessOf(owner).link.inputValue()).not.toBe(link);
});

test("names the page whose owner decides, to somebody else who may publish", async ({
  browser,
  request,
}) => {
  const place = await createPublishingPlace(request);
  const { workspace, owner, member, page, subpage } = place;
  const role = await readRole(request, workspace, owner, "Admin");
  await assignRoles(request, workspace, owner, member, [role]);
  await setPublicSharing(request, true);
  await closePage(request, place, page, member);

  const reader = await openAs(browser, pathOf(place, page), ENGLISH, member);
  const dialog = await openPublicAccess(reader);
  await expect(dialog).toContainText(
    "This page is private or restricted, so only its owner can publish it.",
  );
  await expect(publicAccessOf(reader).publish).toHaveCount(0);

  await reader.goto(pathOf(place, subpage));
  await reader.getByRole("button", { name: "More actions for Launch budget" }).last().click();
  await reader.getByRole("menuitem", { name: "Public access" }).click();
  await expect(reader.getByRole("dialog")).toContainText(
    "Who can open this page is decided by the page Release notes, which is private or restricted. Only the owner of that page can publish.",
  );
});

test("works by keyboard, from the sharing dialog too", async ({ browser, request }) => {
  const place = await createPublishingPlace(request);
  await setPublicSharing(request, true);
  const page = await openAs(browser, pathOf(place, place.page), ENGLISH, place.owner);
  const share = page.getByRole("button", { name: "Share", exact: true });
  await share.press("Enter");
  await page.getByRole("dialog", { name: "Share Release notes" }).waitFor();
  await page.getByRole("dialog").getByRole("button", { name: "Public access" }).press("Enter");
  const { dialog, publish } = publicAccessOf(page);
  await expect(dialog).toBeVisible();
  // The button that had the focus is gone, and the dialog keeps it inside.
  expect(await dialog.evaluate((element) => element.contains(document.activeElement))).toBe(true);

  await publish.press("Enter");
  await expect(dialog.getByRole("heading", { name: "Publish this page?" })).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(dialog.getByRole("button", { name: ENGLISH.submitPublish })).toBeFocused();
  await dialog.getByRole("button", { name: "Cancel" }).press("Enter");
  await expect(dialog.getByRole("heading", { name: "Who can read it now" })).toBeFocused();

  await publishThroughDialog(page, ENGLISH);
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await dialog.getByRole("button", { name: "Copy link" }).press("Enter");
  await expect(dialog.getByText("The link is copied.")).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
    await publicAccessOf(page).link.inputValue(),
  );
  await page.keyboard.press("Escape");
  await expect(share).toBeFocused();
});

test("explains it when the switch was turned off meanwhile", async ({ browser, request }) => {
  const place = await createPublishingPlace(request);
  await setPublicSharing(request, true);
  const page = await openAs(browser, pathOf(place, place.page), ENGLISH, place.owner);
  await openPublicAccess(page);
  const { dialog, publish } = publicAccessOf(page);
  await publish.click();
  await setPublicSharing(request, false);
  await dialog.getByRole("button", { name: ENGLISH.submitPublish }).click();
  await expect(dialog.getByRole("alert")).toHaveText(
    "Nothing was published, because public sharing is turned off for this installation. Only an administrator can turn it on.",
  );
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog.getByText(ENGLISH.switchedOff)).toBeVisible();
});

for (const theme of ["light", "dark"] as const) {
  test(`fits a phone and is readable in the ${theme} theme`, async ({ browser, request }) => {
    const place = await createPublishingPlace(request);
    const link = await publishNotes(browser, place, request);
    await savePreferences(request, place.owner, { theme });
    const page = await openAs(browser, pathOf(place, place.page), ENGLISH, place.owner);
    await page.setViewportSize(PHONE);
    await page.getByRole("button", { name: ENGLISH.badge }).press("Enter");
    const { dialog, history, withdraw } = publicAccessOf(page);
    await expect(history).toHaveCount(1);
    await expectTheme(page, theme);
    expect(await findFaintParts(page, "[role=dialog]")).toEqual([]);
    expect(await smallTargets(page, "[role=dialog]")).toEqual([]);
    expect(await isTooWide(page, "[data-slot=dialog-body]")).toBe(false);

    for (const size of [PHONE, DESKTOP]) {
      await page.setViewportSize(size);
      await expectSpaceBelowDescription(dialog);
      await withdraw.click();
      await expectSpaceBelowDescription(dialog);
      await dialog.getByRole("button", { name: "Cancel" }).click();
    }

    const reader = await openAs(browser, "/login");
    await setDeviceTheme(reader, theme);
    await reader.setViewportSize(PHONE);
    await reader.goto(link);
    await expect(reader.getByRole("button", { name: /notes\.txt/ })).toBeVisible();
    await expectTheme(reader, theme);
    expect(await findFaintParts(reader, "main")).toEqual([]);
    expect(await isTooWide(reader, "html")).toBe(false);
  });
}

/** Whether the browser got the image and could read it. */
function isDrawn(image: SVGElement | HTMLElement): boolean {
  return image instanceof HTMLImageElement && image.complete && image.naturalWidth > 0;
}

function isTooWide(page: Page, selector: string): Promise<boolean> {
  return page.locator(selector).evaluate((element) => element.scrollWidth > element.clientWidth);
}
