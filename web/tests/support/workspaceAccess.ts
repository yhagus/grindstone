import type { Locator, Page } from "@playwright/test";

import type { Account } from "./accounts";

/** What the pages say about the roles of members and what these permit, in each language. */
export const ACCESS_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    allMembers: "All members",
    changeRoles: "Change roles",
    held: (roles: string) => `Roles: ${roles}`,
    noRoles: "No roles",
    seeEffect: "See the effect",
    effect: "With these roles",
    save: "Save roles",
    saved: (email: string) => `The roles of ${email} are saved.`,
    changedMeanwhile:
      "Somebody changed the roles of this member in the meantime, so nothing is saved yet. The list now shows the current roles with your changes on top. Check it, then save again.",
    roleRejected:
      "Nothing was changed. A selected role was deleted in the meantime, or you selected more than 50. The list now shows the current roles.",
    delegationExceeded:
      "Nothing was changed. This would give more than you may pass on. You can only give permissions that your own roles contain, with the same limits.",
    permissionLost: "Nothing was changed. You no longer have the permission for this.",
    email: "Email",
    invite: "Invite",
    invitations: "Invitations",
    rolesToConfer: "Roles they get when they accept",
    revoke: "Revoke",
    revoked: "Revoked",
    received: "Invitations for you",
    accept: "Accept",
    remove: "Remove",
    settings: "Settings",
    access: "Access",
    members: "Members",
    member: "Member",
    resource: "Access to",
    workspaceResource: (name: string) => `Workspace: ${name}`,
    ownAccess: "Your access",
    accessOf: (name: string) => `Access of ${name}`,
    accessNotPermitted: "You do not have permission to see the access of other members.",
    notMember: "This person is not a member of this workspace.",
    decidedAtWorkspace: "Decided atWorkspace",
    noRole: "No role applies here.",
    recovery: "As the owner, this person can always manage and assign roles, even without a role.",
    permitsNothing: "This permits nothing.",
    everythingElse: "Everything else that needs a permission is refused.",
    permissions: {
      update: "Change the name and address",
      manageRoles: "Manage roles",
      invite: "Invite people",
      remove: "Remove members",
      assignRoles: "Assign roles to members",
    },
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    allMembers: "Semua anggota",
    changeRoles: "Ubah peran",
    held: (roles: string) => `Peran: ${roles}`,
    noRoles: "Tanpa peran",
    seeEffect: "Lihat dampaknya",
    effect: "Dengan peran ini",
    save: "Simpan peran",
    saved: (email: string) => `Peran ${email} sudah disimpan.`,
    changedMeanwhile:
      "Seseorang sudah mengubah peran anggota ini sementara itu, jadi belum ada yang disimpan. Daftar sekarang menampilkan peran terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
    roleRejected:
      "Tidak ada yang diubah. Salah satu peran yang dipilih sudah dihapus, atau Anda memilih lebih dari 50. Daftar sekarang menampilkan peran terbaru.",
    delegationExceeded:
      "Tidak ada yang diubah. Ini akan memberikan lebih dari yang boleh Anda teruskan. Anda hanya dapat memberikan izin yang ada dalam peran Anda sendiri, dengan batasan yang sama.",
    permissionLost: "Tidak ada yang diubah. Anda tidak lagi memiliki izin untuk ini.",
    email: "Email",
    invite: "Undang",
    invitations: "Undangan",
    rolesToConfer: "Peran yang diterima saat undangan disetujui",
    revoke: "Cabut",
    revoked: "Dicabut",
    received: "Undangan untuk Anda",
    accept: "Terima",
    remove: "Keluarkan",
    settings: "Pengaturan",
    access: "Akses",
    members: "Anggota",
    member: "Anggota",
    resource: "Akses ke",
    workspaceResource: (name: string) => `Ruang kerja: ${name}`,
    ownAccess: "Akses Anda",
    accessOf: (name: string) => `Akses ${name}`,
    accessNotPermitted: "Anda tidak memiliki izin untuk melihat akses anggota lain.",
    notMember: "Orang ini bukan anggota ruang kerja ini.",
    decidedAtWorkspace: "Ditentukan diRuang kerja",
    noRole: "Tidak ada peran yang berlaku di sini.",
    recovery:
      "Sebagai pemilik, orang ini selalu dapat mengelola dan memberikan peran, bahkan tanpa peran.",
    permitsNothing: "Ini tidak mengizinkan apa pun.",
    everythingElse: "Semua hal lain yang memerlukan izin akan ditolak.",
    permissions: {
      update: "Mengubah nama dan alamat",
      manageRoles: "Mengelola peran",
      invite: "Mengundang orang",
      remove: "Mengeluarkan anggota",
      assignRoles: "Memberikan peran kepada anggota",
    },
  },
] as const;

export const [ENGLISH] = ACCESS_LANGUAGES;
export type AccessText = (typeof ACCESS_LANGUAGES)[number];

export function rowOfMember(page: Page, member: Account, text: AccessText): Locator {
  return page
    .getByRole("region", { name: text.allMembers })
    .getByRole("listitem")
    .filter({ hasText: member.email });
}

/** Opens the roles of the member on the members page, and returns their part of the row. */
export async function editRoles(page: Page, member: Account, text: AccessText): Promise<Locator> {
  const row = rowOfMember(page, member, text);
  await row.getByRole("button", { name: text.changeRoles }).click();
  return row;
}

/** The checkbox of a role in `within`. */
export function roleBox(within: Locator, role: string): Locator {
  return within.getByRole("checkbox", { name: role, exact: true });
}

/** The permissions that the part of the page called `title` lists, each with its limits. */
export function listedPermissions(page: Page, title: string): Locator {
  return page.getByRole("region", { name: title, exact: true }).getByRole("listitem");
}
