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
