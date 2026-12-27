import type { ScopeKind } from "~/utils/workspaceRoles";

interface AccessMessages {
  title: string;
  detail: (workspace: string) => string;
  loading: string;
  /** For those who may ask about other members. */
  member: string;
  /** What the access is to. */
  resource: string;
  resourceKinds: Record<ScopeKind, string>;
  ownAccess: string;
  accessOf: (name: string) => string;
  /** For those who may only ask about themselves. */
  notPermitted: string;
  /** For those who assign roles, but not at the chosen resource. */
  notPermittedThere: string;
  /** The chosen project or folder is gone or closed. */
  resourceClosed: string;
  notMember: string;
  decidedBy: string;
  rolesThere: string;
  noRole: string;
  recovery: string;
  permitsNothing: string;
  conditions: string;
  everythingElse: string;
}

/** What a member may do with a resource, and why. */
export const workspaceAccessMessages = defineMessages<AccessMessages>({
  en: {
    title: "Access",
    detail: (workspace) => `Who may do what in ${workspace}, and which roles decide it.`,
    loading: "Loading the access",
    member: "Member",
    resource: "Access to",
    resourceKinds: { workspace: "Workspace", project: "Project", folder: "Folder" },
    ownAccess: "Your access",
    accessOf: (name) => `Access of ${name}`,
    notPermitted: "You do not have permission to see the access of other members.",
    notPermittedThere:
      "You do not have permission to see the access of other members here. Choose a project or folder where you assign roles.",
    resourceClosed: "This project or folder is gone or closed to you. Choose another one.",
    notMember: "This person is not a member of this workspace.",
    decidedBy: "Decided at",
    rolesThere: "Roles there",
    noRole: "No role applies here.",
    recovery: "As the owner, this person can always manage and assign roles, even without a role.",
    permitsNothing: "This permits nothing.",
    conditions: "“Created by me” and “Assigned to me” are about the person with the role.",
    everythingElse: "Everything else that needs a permission is refused.",
  },
  id: {
    title: "Akses",
    detail: (workspace) =>
      `Siapa boleh melakukan apa di ${workspace}, dan peran mana yang menentukannya.`,
    loading: "Memuat akses",
    member: "Anggota",
    resource: "Akses ke",
    resourceKinds: { workspace: "Ruang kerja", project: "Proyek", folder: "Folder" },
    ownAccess: "Akses Anda",
    accessOf: (name) => `Akses ${name}`,
    notPermitted: "Anda tidak memiliki izin untuk melihat akses anggota lain.",
    notPermittedThere:
      "Anda tidak memiliki izin untuk melihat akses anggota lain di sini. Pilih proyek atau folder tempat Anda memberikan peran.",
    resourceClosed:
      "Proyek atau folder ini sudah tidak ada atau tertutup bagi Anda. Pilih yang lain.",
    notMember: "Orang ini bukan anggota ruang kerja ini.",
    decidedBy: "Ditentukan di",
    rolesThere: "Peran di sana",
    noRole: "Tidak ada peran yang berlaku di sini.",
    recovery:
      "Sebagai pemilik, orang ini selalu dapat mengelola dan memberikan peran, bahkan tanpa peran.",
    permitsNothing: "Ini tidak mengizinkan apa pun.",
    conditions: "“Dibuat oleh saya” dan “Ditugaskan kepada saya” merujuk ke pemegang peran.",
    everythingElse: "Semua hal lain yang memerlukan izin akan ditolak.",
  },
});
