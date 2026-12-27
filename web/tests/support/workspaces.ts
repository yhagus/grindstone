import { randomUUID } from "node:crypto";

import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asAdministrator, asUser, findUserId, newAccount } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

type Workspace = components["schemas"]["v1WorkspaceView"];

/** What the pages about workspaces say in each language. */
export const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    navigation: "Administration",
    administrator: "Administrator dashboard",
    staff: "Staff dashboard",
    switchToStaff: "Switch to Staff",
    organization: "Organization",
    workspaces: "Workspaces",
    createTitle: "Create a workspace",
    allWorkspaces: "All workspaces",
    forbidden: "You do not have permission for this. Ask an administrator for access.",
    myWorkspaces: "Your workspaces",
    noWorkspaces: "You are not a member of any workspace yet.",
    name: "Name",
    address: "Address",
    searchLabel: "Name or email",
    search: "Search",
    choose: "Choose as owner",
    ownerEmail: "Owner's email (optional)",
    create: "Create workspace",
    createdFor: (name: string, email: string) => `${name} is created. Its owner is ${email}.`,
    notPermitted:
      "You do not have permission to create a workspace. Ask an administrator for access.",
    unavailable: "This workspace is not available",
    unavailableDetail:
      "The address may be wrong, or you may not be a member. Ask somebody who can invite people to the workspace for access.",
    save: "Save changes",
    saved: "The changes are saved.",
    changedMeanwhile:
      "This workspace was changed in the meantime, so your changes are not saved. The form now shows the current name and address.",
    addressInvalid:
      "Use 2 to 40 lower-case letters and digits, with single dashes between them, such as atlas-team.",
    addressReserved: "The application uses this address itself. Choose another one.",
    addressTaken: "Another workspace has or had this address. Choose another one.",
    nameInvalid: "Enter a name of up to 200 characters.",
    ownerIneligible:
      "This person cannot own a workspace. The owner needs an account with Staff access.",
    ownerRequired: "Choose who owns the workspace.",
    requiredOwnerEmail: "Owner's email",
    searchForbidden:
      "You do not have permission to search for users. Enter the address of someone with Staff access.",
    emailInvalid: "Enter a valid email address, such as name@example.com.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    navigation: "Administrasi",
    administrator: "Dasbor Administrator",
    staff: "Dasbor Staf",
    switchToStaff: "Beralih ke Staf",
    organization: "Organisasi",
    workspaces: "Ruang Kerja",
    createTitle: "Buat ruang kerja baru",
    allWorkspaces: "Semua ruang kerja",
    forbidden: "Anda tidak memiliki izin untuk ini. Minta akses kepada administrator.",
    myWorkspaces: "Ruang kerja Anda",
    noWorkspaces: "Anda belum menjadi anggota ruang kerja mana pun.",
    name: "Nama",
    address: "Alamat",
    searchLabel: "Nama atau email",
    search: "Cari",
    choose: "Pilih sebagai pemilik",
    ownerEmail: "Email pemilik (opsional)",
    create: "Buat ruang kerja",
    createdFor: (name: string, email: string) => `${name} sudah dibuat. Pemiliknya ${email}.`,
    notPermitted:
      "Anda tidak memiliki izin untuk membuat ruang kerja. Minta akses kepada administrator.",
    unavailable: "Ruang kerja ini tidak tersedia",
    unavailableDetail:
      "Alamatnya mungkin salah, atau Anda bukan anggotanya. Minta akses kepada orang yang dapat mengundang ke ruang kerja itu.",
    save: "Simpan perubahan",
    saved: "Perubahan sudah disimpan.",
    changedMeanwhile:
      "Ruang kerja ini sudah diubah sementara itu, jadi perubahan Anda tidak disimpan. Formulir sekarang menampilkan nama dan alamat terbaru.",
    addressInvalid:
      "Gunakan 2 sampai 40 huruf kecil dan angka, dengan satu tanda hubung di antaranya, misalnya tim-atlas.",
    addressReserved: "Alamat ini dipakai oleh aplikasi. Pilih alamat lain.",
    addressTaken: "Alamat ini sedang atau pernah dipakai ruang kerja lain. Pilih alamat lain.",
    nameInvalid: "Masukkan nama sepanjang paling banyak 200 karakter.",
    ownerIneligible:
      "Orang ini tidak dapat memiliki ruang kerja. Pemilik memerlukan akun dengan akses Staf.",
    ownerRequired: "Pilih siapa pemilik ruang kerja ini.",
    requiredOwnerEmail: "Email pemilik",
    searchForbidden:
      "Anda tidak memiliki izin untuk mencari pengguna. Masukkan alamat orang yang memiliki akses Staf.",
    emailInvalid: "Masukkan alamat email yang valid, misalnya nama@example.com.",
  },
] as const;

