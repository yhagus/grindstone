import { expect } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

/** What the commands and what they open say in each language. */
export const COMMAND_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    choose: "Choose a dashboard",
    staff: "Staff dashboard",
    administrator: "Administrator dashboard",
    commands: "Commands",
    search: "Search commands",
    // Of the owner of the workspaces Atlas, which is open, and Borealis.
    groupsInWorkspace: {
      "Go to": [
        "Home",
        "Inbox",
        "My Work",
        "Work items",
        "Projects",
        "Timesheets",
        "Analytics",
        "Members",
        "Roles",
        "Workflows",
        "Automation",
        "Work item settings",
        "Custom fields",
        "Recurring work items",
        "Access",
        "Settings",
        "Trash",
        "Overview",
      ],
      Actions: [
        "Show my drafts",
        "Set a reminder",
        "Show or hide the sidebar",
        "Customize sidebar",
        "Theme: Light",
        "Theme: Dark",
        "Theme: System",
        "Preferences",
        "Keyboard shortcuts",
        "Sign out",
      ],
      Workspaces: ["Switch to Atlas", "Switch to Borealis"],
    },
    administrationScreens: [
      "Overview",
      "Users",
      "Identities",
      "Administrators",
      "Sessions",
      "Invitations",
      "Workspaces",
      "General Settings",
      "Authentication",
      "Public Sharing",
      "Storage",
      "Background Jobs",
      "Audit exports",
      "System Health",
    ],
    current: "Current",
    found: "1 command",
    nothing: "No command matches “member xyz”.",
    members: "Members",
    roles: "Roles",
    access: "Access",
    settings: "Settings",
    switchToBorealis: "Switch to Borealis",
    switchToStaff: "Switch to Staff",
    toggleSidebar: "Show or hide the sidebar",
    customize: "Customize sidebar",
    dark: "Theme: Dark",
    preferences: "Preferences",
    shortcuts: "Keyboard shortcuts",
    signOut: "Sign out",
    signedOut: "You are signed out.",
    account: "Account:",
    sidebar: "Sidebar",
    openCommands: "Open commands",
    singleKeysOff: "Single-key shortcuts are off. You can turn them on in the preferences.",
    settingsRefused: "“Settings” is no longer available to you, because your access has changed.",
    rolesRefused: "“Roles” is no longer available to you, because your access has changed.",
    switchRefused:
      "“Switch to Borealis” is no longer available to you, because your access has changed.",
    membersRefused: "“Members” is no longer available to you, because your access has changed.",
    usersRefused: "“Users” is no longer available to you, because your access has changed.",
    unavailable: "This workspace is not available",
    workspacesFailed: "Your workspaces could not be loaded.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    choose: "Pilih dasbor",
    staff: "Dasbor Staf",
    administrator: "Dasbor Administrator",
    commands: "Perintah",
    search: "Cari perintah",
    groupsInWorkspace: {
      Buka: [
        "Beranda",
        "Kotak masuk",
        "Pekerjaan Saya",
        "Item kerja",
        "Proyek",
        "Lembar waktu",
        "Analitik",
        "Anggota",
        "Peran",
        "Alur kerja",
        "Otomatisasi",
        "Pengaturan item kerja",
        "Bidang khusus",
        "Item kerja berulang",
        "Akses",
        "Pengaturan",
        "Sampah",
        "Ikhtisar",
      ],
      Tindakan: [
        "Tampilkan draf saya",
        "Pasang pengingat",
        "Tampilkan atau sembunyikan bilah sisi",
        "Atur bilah sisi",
        "Tema: Terang",
        "Tema: Gelap",
        "Tema: Sistem",
        "Preferensi",
        "Pintasan papan tombol",
        "Keluar",
      ],
      "Ruang Kerja": ["Beralih ke Atlas", "Beralih ke Borealis"],
    },
    administrationScreens: [
      "Ikhtisar",
      "Pengguna",
      "Identitas",
      "Para Administrator",
      "Sesi",
      "Undangan",
      "Ruang Kerja",
      "Pengaturan Umum",
      "Autentikasi",
      "Berbagi ke Publik",
      "Penyimpanan",
      "Tugas Latar Belakang",
      "Ekspor audit",
      "Kesehatan Sistem",
    ],
    current: "Saat ini",
    found: "1 perintah",
    nothing: "Tidak ada perintah yang cocok dengan “member xyz”.",
    members: "Anggota",
    roles: "Peran",
    access: "Akses",
    settings: "Pengaturan",
    switchToBorealis: "Beralih ke Borealis",
    switchToStaff: "Beralih ke Staf",
    toggleSidebar: "Tampilkan atau sembunyikan bilah sisi",
    customize: "Atur bilah sisi",
    dark: "Tema: Gelap",
    preferences: "Preferensi",
    shortcuts: "Pintasan papan tombol",
    signOut: "Keluar",
    signedOut: "Anda sudah keluar.",
    account: "Akun:",
    sidebar: "Bilah sisi",
    openCommands: "Buka perintah",
    singleKeysOff:
      "Pintasan satu tombol sedang nonaktif. Anda dapat mengaktifkannya di preferensi.",
    settingsRefused:
      "“Pengaturan” tidak tersedia lagi untuk Anda, karena akses Anda sudah berubah.",
    rolesRefused: "“Peran” tidak tersedia lagi untuk Anda, karena akses Anda sudah berubah.",
    switchRefused:
      "“Beralih ke Borealis” tidak tersedia lagi untuk Anda, karena akses Anda sudah berubah.",
    membersRefused: "“Anggota” tidak tersedia lagi untuk Anda, karena akses Anda sudah berubah.",
    usersRefused: "“Pengguna” tidak tersedia lagi untuk Anda, karena akses Anda sudah berubah.",
    unavailable: "Ruang kerja ini tidak tersedia",
    workspacesFailed: "Ruang kerja Anda tidak dapat dimuat.",
  },
] as const;

