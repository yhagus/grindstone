import { expect } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asAdministrator } from "./accounts";
import { apiUrl, webUrl } from "./environment";

type IssuedInvitation = components["schemas"]["v1IssueInvitationResponse"];

const INVITATIONS_URL = `${apiUrl}/api/v1/invitations`;
export const ACCEPT_URL = `${apiUrl}/api/v1/auth/invitations/accept`;

/** Invites each address in turn, as the administrator, and returns the tokens in the same order. */
export async function issueInvitations(
  request: APIRequestContext,
  emails: string[],
): Promise<string[]> {
  return asAdministrator(request, async (headers) => {
    const tokens: string[] = [];
    for (const email of emails) {
      const response = await request.post(INVITATIONS_URL, { headers, data: { email } });
      expect(response.status()).toBe(201);
      const { token }: IssuedInvitation = await response.json();
      tokens.push(token);
    }
    return tokens;
  });
}

/** Invites `email` as the administrator and returns the link to hand over. */
export async function issueInvitationLink(
  request: APIRequestContext,
  email: string,
): Promise<string> {
  const [token] = await issueInvitations(request, [email]);
  return `${webUrl}/accept-invitation#token=${token}`;
}
