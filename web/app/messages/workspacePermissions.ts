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
      "folder.view": "View folders",
      "folder.create": "Create folders",
      "folder.delete": "Delete folders",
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
    },
    groups: {
      workspace: "Workspace",
      membership: "Members",
      folder: "Folders",
      page: "Pages",
      comment: "Comments",
      work_item: "Work items",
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
      "folder.view": "Melihat folder",
      "folder.create": "Membuat folder",
      "folder.delete": "Menghapus folder",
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
    },
    groups: {
      workspace: "Ruang kerja",
      membership: "Anggota",
      folder: "Folder",
      page: "Halaman",
      comment: "Komentar",
      work_item: "Item kerja",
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
