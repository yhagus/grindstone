import type { Locale } from "./locale";

/** The server counts a megabyte as 1024 × 1024 bytes in its settings too. */
const BYTES_PER_KILOBYTE = 1024;
const LARGER_UNITS = ["KB", "MB", "GB", "TB"] as const;

/** A size in the largest unit that fits, such as "1.5 GB", or "1,5 GB" in Indonesian. */
export function formatBytes(bytes: number, locale: Locale): string {
  if (bytes < BYTES_PER_KILOBYTE) {
    return bytes.toLocaleString(locale, { style: "unit", unit: "byte", unitDisplay: "long" });
  }

  let amount = bytes;
  let unit: string = "";
  for (const larger of LARGER_UNITS) {
    // What rounds to 1024 of a unit is one of the next.
    if (roundToTenth(amount) < BYTES_PER_KILOBYTE) break;
    amount /= BYTES_PER_KILOBYTE;
    unit = larger;
  }
  return `${roundToTenth(amount).toLocaleString(locale)} ${unit}`;
}

function roundToTenth(amount: number): number {
  return Math.round(amount * 10) / 10;
}
