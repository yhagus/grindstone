/** How long the address of a saved file stays valid. The browser reads it after the click. */
const SAVE_LIMIT_MS = 60_000;

const PARAMETER = /;\s*([\w*-]+)\s*=\s*(?:"((?:\\.|[^"\\])*)"|([^\s;]*))/g;
const ENCODED_VALUE = /^utf-8'[^']*'(.+)$/i;

/** The name in a `Content-Disposition` header. A name beyond ASCII is in `filename*`, which comes first. */
export function readFileName(disposition: string | null): string | undefined {
  const parameters = new Map<string, string>();
  for (const [, name = "", quoted, plain = ""] of (disposition ?? "").matchAll(PARAMETER)) {
    parameters.set(name.toLowerCase(), quoted?.replaceAll(/\\(.)/g, "$1") ?? plain);
  }
  return decodeName(parameters.get("filename*")) || parameters.get("filename") || undefined;
}

function decodeName(value: string | undefined): string | undefined {
  const [, encoded] = value?.match(ENCODED_VALUE) ?? [];
  if (!encoded) return undefined;
  try {
    return decodeURIComponent(encoded);
  } catch {
    return undefined;
  }
}

/**
 * Reads the file that `response` brings. `onProgress` gets the part that has arrived, from 0 to 1, and is
 * not called when the size is unknown.
 */
export async function receiveFile(
  body: ReadableStream<Uint8Array<ArrayBuffer>> | null | undefined,
  headers: Headers,
  onProgress: (receivedShare: number) => void,
): Promise<Blob> {
  const size = Number(headers.get("Content-Length"));
  const chunks: Uint8Array<ArrayBuffer>[] = [];
  let received = 0;
  const reader = body?.getReader();
  let part = await reader?.read();
  while (part && !part.done) {
    chunks.push(part.value);
    received += part.value.byteLength;
    // With compression, the size is that of fewer bytes than arrive here.
    if (size > 0) onProgress(Math.min(1, received / size));
    part = await reader?.read();
  }
  return new Blob(chunks, { type: headers.get("Content-Type") ?? "" });
}

/** Lets the browser save `file`, which this tab already holds, under `name`. */
export function saveFile(file: Blob, name: string): void {
  const url = URL.createObjectURL(file);
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), SAVE_LIMIT_MS);
}
