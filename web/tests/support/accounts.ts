import { randomUUID } from "node:crypto";

import { expect } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { administrator, apiUrl } from "./environment";
import type { Credentials } from "./environment";
import { waitForMailedLink } from "./mail";

const SESSIONS_URL = `${apiUrl}/api/v1/auth/sessions`;
const LOGOUT_URL = `${apiUrl}/api/v1/auth/logout`;
const USERS_URL = `${apiUrl}/api/v1/users`;
const ROLES_URL = `${apiUrl}/api/v1/roles`;

/** The roles that the seed creates. `user` gives the Staff identity and `admin` the Administrator one. */
type SeededRole = "admin" | "user";

export type Account = Credentials & { name: string };

type AuthorizationHeader = { Authorization: string };

/** An address that no other test uses. Nothing is registered with it yet. */
export function uniqueEmail(): string {
  return `user-${randomUUID()}@example.test`;
}

/** An account of the test's own. It does not exist until the test registers it. */
export function newAccount(): Account {
  return { name: "Grace Hopper", email: uniqueEmail(), password: "first-password" };
}

/** Registers an account of the test's own through the API. Its email address is not verified. */
export async function createUnverifiedAccount(request: APIRequestContext): Promise<Account> {
  const account = newAccount();
  const registration = await request.post(`${apiUrl}/api/v1/auth/register`, { data: account });
  expect(registration.status()).toBe(201);

  return account;
}

/** Registers an account of the test's own through the API and verifies its email address. */
export async function createVerifiedAccount(request: APIRequestContext): Promise<Account> {
  const account = await createUnverifiedAccount(request);

  const link = await waitForMailedLink(request, account.email, "/verify-email");
  const verification = await request.post(`${apiUrl}/api/v1/auth/email/verify`, {
    data: { token: new URL(link).searchParams.get("token") },
  });
  expect(verification.status()).toBe(204);

  return account;
}

/** Creates an account of the test's own as the administrator, with a verified email address. */
export async function createUser(
  request: APIRequestContext,
  roles: SeededRole[],
  name?: string,
): Promise<Account> {
  const account = { ...newAccount(), ...(name && { name }) };
  await asAdministrator(request, async (headers) => {
    const roleIds = await findRoleIds(request, headers, roles);
    const data = { ...account, roleIds, emailVerified: true };
    expect((await request.post(USERS_URL, { headers, data })).status()).toBe(201);
  });

  return account;
}

/** Gives the account exactly these roles, as the administrator. */
export async function replaceRoles(
  request: APIRequestContext,
  account: Credentials,
  roles: SeededRole[],
): Promise<void> {
  await asAdministrator(request, async (headers) => {
    const id = await findUserId(request, headers, account);
    const data = { roleIds: await findRoleIds(request, headers, roles) };
    expect((await request.patch(`${USERS_URL}/${id}`, { headers, data })).status()).toBe(200);
  });
}

/** Enables or disables an identity of the account, as the administrator. */
export async function setIdentity(
  request: APIRequestContext,
  account: Credentials,
  identityType: "administrator" | "staff",
  enabled: boolean,
): Promise<void> {
  await asAdministrator(request, async (headers) => {
    const id = await findUserId(request, headers, account);
    const url = `${USERS_URL}/${id}/identities/${identityType}`;
    expect((await request.put(url, { headers, data: { enabled } })).status()).toBe(200);
  });
}

export async function findUserId(
  request: APIRequestContext,
  headers: AuthorizationHeader,
  account: Credentials,
): Promise<string> {
  const search = await request.get(USERS_URL, { headers, params: { search: account.email } });
  const { items }: components["schemas"]["v1ListUsersResponse"] = await search.json();
  return items.find(({ email }) => email === account.email)?.id ?? `no user ${account.email}`;
}

async function findRoleIds(
  request: APIRequestContext,
  headers: AuthorizationHeader,
  names: SeededRole[],
): Promise<string[]> {
  const response = await request.get(ROLES_URL, { headers });
  const roles: components["schemas"]["v1ListRolesResponse"] = await response.json();
  return names.map((name) => roles.find((role) => role.name === name)?.id ?? `no role ${name}`);
}

/** Runs `task` as the administrator, like `asUser`. */
export async function asAdministrator<Result>(
  request: APIRequestContext,
  task: (headers: AuthorizationHeader) => Promise<Result>,
): Promise<Result> {
  return asUser(request, administrator, task);
}

/** Runs `task` in a session of its own, ends that session and returns what `task` returned. */
export async function asUser<Result>(
  request: APIRequestContext,
  account: Credentials,
  task: (headers: AuthorizationHeader) => Promise<Result>,
): Promise<Result> {
  const headers = await signInElsewhere(request, account);
  const result = await task(headers);
  expect((await request.post(LOGOUT_URL, { headers })).status()).toBe(204);

  return result;
}

/** Ends every session of the account from outside the browser under test. */
export async function revokeSessions(
  request: APIRequestContext,
  account: Credentials,
): Promise<void> {
  const headers = await signInElsewhere(request, account);
  expect((await request.delete(SESSIONS_URL, { headers })).status()).toBe(204);
  expect((await request.post(LOGOUT_URL, { headers })).status()).toBe(204);
}

/** How many sessions of the account the API still accepts. */
export async function countSessions(
  request: APIRequestContext,
  account: Credentials,
): Promise<number> {
  const headers = await signInElsewhere(request, account);
  const response = await request.get(SESSIONS_URL, { headers });
  const sessions: components["schemas"]["v1SessionView"][] = await response.json();
  expect((await request.post(LOGOUT_URL, { headers })).status()).toBe(204);

  return sessions.filter((session) => !session.current).length;
}

/** Starts a second session through the API, as another device would, and returns its headers. */
async function signInElsewhere(
  request: APIRequestContext,
  { email, password }: Credentials,
): Promise<AuthorizationHeader> {
  const response = await request.post(`${apiUrl}/api/v1/auth/login`, { data: { email, password } });
  expect(response.status()).toBe(200);
  const { accessToken }: components["schemas"]["v1LoginResponse"] = await response.json();

  return { Authorization: `Bearer ${accessToken}` };
}
