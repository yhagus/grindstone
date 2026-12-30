import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";
import { addMember } from "./workspaces";

type Workspace = components["schemas"]["v1WorkspaceView"];
export type Role = components["schemas"]["v1WorkspaceRoleView"];
type Grant = components["schemas"]["v1WorkspaceGrant"];
type Permission = Grant["permission"];
type Assignments = components["schemas"]["v1ListScopeAssignmentsResponse"];

/** A grant for everything in the workspace. */
export function grantOf(permission: Permission): Grant {
  return { permission, condition: "ALL", target: "" };
}

function toGrant(granted: Permission | Grant): Grant {
  return typeof granted === "string" ? grantOf(granted) : granted;
}

function rolesUrl(workspace: Workspace): string {
  return `${apiUrl}/api/v1/workspaces/${workspace.id}/roles`;
}

/** Creates a role as `actor`, usually the owner. A permission alone is a grant for everything. */
export async function createRole(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
  name: string,
  permissions: (Permission | Grant)[] = [],
): Promise<Role> {
  return asUser(request, actor, async (headers) => {
    const grants = permissions.map(toGrant);
    const data = { name, grants };
    const creation = await request.post(rolesUrl(workspace), { headers, data });
    expect(creation.status()).toBe(201);
    return creation.json();
  });
}

/** What the API reports to `actor` about every role of the workspace. */
export async function readRoles(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
): Promise<Role[]> {
  return asUser(request, actor, async (headers) => {
    const list = await request.get(rolesUrl(workspace), { headers, params: { limit: 100 } });
    expect(list.status()).toBe(200);
    const { items }: components["schemas"]["v1ListWorkspaceRolesResponse"] = await list.json();
    return items;
  });
}

/** The role called `name`, as the API reports it to `actor`. */
export async function readRole(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
  name: string,
): Promise<Role> {
  const role = (await readRoles(request, workspace, actor)).find((each) => each.name === name);
  if (!role) throw new Error(`The workspace has no role ${name}.`);
  return role;
}

/** Changes the role as `actor`, from its current state. */
export async function changeRole(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
  name: string,
  changes: { name?: string; description?: string; permissions?: (Permission | Grant)[] },
): Promise<void> {
  const { id, updatedAt } = await readRole(request, workspace, actor, name);
  await asUser(request, actor, async (headers) => {
    const { permissions, ...fields } = changes;
    const data = { ...fields, updatedAt, grants: permissions?.map(toGrant) };
    const change = await request.patch(`${rolesUrl(workspace)}/${id}`, { headers, data });
    expect(change.status()).toBe(200);
  });
}

/** Deletes the role called `name` as `actor`. Nobody may hold it. */
export async function deleteRole(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
  name: string,
): Promise<void> {
  const { id } = await readRole(request, workspace, actor, name);
  await asUser(request, actor, async (headers) => {
    const deletion = await request.delete(`${rolesUrl(workspace)}/${id}`, { headers });
    expect(deletion.status()).toBe(204);
  });
}

/** Makes these the only roles of `member` in the whole workspace, or in one project or folder, as its owner. */
export async function assignRoles(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
  member: Account,
  roles: Role[],
  scopeId = workspace.id,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const membersUrl = `${apiUrl}/api/v1/workspaces/${workspace.id}/members`;
    const members: components["schemas"]["v1ListMembersResponse"] = await (
      await request.get(membersUrl, { headers })
    ).json();
    const userId = members.items.find(({ user }) => user.email === member.email)?.user.id;
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/scopes/${scopeId}/assignments`;
    const list: Assignments = await (await request.get(url, { headers })).json();
    const held = list.items.find(({ user }) => user.id === userId)?.roles ?? [];
    const data = { roleIds: roles.map(({ id }) => id), expectedRoleIds: held.map(({ id }) => id) };
    const assignment = await request.put(`${url}/${userId}`, { headers, data });
    expect(assignment.status()).toBe(200);
  });
}

/** The names of the roles that `member` holds in the whole workspace, as its owner reads them. */
export async function readHeldRoles(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
  member: Account,
): Promise<string[]> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/scopes/${workspace.id}/assignments`;
    const list = await request.get(url, { headers });
    expect(list.status()).toBe(200);
    const { items }: Assignments = await list.json();
    return (
      items.find(({ user }) => user.email === member.email)?.roles.map(({ name }) => name) ?? []
    );
  });
}

