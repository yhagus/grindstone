import type { Locator, Page } from "@playwright/test";

/** What the switcher and the pages around it say in each language. */
export const SWITCHING_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    switcher: "Workspace switcher",
    openWorkspace: (name: string) => `Workspace: ${name}`,
    chooseWorkspace: "Choose a workspace",
    members: "Members",
    allMembers: "All members",
    unavailable: "This workspace is not available",
    myWorkspaces: "Your workspaces",
    noWorkspaces: "You are not a member of any workspace yet.",
    whatItIs: "A workspace is where a team works together. Only its members see what is in it.",
    howToJoin:
      "To join one, ask a member who can invite people to invite the email address of your account. Open invitations are listed below.",
    howToCreate: "You can also create a workspace of your own.",
    create: "Create workspace",
    received: "Invitations for you",
    noInvitations: "You have no open invitations.",
    accept: "Accept",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    switcher: "Pemilih ruang kerja",
    openWorkspace: (name: string) => `Ruang kerja: ${name}`,
    chooseWorkspace: "Pilih ruang kerja",
    members: "Anggota",
    allMembers: "Semua anggota",
    unavailable: "Ruang kerja ini tidak tersedia",
    myWorkspaces: "Ruang kerja Anda",
    noWorkspaces: "Anda belum menjadi anggota ruang kerja mana pun.",
    whatItIs:
      "Ruang kerja adalah tempat sebuah tim bekerja bersama. Hanya anggotanya yang melihat isinya.",
    howToJoin:
      "Untuk bergabung, minta anggota yang dapat mengundang orang untuk mengundang alamat email akun Anda. Undangan yang terbuka ada di bawah ini.",
    howToCreate: "Anda juga dapat membuat ruang kerja sendiri.",
    create: "Buat ruang kerja",
    received: "Undangan untuk Anda",
    noInvitations: "Anda tidak memiliki undangan yang terbuka.",
    accept: "Terima",
  },
] as const;

export const [ENGLISH] = SWITCHING_LANGUAGES;
type Text = (typeof SWITCHING_LANGUAGES)[number];

/** Opens the list of the switcher and returns the navigation that holds it. */
export async function openSwitcher(page: Page, text: Text = ENGLISH): Promise<Locator> {
  const switcher = page.getByRole("navigation", { name: text.switcher });
  await switcher.getByRole("button", { expanded: false }).click();
  return switcher;
}

/** Chooses the workspace `name` in the switcher. */
export async function switchTo(page: Page, name: string, text: Text = ENGLISH): Promise<void> {
  const switcher = await openSwitcher(page, text);
  await switcher.getByRole("link", { name }).click();
}

/** Lists the workspaces that the page asks the API about by ID from now on. */
export function recordWorkspaceIds(page: Page): Set<string> {
  const ids = new Set<string>();
  page.on("request", (sent) => {
    const id = /\/api\/v1\/workspaces\/([^/?]+)/.exec(sent.url())?.[1];
    if (id) ids.add(id);
  });
  return ids;
}
