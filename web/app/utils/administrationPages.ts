import {
  Activity,
  Building2,
  ListChecks,
  FileDown,
  Fingerprint,
  Globe,
  HardDrive,
  KeyRound,
  LayoutDashboard,
  MailPlus,
  MonitorSmartphone,
  Settings,
  ShieldUser,
  Users,
} from "@lucide/vue";

/**
 * The screens of the Administrator dashboard, in the order of docs/adr/0003. A new screen is one more
 * destination here. A section stays out of sight while the user sees none of its destinations.
 */
export const ADMINISTRATION_SECTIONS: DestinationSection[] = [
  {
    id: "start",
    destinations: [
      {
        id: "overview",
        path: "/admin",
        label: defineMessages({ en: "Overview", id: "Ikhtisar" }),
        icon: LayoutDashboard,
        isFrequent: true,
      },
    ],
  },
  {
    id: "access-management",
    title: defineMessages({ en: "Access Management", id: "Manajemen Akses" }),
    destinations: [
      {
        id: "users",
        path: "/admin/users",
        label: defineMessages({ en: "Users", id: "Pengguna" }),
        icon: Users,
        isFrequent: true,
        visibleTo: "users:read",
      },
      {
        id: "identities",
        path: "/admin/identities",
        label: defineMessages({ en: "Identities", id: "Identitas" }),
        icon: Fingerprint,
        visibleTo: "users:read",
      },
      {
        id: "administrators",
        path: "/admin/administrators",
        label: defineMessages({ en: "Administrators", id: "Para Administrator" }),
        icon: ShieldUser,
        visibleTo: "users:read",
      },
      {
        id: "sessions",
        path: "/admin/sessions",
        label: defineMessages({ en: "Sessions", id: "Sesi" }),
        icon: MonitorSmartphone,
        isFrequent: true,
        visibleTo: "sessions:read",
      },
      {
        id: "invitations",
        path: "/admin/invitations",
        label: defineMessages({ en: "Invitations", id: "Undangan" }),
        icon: MailPlus,
        visibleTo: "invitations:read",
      },
    ],
  },
  {
    id: "organization",
    title: defineMessages({ en: "Organization", id: "Organisasi" }),
    destinations: [
      {
        id: "workspaces",
        path: "/admin/workspaces",
        label: defineMessages({ en: "Workspaces", id: "Ruang Kerja" }),
        icon: Building2,
        isFrequent: true,
        visibleTo: "workspaces:read",
      },
    ],
  },
  {
    id: "system",
    title: defineMessages({ en: "System", id: "Sistem" }),
    destinations: [
      {
        id: "general",
        path: "/admin/general",
        label: defineMessages({ en: "General Settings", id: "Pengaturan Umum" }),
        icon: Settings,
        visibleTo: "settings:read",
      },
      {
        id: "authentication",
        path: "/admin/authentication",
        label: defineMessages({ en: "Authentication", id: "Autentikasi" }),
        icon: KeyRound,
        visibleTo: "settings:read",
      },
      {
        id: "public-sharing",
        path: "/admin/public-sharing",
        label: defineMessages({ en: "Public Sharing", id: "Berbagi ke Publik" }),
        icon: Globe,
        visibleTo: "settings:read",
      },
      {
        id: "storage",
        path: "/admin/storage",
        label: defineMessages({ en: "Storage", id: "Penyimpanan" }),
        icon: HardDrive,
        visibleTo: "storage:read",
      },
      {
        id: "jobs",
        path: "/admin/jobs",
        label: defineMessages({ en: "Background Jobs", id: "Tugas Latar Belakang" }),
        icon: ListChecks,
        visibleTo: "settings:read",
      },
      {
        id: "audit-exports",
        path: "/admin/audit-exports",
        label: defineMessages({ en: "Audit exports", id: "Ekspor audit" }),
        icon: FileDown,
        visibleTo: "audit:export",
      },
      {
        id: "health",
        path: "/admin/health",
        label: defineMessages({ en: "System Health", id: "Kesehatan Sistem" }),
        icon: Activity,
        visibleTo: "settings:read",
      },
    ],
  },
];