/** Adds `member` to the workspace with a role of these permissions, and returns that role. */
export async function addMemberWith(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
  member: Account,
  permissions: (Permission | Grant)[],
): Promise<Role> {
  await addMember(request, workspace, owner, member);
  const role = await createRole(request, workspace, owner, `Role of ${member.email}`, permissions);
  await assignRoles(request, workspace, owner, member, [role]);
  return role;
}

/** What the pages about roles say in each language. */
export const ROLE_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    roles: "Roles",
    allRoles: "All roles",
    presets: { owner: "Preset: Owner", member: "Preset: Member" },
    name: "Name",
    create: "Create role",
    duplicate: "Duplicate",
    copyName: "Name of the copy",
    copySuggestion: "Copy of Member",
    createCopy: "Create copy",
    remove: "Delete",
    removed: (role: string) => `The role ${role} is deleted.`,
    inUse:
      "This role is in use. Take it from every member first, and revoke the open invitations that include it.",
    nameTaken: "Another role in this workspace has this name. Choose another one.",
    ownership: "This role is separate from the ownership. Changing it never changes the owner.",
    save: "Save changes",
    saved: "The changes are saved.",
    unsaved: "You have unsaved changes.",
    discard: "Discard my changes",
    leaveQuestion: "Leave without saving?",
    leave: "Leave page",
    stay: "Keep editing",
    changedMeanwhile:
      "Somebody changed this role in the meantime, so nothing is saved yet. The form now shows the current role with your changes on top. Check it, then save again.",
    storedNow: (value: string) => `Stored now: ${value}`,
    delegationExceeded:
      "Nothing was changed. This would give more than you may pass on. You can only give permissions that your own roles contain, with the same limits.",
    unavailableAdded:
      "Nothing was saved. You added a permission that is not available yet. Remove it, then save again.",
    readOnly: "You can see this role but not change it.",
    missing: "This role does not exist",
    search: "Search permissions",
    searchForMembers: "member",
    threeResults: "3 results",
    selectResults: "Select all results",
    clearResults: "Clear all results",
    selectAll: "Select all",
    unavailable: "Not available yet",
    fields: "Fields",
    oneField: "One field",
    fieldKey: "Field key",
    appliesTo: "Applies to",
    addAnother: "Add another",
    createdByMe: "Created by me",
    assignedToMe: "Assigned to me",
    owner: "Owner",
    pages: "Pages",
    workItems: "Work items",
    groups: [
      "Workspace",
      "Members",
      "Projects",
      "Folders",
      "Lists",
      "Trash",
      "Workflows",
      "Work items",
      "Custom fields",
      "Cycles",
      "Modules",
      "Intake",
      "Automation",
      "Pages",
      "Views",
      "Comments",
      "Time",
      "Recurring work items",
      "Timesheets",
      "Attachments",
      "Approvals",
    ],
    permissions: {
      update: "Change the name and address",
      manageRoles: "Manage roles",
      invite: "Invite people",
      remove: "Remove members",
      assignRoles: "Assign roles to members",
      viewFolders: "View folders",
      createPages: "Create pages",
      viewWorkItems: "View work items",
      viewFields: "View fields",
      viewPages: "View pages",
    },
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    roles: "Peran",
    allRoles: "Semua peran",
    presets: { owner: "Preset: Pemilik", member: "Preset: Anggota" },
    name: "Nama",
    create: "Buat peran",
    duplicate: "Duplikat",
    copyName: "Nama salinan",
    copySuggestion: "Salinan Member",
    createCopy: "Buat salinan",
    remove: "Hapus",
    removed: (role: string) => `Peran ${role} sudah dihapus.`,
    inUse:
      "Peran ini sedang dipakai. Cabut dahulu dari setiap anggota, dan cabut undangan terbuka yang menyertakannya.",
    nameTaken: "Peran lain di ruang kerja ini memakai nama ini. Pilih nama lain.",
    ownership:
      "Peran ini terpisah dari kepemilikan. Mengubahnya tidak pernah mengubah pemilik ruang kerja.",
    save: "Simpan perubahan",
    saved: "Perubahan sudah disimpan.",
    unsaved: "Ada perubahan yang belum disimpan.",
    discard: "Buang perubahan saya",
    leaveQuestion: "Tinggalkan halaman tanpa menyimpan?",
    leave: "Tinggalkan halaman",
    stay: "Lanjutkan mengedit",
    changedMeanwhile:
      "Seseorang sudah mengubah peran ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan peran terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
    storedNow: (value: string) => `Tersimpan sekarang: ${value}`,
    delegationExceeded:
      "Tidak ada yang diubah. Ini akan memberikan lebih dari yang boleh Anda teruskan. Anda hanya dapat memberikan izin yang ada dalam peran Anda sendiri, dengan batasan yang sama.",
    unavailableAdded:
      "Tidak ada yang disimpan. Anda menambahkan izin yang belum tersedia. Hapus izin itu, lalu simpan lagi.",
    readOnly: "Anda dapat melihat peran ini, tetapi tidak dapat mengubahnya.",
    missing: "Peran ini tidak ada",
    search: "Cari izin",
    searchForMembers: "anggota",
    threeResults: "3 hasil",
    selectResults: "Pilih semua hasil",
    clearResults: "Kosongkan semua hasil",
    selectAll: "Pilih semua",
    unavailable: "Belum tersedia",
    fields: "Bidang",
    oneField: "Satu bidang",
    fieldKey: "Kunci bidang",
    appliesTo: "Berlaku untuk",
    addAnother: "Tambah lagi",
    createdByMe: "Dibuat oleh saya",
    assignedToMe: "Ditugaskan kepada saya",
    owner: "Pemilik",
    pages: "Halaman",
    workItems: "Item kerja",
    groups: [
      "Ruang kerja",
      "Anggota",
      "Proyek",
      "Folder",
      "Daftar",
      "Sampah",
      "Alur kerja",
      "Item kerja",
      "Bidang khusus",
      "Siklus",
      "Modul",
      "Permintaan masuk",
      "Otomatisasi",
      "Halaman",
      "Tampilan",
      "Komentar",
      "Waktu",
      "Item kerja berulang",
      "Lembar waktu",
      "Lampiran",
      "Persetujuan",
    ],
    permissions: {
      update: "Mengubah nama dan alamat",
      manageRoles: "Mengelola peran",
      invite: "Mengundang orang",
      remove: "Mengeluarkan anggota",
      assignRoles: "Memberikan peran kepada anggota",
      viewFolders: "Melihat folder",
      createPages: "Membuat halaman",
      viewWorkItems: "Melihat item kerja",
      viewFields: "Melihat bidang",
      viewPages: "Melihat halaman",
    },
  },
] as const;

