/** Where the bytes of a file go. Whoever knows `url` can use it, so it belongs in no text, page or log. */
interface UploadTarget {
  url: string;
  headers: Record<string, string>;
}

interface TransferOptions {
  signal: AbortSignal;
  /** Gets the part of the bytes that is sent, from 0 to 1. */
  onProgress: (sentShare: number) => void;
}

/** The object storage did not take the bytes. It deliberately says nothing about the address. */
export class TransferError extends Error {
  override readonly name = "TransferError";
}

/** How long the frame of a download stays, which has to start within the lifetime of its link. */
const DOWNLOAD_START_LIMIT_MS = 60_000;

/**
 * Sends the bytes of `file` to the object storage, without anything that identifies the user. It throws
 * the reason of `signal` after an abort. `fetch` tells nothing about the progress of an upload.
 */
export function sendFile(
  file: File,
  { url, headers }: UploadTarget,
  { signal, onProgress }: TransferOptions,
): Promise<void> {
  signal.throwIfAborted();
  return new Promise((resolve, reject) => {
    const request = new XMLHttpRequest();
    const abort = (): void => request.abort();
    signal.addEventListener("abort", abort, { once: true });

    request.upload.addEventListener("progress", ({ loaded, total }) => {
      if (total > 0) onProgress(loaded / total);
    });
    request.addEventListener("abort", () => reject(signal.reason));
    request.addEventListener("error", () => reject(new TransferError("The transfer broke off")));
    request.addEventListener("load", () => {
      const isStored = request.status >= 200 && request.status < 300;
      if (isStored) resolve();
      else reject(new TransferError(`The storage answered ${request.status}`));
    });
    request.addEventListener("loadend", () => signal.removeEventListener("abort", abort));

    request.open("PUT", url);
    for (const [name, value] of Object.entries(headers)) request.setRequestHeader(name, value);
    request.send(file);
  });
}

/**
 * Lets the browser save what `url` answers. A frame of its own keeps the page open, also when the storage
 * answers with an error, and no question about unsaved edits comes up. The address is in no attribute.
 */
export function startDownload(url: string): void {
  const frame = document.createElement("iframe");
  frame.hidden = true;
  document.body.append(frame);
  frame.contentWindow?.location.replace(url);
  setTimeout(() => frame.remove(), DOWNLOAD_START_LIMIT_MS);
}