export const [ENGLISH] = LANGUAGES;

/** An address that no other test uses. Nothing is there yet. */
export function uniqueSlug(): string {
  return `atlas-${randomUUID().slice(0, 13)}`;
}

/** The link above a page of the workspace `name`, which leads to its home. */
export function breadcrumb(page: Page, name: string): Locator {
  return page
    .getByRole("navigation", { name: /^(Breadcrumbs|Jejak halaman)$/ })
    .getByRole("link", { name, exact: true });
}

/** Creates a workspace as the administrator, who gets no access to it. */
export async function createWorkspace(
  request: APIRequestContext,
  owner: Account,
  name = "Atlas",
): Promise<Workspace> {
  return asAdministrator(request, async (headers) => {
    const data = { name, slug: uniqueSlug(), ownerEmail: owner.email };
    const creation = await request.post(`${apiUrl}/api/v1/workspaces`, { headers, data });
    expect(creation.status()).toBe(201);
    return creation.json();
  });
}

/** Creates `count` workspaces for the owner, which the API lists before "Zephyr". */
export async function createWorkspaces(
  request: APIRequestContext,
  owner: Account,
  count: number,
): Promise<void> {
  await asAdministrator(request, async (headers) => {
    for (let number = 1; number <= count; number++) {
      const data = { name: `Atlas ${number}`, slug: uniqueSlug(), ownerEmail: owner.email };
      const creation = await request.post(`${apiUrl}/api/v1/workspaces`, { headers, data });
      expect(creation.status()).toBe(201);
    }
  });
}

/** Invites the address into the workspace as its owner and returns the ID of the invitation. */
export async function inviteToWorkspace(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
  email: string,
): Promise<string> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/invitations`;
    const issue = await request.post(url, { headers, data: { email } });
    expect(issue.status()).toBe(201);
    const { id }: components["schemas"]["v1WorkspaceInvitationView"] = await issue.json();
    return id;
  });
}

/** Makes the user a member of the workspace, through an invitation that they accept. */
export async function addMember(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
  member: Account,
): Promise<void> {
  const id = await inviteToWorkspace(request, workspace, owner, member.email);
  await asUser(request, member, async (headers) => {
    const url = `${apiUrl}/api/v1/workspace-invitations/${id}/accept`;
    expect((await request.post(url, { headers })).status()).toBe(200);
  });
}

/** Makes the member the owner of the workspace, as its current owner. */
export async function transferOwnership(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
  successor: Account,
): Promise<void> {
  const successorId = await asAdministrator(request, (headers) =>
    findUserId(request, headers, successor),
  );
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/transfer-ownership`;
    const transfer = await request.post(url, { headers, data: { successorId } });
    expect(transfer.status()).toBe(200);
  });
}

/** Changes the name or address of the workspace as its owner, from its current state. */
export async function changeWorkspace(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
  changes: { name?: string; slug?: string },
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
    const { updatedAt }: Workspace = await (await request.get(url, { headers })).json();
    const change = await request.patch(url, { headers, data: { ...changes, updatedAt } });
    expect(change.status()).toBe(200);
  });
}

/** Reads the name and address that the API reports to the owner of the workspace. */
export async function readWorkspace(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
): Promise<Pick<Workspace, "name" | "slug">> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
    const { name, slug }: Workspace = await (await request.get(url, { headers })).json();
    return { name, slug };
  });
}

/** Takes the membership away from `member`, as the owner of the workspace. */
export async function removeMember(
  request: APIRequestContext,
  workspace: Workspace,
  owner: Account,
  member: Account,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const membersUrl = `${apiUrl}/api/v1/workspaces/${workspace.id}/members`;
    const list = await request.get(membersUrl, { headers });
    const { items }: components["schemas"]["v1ListMembersResponse"] = await list.json();
    const userId = items.find(({ user }) => user.email === member.email)?.user.id;
    expect((await request.delete(`${membersUrl}/${userId}`, { headers })).status()).toBe(204);
  });
}

type Permission = components["schemas"]["v1RoleView"]["permissions"][number];

/** Creates a user with these permissions only. They also decide which dashboard the user opens. */
export async function createUserWithPermission(
  request: APIRequestContext,
  ...permissions: Permission[]
): Promise<Account> {
  const account = newAccount();
  await asAdministrator(request, async (headers) => {
    const creation = await request.post(`${apiUrl}/api/v1/roles`, {
      headers,
      data: { name: `only-${randomUUID()}`, permissions },
    });
    expect(creation.status()).toBe(201);
    const role: components["schemas"]["v1RoleView"] = await creation.json();
    const data = { ...account, roleIds: [role.id], emailVerified: true };
    const user = await request.post(`${apiUrl}/api/v1/users`, { headers, data });
    expect(user.status()).toBe(201);
  });
  return account;
}
