import type { components } from "../generated/api";
import type { Locale } from "./locale";

/** The complete files of a work item, and what the user may add to them. */
export type Attachments = components["schemas"]["v1Attachments"];
export type Attachment = components["schemas"]["v1AttachmentView"];
/** What the next file has to respect. */
export type AttachmentLimits = components["schemas"]["AttachmentsLimits"];

/** Why a file cannot be attached, as far as this is known without asking the API. */
export type FileRefusal =
  | { kind: "type" | "empty" | "name" }
  /** `limit` is the number of bytes that the file exceeds, as it was then. */
  | { kind: "size" | "room"; limit: number };
export type FileCheck = { contentType: string } | { refusal: FileRefusal };

/** The most characters that the API takes as the name of a file. */
const LONGEST_NAME = 255;

/** The extensions of the types that an installation usually allows. People know a type by the first one. */
const FILE_EXTENSIONS: Partial<Record<string, readonly [string, ...string[]]>> = {
  "image/png": ["png"],
  "image/jpeg": ["jpg", "jpeg"],
  "image/gif": ["gif"],
  "image/webp": ["webp"],
  "image/avif": ["avif"],
  "application/pdf": ["pdf"],
  "text/plain": ["txt"],
  "text/csv": ["csv"],
  "text/markdown": ["md", "markdown"],
  "application/json": ["json"],
  "application/zip": ["zip"],
  "application/msword": ["doc"],
  "application/vnd.ms-excel": ["xls"],
  "application/vnd.ms-powerpoint": ["ppt"],
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document": ["docx"],
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": ["xlsx"],
  "application/vnd.openxmlformats-officedocument.presentationml.presentation": ["pptx"],
  "application/vnd.oasis.opendocument.text": ["odt"],
  "application/vnd.oasis.opendocument.spreadsheet": ["ods"],
  "application/vnd.oasis.opendocument.presentation": ["odp"],
  "video/mp4": ["mp4"],
  "video/webm": ["webm"],
};

/** Checks a file before any request. `availableBytes` of `limits` leaves out what is on its way. */
export function checkFile(file: File, limits: AttachmentLimits): FileCheck {
  const contentType = findContentType(file, limits.allowedTypes);
  if (!contentType) return { refusal: { kind: "type" } };
  if (file.size === 0) return { refusal: { kind: "empty" } };
  if (file.size > limits.maxFileBytes)
    return { refusal: { kind: "size", limit: limits.maxFileBytes } };
  if (file.size > limits.availableBytes)
    return { refusal: { kind: "room", limit: limits.availableBytes } };
  // The API counts characters, not UTF-16 units.
  if ([...file.name].length > LONGEST_NAME) return { refusal: { kind: "name" } };
  return { contentType };
}

/**
 * The allowed type of the file. Some browsers know none for an extension such as .md, and some systems
 * have another name for the type of .zip, so the extension decides then.
 */
function findContentType(
  { name, type }: File,
  allowedTypes: readonly string[],
): string | undefined {
  if (allowedTypes.includes(type)) return type;
  const extension = name.includes(".") ? name.split(".").at(-1)?.toLowerCase() : undefined;
  if (!extension) return undefined;
  return allowedTypes.find((allowed) => FILE_EXTENSIONS[allowed]?.includes(extension));
}

/** The types as people know them, such as "PDF". One without a known extension keeps its technical name. */
export function nameFileTypes(types: readonly string[]): string {
  return types.map((type) => FILE_EXTENSIONS[type]?.[0].toUpperCase() ?? type).join(", ");
}

/** What the dialog of the browser offers first: `types`, and their extensions for systems that lack a type. */
export function toAcceptedFiles(types: readonly string[]): string {
  const extensions = types.flatMap((type) => FILE_EXTENSIONS[type] ?? []);
  return [...types, ...extensions.map((extension) => `.${extension}`)].join(",");
}

const BYTES_PER_UNIT = 1024;
const SIZE_UNITS = ["byte", "kilobyte", "megabyte", "gigabyte", "terabyte"] as const;

/** Writes a number of bytes, such as "1.5 MB". It rounds down, so that no limit looks larger than it is. */
export function formatBytes(bytes: number, locale: Locale): string {
  let size = bytes;
  let unitIndex = 0;
  while (size >= BYTES_PER_UNIT && unitIndex < SIZE_UNITS.length - 1) {
    size /= BYTES_PER_UNIT;
    unitIndex += 1;
  }
  return new Intl.NumberFormat(locale, {
    style: "unit",
    unit: SIZE_UNITS[unitIndex],
    unitDisplay: unitIndex === 0 ? "long" : "short",
    maximumFractionDigits: 1,
    roundingMode: "floor",
  }).format(size);
}
