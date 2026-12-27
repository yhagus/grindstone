interface AdministrationPage {
  path: string;
  label: Record<Locale, string>;
}

interface AdministrationSection {
  /** Missing for the pages above all sections. */
  title?: Record<Locale, string>;
  pages: AdministrationPage[];
}

/**
 * The navigation of the Administrator dashboard, in the order of docs/adr/0003. A new page is one
 * more line here. A section without pages stays out of sight.
 */
export const ADMINISTRATION_SECTIONS: AdministrationSection[] = [
  {
    pages: [{ path: "/admin", label: defineMessages({ en: "Overview", id: "Ikhtisar" }) }],
  },
  {
    title: defineMessages({ en: "Access Management", id: "Manajemen Akses" }),
    pages: [
      { path: "/admin/users", label: defineMessages({ en: "Users", id: "Pengguna" }) },
      { path: "/admin/identities", label: defineMessages({ en: "Identities", id: "Identitas" }) },
      {
        path: "/admin/administrators",
        label: defineMessages({ en: "Administrators", id: "Para Administrator" }),
      },
      { path: "/admin/sessions", label: defineMessages({ en: "Sessions", id: "Sesi" }) },
      {
        path: "/admin/invitations",
        label: defineMessages({ en: "Invitations", id: "Undangan" }),
      },
    ],
  },
  {
    title: defineMessages({ en: "Organization", id: "Organisasi" }),
    pages: [
      {
        path: "/admin/workspaces",
        label: defineMessages({ en: "Workspaces", id: "Ruang Kerja" }),
      },
    ],
  },
  {
    title: defineMessages({ en: "System", id: "Sistem" }),
    pages: [
      {
        path: "/admin/authentication",
        label: defineMessages({ en: "Authentication", id: "Autentikasi" }),
      },
    ],
  },
];