export type RoleText = (typeof ROLE_LANGUAGES)[number];

export function roleRow(page: Page, name: string, text: RoleText): Locator {
  return page
    .getByRole("region", { name: text.allRoles })
    .getByRole("listitem")
    .filter({ has: page.getByRole("link", { name, exact: true }) });
}

/** The checkbox of a permission in the editor. */
export function permissionBox(page: Page, name: string): Locator {
  return page.getByRole("checkbox", { name, exact: true });
}

/** Opens the role from the list, which must be open. */
export async function openRole(page: Page, name: string, text: RoleText): Promise<void> {
  await roleRow(page, name, text).getByRole("link", { name, exact: true }).click();
  await expect(page.getByRole("heading", { name, level: 1 })).toBeVisible();
}

export async function saveRole(page: Page, text: RoleText): Promise<void> {
  await page.getByRole("button", { name: text.save }).click();
  await expect(page.getByText(text.saved)).toBeVisible();
}

/** The permissions of the role called `name`, in the order of the alphabet. */
export async function readPermissions(
  request: APIRequestContext,
  workspace: Workspace,
  actor: Account,
  name: string,
): Promise<Permission[]> {
  const { grants } = await readRole(request, workspace, actor, name);
  return grants.map(({ permission }) => permission).toSorted();
}

/** Lets the catalog say that the API does not have the permissions about pages yet, as with a later feature. */
export async function withholdPages(page: Page): Promise<void> {
  await page.route(`${apiUrl}/api/v1/workspaces/*/permissions`, async (route) => {
    const response = await route.fetch();
    const catalog: components["schemas"]["v1WorkspacePermissionView"][] = await response.json();
    const json = catalog.map((each) => ({ ...each, available: !each.name.startsWith("page.") }));
    await route.fulfill({ response, json });
  });
}

/** Refuses every change of a role as the API does when it adds a permission that is not available yet. */
export async function refuseUnavailable(page: Page): Promise<void> {
  await page.route(`${apiUrl}/api/v1/workspaces/*/roles/*`, async (route) => {
    if (route.request().method() !== "PATCH") return route.fallback();
    const json = { statusCode: 409, errorCode: "PERMISSION_UNAVAILABLE", message: "Unavailable" };
    await route.fulfill({ status: 409, json });
  });
}
