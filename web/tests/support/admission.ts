import { expect } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asAdministrator } from "./accounts";
import { apiUrl } from "./environment";

export type AdmissionSettings = components["schemas"]["v1AdmissionSettings"];

export const ADMISSION_URL = `${apiUrl}/api/v1/auth/admission`;
const SETTINGS_URL = `${apiUrl}/api/v1/settings/admission`;

/** What the specs outside `tests/admission` rely on. */
export const OPEN_REGISTRATION: AdmissionSettings = {
  registrationMode: "open",
  approvedDomains: [],
  localSignInEnabled: true,
};

/** Reads the admission policy as the administrator. */
export async function readAdmission(request: APIRequestContext): Promise<AdmissionSettings> {
  return asAdministrator(request, async (headers) => {
    const response = await request.get(SETTINGS_URL, { headers });
    expect(response.status()).toBe(200);
    return response.json();
  });
}

/** Replaces the admission policy as the administrator. Only specs in `tests/admission` may do this. */
export async function replaceAdmission(
  request: APIRequestContext,
  settings: AdmissionSettings,
): Promise<void> {
  await asAdministrator(request, async (headers) => {
    const response = await request.put(SETTINGS_URL, { headers, data: settings });
    expect(response.status()).toBe(200);
  });
}