export const [ENGLISH] = COMMAND_LANGUAGES;
type Text = (typeof COMMAND_LANGUAGES)[number];

export function commandDialog(page: Page, text: Text = ENGLISH): Locator {
  return page.getByRole("dialog", { name: text.commands });
}

/** Opens the commands with the keyboard. The field to search them then has the focus. */
export async function openCommands(page: Page, text: Text = ENGLISH): Promise<Locator> {
  await expect(page.getByRole("banner").getByRole("button", { name: text.commands })).toBeVisible();
  await page.keyboard.press("ControlOrMeta+K");
  const commands = commandDialog(page, text);
  await expect(commands.getByRole("combobox", { name: text.search })).toBeFocused();
  return commands;
}

/** Runs the command `name` with the keyboard, from the page. */
export async function runCommand(page: Page, name: string, text: Text = ENGLISH): Promise<void> {
  const commands = await openCommands(page, text);
  await page.keyboard.type(name);
  await expect(commands.getByRole("option").first()).toContainText(name);
  await page.keyboard.press("Enter");
}

/** Makes every page that opens from now on work as on this system. */
export async function useSystem(page: Page, platform: "MacIntel" | "Win32"): Promise<void> {
  await page.addInitScript((value) => {
    Object.defineProperty(Navigator.prototype, "platform", { get: () => value });
  }, platform);
}

/** The command that is called exactly `name`, not one whose name contains it. */
export function commandOption(commands: Locator, name: string): Locator {
  const label = commands
    .page()
    .locator("[data-slot=command-label]")
    .getByText(name, { exact: true });
  return commands.getByRole("option").filter({ has: label });
}

/** Chooses the command `name` in the open list with the keyboard. */
export async function chooseCommand(commands: Locator, name: string): Promise<void> {
  const field = commands.getByRole("combobox");
  const option = commandOption(commands, name);
  await field.fill(name);
  await expect(option).toHaveCount(1);
  const found = await commands.locator("[data-slot=command-label]").allInnerTexts();
  const above = found.indexOf(name);
  for (let row = 0; row < above; row++) await field.press("ArrowDown");
  if (above > 0) await expect(option).toHaveAttribute("data-highlighted", /.*/);
  await field.press("Enter");
}

/** Adds something to type in to the page, which has none of its own there, and returns it. */
export async function addField(page: Page, html: string): Promise<Locator> {
  await page.evaluate((content) => {
    const holder = document.createElement("div");
    holder.id = "added-field";
    holder.innerHTML = content;
    document.getElementById("main-content")?.prepend(holder);
  }, html);
  return page.locator("#added-field > *");
}
