import type { components } from "~/generated/api";

type Schemas = components["schemas"];
type Receipt = Schemas["v1SubmitPublicIntakeFormResponse"];

/**
 * How long a link for the bytes of a file is used again. The API gives it for 5 minutes, and the clock of this device
 * need not agree with the time that comes with it.
 */
const LINK_REUSE_MS = 4 * 60_000;

interface PublicIntakeRequests {
  read(token: string): Promise<PublicIntakeForm>;
  /** Makes the request, or keeps it back for its files. The same `requestKey` never makes a second one. */
  submit(body: Schemas["v1SubmitPublicIntakeFormRequest"]): Promise<Receipt>;
  /** Hands over a request that waited for its files. */
  finish(body: Schemas["v1FinishPublicIntakeRequestRequest"]): Promise<unknown>;
  /** Sends files to the request with the draft token. Keep it as long as an upload can be tried again. */
  startSender(token: string, draftToken: string): UploadSender;
}

/** What the API offers to people without an account who have the link of a form. No request has the session. */
export function usePublicIntakeRequests(): PublicIntakeRequests {
  const { $api } = useNuxtApp();
  const path = "/api/v1/public/intake-forms";

  return {
    read: (token) => unwrap($api.POST(`${path}/read`, { body: { token }, ...WITHOUT_SESSION })),
    submit: (body) => unwrap($api.POST(`${path}/submit`, { body, ...WITHOUT_SESSION })),
    finish: (body) => unwrap($api.POST(`${path}/finish`, { body, ...WITHOUT_SESSION })),
    startSender(token, draftToken) {
      type Reservation = {
        file: File;
        contentType: string;
        link: Awaited<ReturnType<UploadSender["reserve"]>>;
        madeAt: number;
      };
      const reservations = new Map<string, Reservation>();

      async function reserve(file: File, contentType: string): Promise<Reservation["link"]> {
        const { name, size: sizeBytes } = file;
        const body = { token, draftToken, name, contentType, sizeBytes };
        const link = await unwrap($api.POST(`${path}/create-upload`, { body, ...WITHOUT_SESSION }));
        reservations.set(link.id, { file, contentType, link, madeAt: Date.now() });
        return link;
      }

      return {
        reserve,
        // Nothing renews a link here, so an old one gives way to another reservation.
        renewLink(id) {
          const known = reservations.get(id);
          if (!known) throw new Error("This upload belongs to another request.");
          if (Date.now() - known.madeAt < LINK_REUSE_MS) return Promise.resolve(known.link);
          return reserve(known.file, known.contentType);
        },
        async confirm(id) {
          const body = { token, draftToken, id };
          await unwrap($api.POST(`${path}/confirm-upload`, { body, ...WITHOUT_SESSION }));
        },
      };
    },
  };
}
