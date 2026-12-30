import {
  CalendarCheck,
  CalendarClock,
  ChartColumn,
  FolderKanban,
  FolderPlus,
  House,
  Inbox,
  KeyRound,
  LayoutDashboard,
  ListTodo,
  Repeat,
  Settings,
  Shapes,
  ShieldCheck,
  TextCursorInput,
  Trash2,
  UsersRound,
  Workflow,
  Zap,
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

/** What the menu "Create" offers in the Staff dashboard, also in a workspace. */
export const STAFF_CREATIONS: Destination[] = [
  {
    id: "workspace",
    path: "/workspaces/new",
    label: defineMessages({ en: "Workspace", id: "Ruang kerja" }),
    icon: FolderPlus,
    visibleTo: "workspaces:create",
  },
];

/**
 * What the menu "Create" offers first while a workspace is open. The paths continue its address. Later
 * specs add theirs here.
 */
export const WORKSPACE_CREATIONS: Destination[] = [
  {
    id: "project",
    path: "/projects/new",
    label: defineMessages({ en: "Project", id: "Proyek" }),
    icon: FolderKanban,
    visibleTo: ["project.create"],
  },
];

/** The screens of a workspace, in the order of docs/adr/0016. Later specs add theirs here. */
export const WORKSPACE_SECTIONS: DestinationSection[] = [
  {
    id: "start",
    destinations: [
      {
        id: "home",
        path: "",
        label: defineMessages({ en: "Home", id: "Beranda" }),
        icon: House,
        isFrequent: true,
      },
      {
        id: INBOX_DESTINATION,
        path: "/inbox",
        label: defineMessages({ en: "Inbox", id: "Kotak masuk" }),
        icon: Inbox,
        isFrequent: true,
      },
      {
        id: "my-work",
        path: "/my-work",
        label: defineMessages({ en: "My Work", id: "Pekerjaan Saya" }),
        icon: CalendarCheck,
      },
      {
        id: "work-items",
        path: "/work-items",
        label: defineMessages({ en: "Work items", id: "Item kerja" }),
        icon: ListTodo,
        isFrequent: true,
      },
      {
        id: "projects",
        path: "/projects",
        label: defineMessages({ en: "Projects", id: "Proyek" }),
        icon: FolderKanban,
        isFrequent: true,
      },
      {
        id: "timesheets",
        path: "/timesheets",
        label: defineMessages({ en: "Timesheets", id: "Lembar waktu" }),
        icon: CalendarClock,
      },
      {
        id: "analytics",
        path: "/analytics",
        label: defineMessages({ en: "Analytics", id: "Analitik" }),
        icon: ChartColumn,
      },
    ],
  },
  {
    id: "team",
    title: defineMessages({ en: "Team", id: "Tim" }),
    destinations: [
      {
        id: "members",
        path: "/members",
        label: defineMessages({ en: "Members", id: "Anggota" }),
        icon: UsersRound,
      },
    ],
  },
  {
    id: "management",
    title: defineMessages({ en: "Management", id: "Pengelolaan" }),
    destinations: [
      {
        id: "roles",
        path: "/roles",
        label: defineMessages({ en: "Roles", id: "Peran" }),
        icon: KeyRound,
        visibleTo: ROLE_READING_PERMISSIONS,
        visibleAnywhereTo: ["membership.assign_roles"],
      },
      {
        id: "workflows",
        path: "/workflows",
        label: defineMessages({ en: "Workflows", id: "Alur kerja" }),
        icon: Workflow,
        visibleTo: WORKFLOW_READING_PERMISSIONS,
        visibleAnywhereTo: WORKFLOW_READING_PERMISSIONS_ANYWHERE,
      },
      {
        id: "automation",
        path: "/automation",
        label: defineMessages({ en: "Automation", id: "Otomatisasi" }),
        icon: Zap,
        visibleTo: AUTOMATION_READING_PERMISSIONS,
      },
      {
        id: "work-item-settings",
        path: "/work-item-settings",
        label: defineMessages({ en: "Work item settings", id: "Pengaturan item kerja" }),
        icon: Shapes,
        visibleTo: ["work_item.configure"],
      },
      {
        id: "custom-fields",
        path: "/custom-fields",
        label: defineMessages({ en: "Custom fields", id: "Bidang khusus" }),
        icon: TextCursorInput,
        visibleTo: ["field.manage"],
      },
      {
        id: "recurring-work-items",
        path: "/recurring-work-items",
        label: defineMessages({ en: "Recurring work items", id: "Item kerja berulang" }),
        icon: Repeat,
        visibleTo: [MANAGE_RECURRING_WORK_ITEMS],
        visibleAnywhereTo: [MANAGE_RECURRING_WORK_ITEMS],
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
        visibleTo: ["workspace.update", "intake.manage"],
      },
      {
        id: "trash",
        path: "/trash",
        label: defineMessages({ en: "Trash", id: "Sampah" }),
        icon: Trash2,
      },
    ],
  },
];
