import type { GrantCondition, PermissionGroup, WorkspacePermission } from "~/utils/workspaceRoles";

interface PermissionMessages {
  names: Record<WorkspacePermission, string>;
  groups: Record<PermissionGroup, string>;
  /** Which work items a grant covers. */
  conditions: Record<GrantCondition, string>;
  /** For a permission that can be given for each field alone. */
  everyField: string;
  oneField: (key: string) => string;
  oneTransition: (from: string, to: string) => string;
}

/** The permissions in a workspace. A permission that the API adds fails the type check until it is here. */
export const workspacePermissionMessages = defineMessages<PermissionMessages>({
  en: {
    names: {
      "workspace.update": "Change the name and address",
      "workspace.manage_roles": "Manage roles",
      "membership.invite": "Invite people",
      "membership.remove": "Remove members",
      "membership.assign_roles": "Assign roles to members",
      "project.create": "Create projects",
      "project.update": "Change project settings",
      "project.delete": "Delete projects",
      "folder.view": "View folders",
      "folder.create": "Create folders",
      "folder.update": "Rename and move folders",
      "folder.delete": "Delete folders",
      "list.create": "Create lists",
      "list.update": "Rename and move lists",
      "list.delete": "Delete lists",
      "page.view": "View pages",
      "page.create": "Create pages",
      "comment.create": "Write comments",
      "work_item.view": "View work items",
      "work_item.view_field": "View fields",
      "work_item.edit_field": "Edit fields",
      "work_item.create": "Create work items",
      "work_item.edit_relationships": "Edit relationships",
      "work_item.edit_sub_items": "Edit sub-items",
      "work_item.transition": "Change the status",
      "workflow.manage": "Manage workflows",
      "trash.purge": "Delete permanently from the Trash",
    },
    groups: {
      workspace: "Workspace",
      membership: "Members",
      project: "Projects",
      folder: "Folders",
      list: "Lists",
      page: "Pages",
      comment: "Comments",
      work_item: "Work items",
      workflow: "Workflows",
      trash: "Trash",
    },
    conditions: {
      ALL: "All accessible items",
      CREATED_BY_ME: "Created by me",
      ASSIGNED_TO_ME: "Assigned to me",
    },
    everyField: "Every field",
    oneField: (key) => `Field ${key}`,
    oneTransition: (from, to) => `From ${from} to ${to}`,
  },
  id: {
    names: {
      "workspace.update": "Mengubah nama dan alamat",
      "workspace.manage_roles": "Mengelola peran",
      "membership.invite": "Mengundang orang",
      "membership.remove": "Mengeluarkan anggota",
      "membership.assign_roles": "Memberikan peran kepada anggota",
      "project.create": "Membuat proyek",
      "project.update": "Mengubah pengaturan proyek",
      "project.delete": "Menghapus proyek",
      "folder.view": "Melihat folder",
      "folder.create": "Membuat folder",
      "folder.update": "Mengganti nama dan memindahkan folder",
      "folder.delete": "Menghapus folder",
      "list.create": "Membuat daftar",
      "list.update": "Mengganti nama dan memindahkan daftar",
      "list.delete": "Menghapus daftar",
      "page.view": "Melihat halaman",
      "page.create": "Membuat halaman",
      "comment.create": "Menulis komentar",
      "work_item.view": "Melihat item kerja",
      "work_item.view_field": "Melihat bidang",
      "work_item.edit_field": "Mengubah bidang",
      "work_item.create": "Membuat item kerja",
      "work_item.edit_relationships": "Mengubah hubungan",
      "work_item.edit_sub_items": "Mengubah subitem",
      "work_item.transition": "Mengubah status",
      "workflow.manage": "Mengelola alur kerja",
      "trash.purge": "Menghapus permanen dari Sampah",
    },
    groups: {
      workspace: "Ruang kerja",
      membership: "Anggota",
      project: "Proyek",
      folder: "Folder",
      list: "Daftar",
      page: "Halaman",
      comment: "Komentar",
      work_item: "Item kerja",
      workflow: "Alur kerja",
      trash: "Sampah",
    },
    conditions: {
      ALL: "Semua item yang dapat diakses",
      CREATED_BY_ME: "Dibuat oleh saya",
      ASSIGNED_TO_ME: "Ditugaskan kepada saya",
    },
    everyField: "Semua bidang",
    oneField: (key) => `Bidang ${key}`,
    oneTransition: (from, to) => `Dari ${from} ke ${to}`,
  },
});
