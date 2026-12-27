import { expect } from "@playwright/test";
import type { Page } from "@playwright/test";

/** What the pages about members and invitations say in each language. */
export const MEMBER_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    staff: "Staff dashboard",
    unavailable: "This workspace is not available",
    goToStart: "Go to the start page",
    address: "Address",
    myWorkspaces: "Your workspaces",
    noWorkspaces: "You are not a member of any workspace yet.",
    members: "Members",
    allMembers: "All members",
    oneMember: "1 member",
    twoMembers: "2 members",
    owner: "Owner",
    remove: "Remove",
    removeQuestion: (email: string) =>
      `Remove ${email} from this workspace? They lose access to it at once.`,
    removed: (email: string) => `${email} is no longer a member.`,
    cancel: "Cancel",
    email: "Email",
    invite: "Invite",
    invited: (email: string) =>
      `${email} is invited. No mail is sent, so tell them yourself: they find the invitation on their Staff dashboard.`,
    admission:
      "Someone without an account has to be admitted to this installation first. Ask an administrator for that.",
    alreadyMember: "This person is already a member.",
    invalidEmail: "Enter a valid email address, such as name@example.com.",
    invitations: "Invitations",
    open: "Open",
    accepted: "Accepted",
    revoked: "Revoked",
    revoke: "Revoke",
    revokeQuestion: (email: string) =>
      `Revoke the invitation for ${email}? They can then no longer accept it.`,
    received: "Invitations for you",
    noInvitations: "You have no open invitations.",
    expires: "Expires ",
    accept: "Accept",
    closed: "This invitation is no longer open. Ask the owner of the workspace for a new one.",
    leave: "Leave workspace",
    leaveQuestion: "Leave Atlas? You lose access to it at once.",
    ownerCannotLeave:
      "You own this workspace. Transfer the ownership to another member before you leave.",
    name: "Name",
    createAccount: "Create account",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    staff: "Dasbor Staf",
    unavailable: "Ruang kerja ini tidak tersedia",
    goToStart: "Ke halaman awal",
    address: "Alamat",
    myWorkspaces: "Ruang kerja Anda",
    noWorkspaces: "Anda belum menjadi anggota ruang kerja mana pun.",
    members: "Anggota",
    allMembers: "Semua anggota",
    oneMember: "1 anggota",
    twoMembers: "2 anggota",
    owner: "Pemilik",
    remove: "Keluarkan",
    removeQuestion: (email: string) =>
      `Keluarkan ${email} dari ruang kerja ini? Aksesnya langsung hilang.`,
    removed: (email: string) => `${email} bukan anggota lagi.`,
    cancel: "Batal",
    email: "Email",
    invite: "Undang",
    invited: (email: string) =>
      `${email} sudah diundang. Tidak ada email yang dikirim, jadi beri tahu sendiri: undangannya ada di Dasbor Staf orang itu.`,
    admission:
      "Orang yang belum memiliki akun harus diterima dahulu di instalasi ini. Mintalah hal itu kepada administrator.",
    alreadyMember: "Orang ini sudah menjadi anggota.",
    invalidEmail: "Masukkan alamat email yang valid, misalnya nama@example.com.",
    invitations: "Undangan",
    open: "Terbuka",
    accepted: "Diterima",
    revoked: "Dicabut",
    revoke: "Cabut",
    revokeQuestion: (email: string) =>
      `Cabut undangan untuk ${email}? Undangan itu lalu tidak dapat diterima lagi.`,
    received: "Undangan untuk Anda",
    noInvitations: "Anda tidak memiliki undangan yang terbuka.",
    expires: "Berlaku sampai ",
    accept: "Terima",
    closed: "Undangan ini sudah tidak terbuka. Minta undangan baru kepada pemilik ruang kerja.",
    leave: "Keluar dari ruang kerja",
    leaveQuestion: "Keluar dari Atlas? Akses Anda langsung hilang.",
    ownerCannotLeave:
      "Anda pemilik ruang kerja ini. Alihkan kepemilikannya kepada anggota lain sebelum Anda keluar.",
    name: "Nama",
    createAccount: "Buat akun",
  },
] as const;

type Text = (typeof MEMBER_LANGUAGES)[number];

/** Invites the address on the members page, once it is open, and expects the explanation. */
export async function inviteOnPage(page: Page, email: string, text: Text): Promise<void> {
  const invite = page.getByRole("button", { name: text.invite, exact: true });
  // The sign-in page, which may still be there, has a field of the same name.
  await expect(invite).toBeVisible();
  await page.getByLabel(text.email).fill(email);
  await invite.click();
  await expect(page.getByText(text.invited(email))).toBeVisible();
  await expect(page.getByText(text.admission)).toBeVisible();
}

/** Accepts the invitation into the workspace on the Staff dashboard, which must be open. */
export async function acceptOnPage(page: Page, workspace: string, text: Text): Promise<void> {
  const invitation = page
    .getByRole("region", { name: text.received })
    .getByRole("listitem")
    .filter({ hasText: workspace });
  await expect(invitation).toContainText(text.expires);
  await invitation.getByRole("button", { name: text.accept }).click();
  await expect(page.getByRole("heading", { name: workspace, level: 1 })).toBeVisible();
}
