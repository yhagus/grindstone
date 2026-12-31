import { expect } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

/** What the frame of both dashboards says in each language. */
export const NAVIGATION_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    staff: "Staff dashboard",
    administrator: "Administrator dashboard",
    staffNavigation: "Staff navigation",
    administration: "Administration",
    frequent: "Frequent destinations",
    breadcrumbs: "Breadcrumbs",
    menu: "Menu",
    sidebar: "Sidebar",
    sidebarWidth: "Sidebar width",
    narrower: "Narrower sidebar",
    wider: "Wider sidebar",
    overview: "Overview",
    createWorkspace: "Create a workspace",
    home: "Home",
    inbox: "Inbox",
    myWork: "My Work",
    work: "Work items",
    project: "Project",
    projects: "Projects",
    workflows: "Workflows",
    itemSettings: "Work item settings",
    fields: "Custom fields",
    timesheets: "Timesheets",
    analytics: "Analytics",
    automation: "Automation",
    recurring: "Recurring work items",
    trash: "Trash",

    members: "Members",
    roles: "Roles",
    access: "Access",
    settings: "Settings",
    settingsNotPermitted: "You do not have permission to change the settings of this workspace.",
    accessManagement: "Access Management",
    users: "Users",
    administrationLinks: [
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
    administrationGroups: {
      "Access Management": ["Users", "Identities", "Administrators", "Sessions", "Invitations"],
      Organization: ["Workspaces"],
      System: [
        "General Settings",
        "Authentication",
        "Public Sharing",
        "Storage",
        "Background Jobs",
        "Audit exports",
        "System Health",
      ],
    },
    frequentAdministration: ["Overview", "Users", "Sessions", "Workspaces"],
    switchToAdministrator: "Switch to Administrator",
    team: "Team",
    management: "Management",
    preferences: "Preferences",
    signOut: "Sign out",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    staff: "Dasbor Staf",
    administrator: "Dasbor Administrator",
    staffNavigation: "Navigasi Staf",
    administration: "Administrasi",
    frequent: "Tujuan yang sering dibuka",
    breadcrumbs: "Jejak halaman",
    menu: "Menu",
    sidebar: "Bilah sisi",
    sidebarWidth: "Lebar bilah sisi",
    narrower: "Persempit bilah sisi",
    wider: "Perlebar bilah sisi",
    overview: "Ikhtisar",
    createWorkspace: "Buat ruang kerja baru",
    home: "Beranda",
    inbox: "Kotak masuk",
    myWork: "Pekerjaan Saya",
    work: "Item kerja",
    project: "Proyek",
    projects: "Proyek",
    workflows: "Alur kerja",
    itemSettings: "Pengaturan item kerja",
    fields: "Bidang khusus",
    timesheets: "Lembar waktu",
    analytics: "Analitik",
    automation: "Otomatisasi",
    recurring: "Item kerja berulang",
    trash: "Sampah",

    members: "Anggota",
    roles: "Peran",
    access: "Akses",
    settings: "Pengaturan",
    settingsNotPermitted: "Anda tidak memiliki izin untuk mengubah pengaturan ruang kerja ini.",
    accessManagement: "Manajemen Akses",
    users: "Pengguna",
    administrationLinks: [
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
    administrationGroups: {
      "Manajemen Akses": ["Pengguna", "Identitas", "Para Administrator", "Sesi", "Undangan"],
      Organisasi: ["Ruang Kerja"],
      Sistem: [
        "Pengaturan Umum",
        "Autentikasi",
        "Berbagi ke Publik",
        "Penyimpanan",
        "Tugas Latar Belakang",
        "Ekspor audit",
        "Kesehatan Sistem",
      ],
    },
    frequentAdministration: ["Ikhtisar", "Pengguna", "Sesi", "Ruang Kerja"],
    switchToAdministrator: "Beralih ke Administrator",
    team: "Tim",
    management: "Pengelolaan",
    preferences: "Preferensi",
    signOut: "Keluar",
  },
] as const;

export const [ENGLISH] = NAVIGATION_LANGUAGES;
type Text = (typeof NAVIGATION_LANGUAGES)[number];

export const PHONE = { width: 320, height: 640 };
export const DESKTOP = { width: 1280, height: 720 };

/** What the frame says about the open page. */
interface Place {
  title: string;
  breadcrumbs: string[];
  /** The highlighted link of the navigation. */
  current: string | null;
}

/** Expects that the title, the breadcrumbs and the highlighted link name the same page. */
export async function expectPlace(page: Page, place: Place, text: Text): Promise<void> {
  const breadcrumbs = page.getByRole("navigation", { name: text.breadcrumbs });
  await expect(page).toHaveTitle(`${place.title} - Web application`);
  await expect(breadcrumbs.getByRole("listitem")).toHaveText(place.breadcrumbs);
  await expect(breadcrumbs.locator("[aria-current=page]")).toHaveText(
    place.breadcrumbs.at(-1) ?? "nothing",
  );
  const highlighted = page
    .getByRole("navigation")
    .filter({ visible: true })
    .getByRole("link")
    // The tabs of the page itself are in its main part.
    .and(page.locator("[aria-current=page]:not(main *)"));
  await expect(highlighted).toHaveText(place.current ? [place.current] : []);
}

export function sidebarEdge(page: Page, text: Text = ENGLISH): Locator {
  return page.getByRole("separator", { name: text.sidebarWidth });
}

/** Expects the sidebar and what it leaves for the page to be as wide as the user chose. */
export async function expectSidebarWidth(page: Page, width: number): Promise<void> {
  await expect(sidebarEdge(page)).toHaveAttribute("aria-valuenow", String(width));
  // The page keeps 6 pixels at the window edge and 16 pixels inside the canvas.
  await expect
    .poll(async () => (await page.getByRole("main").boundingBox())?.x)
    .toBeCloseTo(width + 22, 0);
}

/** Lists the links, buttons and fields in `region` that are smaller than 44 by 44 pixels. */
export function smallTargets(page: Page, region: string): Promise<string[]> {
  return page.evaluate((selector) => {
    const targets = [...document.querySelectorAll(selector)].flatMap((part) => [
      ...part.querySelectorAll<HTMLElement>("a, button, select, input, textarea"),
    ]);
    return targets
      .filter((target) => target.checkVisibility())
      .filter((target) => {
        // The text of a radio button or checkbox chooses it too.
        const isChoice = target.role === "radio" || target.role === "checkbox";
        const label = isChoice && target.id && `[for="${target.id}"]`;
        const area = (label && document.querySelector(label)) || target;
        const { width, height } = area.getBoundingClientRect();
        // The layout is in binary fractions, so 44 pixels can measure 43.99999.
        return width < 43.99 || height < 43.99;
      })
      .map((target) => target.textContent.trim() || target.outerHTML.slice(0, 80));
  }, region);
}
