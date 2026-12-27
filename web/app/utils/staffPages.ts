import {
  FolderPlus,
  House,
  KeyRound,
  LayoutDashboard,
  Settings,
  ShieldCheck,
  UsersRound,
} from "@lucide/vue";

/** The screens of the Staff dashboard outside any workspace. */
export const STAFF_SECTIONS: DestinationSection[] = [
  {
    id: "start",
    destinations: [
      {
        id: "overview",
        path: "/",
        label: defineMessages({ en: "Overview", id: "Ikhtisar" }),
        icon: LayoutDashboard,
        isFrequent: true,
      },
      {
        id: "create-workspace",
        path: "/workspaces/new",
        label: defineMessages({ en: "Create a workspace", id: "Buat ruang kerja baru" }),
        icon: FolderPlus,
        isFrequent: true,
        visibleTo: "workspaces:create",
      },
    ],
  },
];

/** The screens of a workspace, in the order of docs/adr/0016. Later specs add theirs here. */
export const WORKSPACE_SECTIONS: DestinationSection[] = [
  {
    id: "workspace",
    destinations: [
      {
        id: "home",
        path: "",
        label: defineMessages({ en: "Home", id: "Beranda" }),
        icon: House,
        isFrequent: true,
      },
      {
        id: "members",
        path: "/members",
        label: defineMessages({ en: "Members", id: "Anggota" }),
        icon: UsersRound,
        isFrequent: true,
      },
      {
        id: "roles",
        path: "/roles",
        label: defineMessages({ en: "Roles", id: "Peran" }),
        icon: KeyRound,
        visibleTo: ROLE_READING_PERMISSIONS,
      },
      {
        id: "access",
        path: "/access",
        label: defineMessages({ en: "Access", id: "Akses" }),
        icon: ShieldCheck,
      },
      {
        id: "settings",
        path: "/settings",
        label: defineMessages({ en: "Settings", id: "Pengaturan" }),
        icon: Settings,
        isFrequent: true,
        visibleTo: ["workspace.update"],
      },
    ],
  },
];
