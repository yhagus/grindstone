/** Suggested workspace colors. Custom hex values remain valid. */
export const STATUS_COLORS = {
  grey: "#646464",
  red: "#c62a2f",
  orange: "#ed5f00",
  yellow: "#ffc53d",
  green: "#299764",
  pink: "#cb1d63",
  brown: "#a18072",
  teal: "#067a6f",
  mint: "#00b499",
  azure: "#0880ea",
  blue: "#3451b2",
  purple: "#5a43d6",
  violet: "#9c2bad",
  closed: "#18794e",
} as const;

export const FIRST_COLOR = STATUS_COLORS.grey;

const COLOR = /^#[0-9a-f]{6}$/;

/** Whether the API takes `text` as a color: red, green and blue in small hexadecimal digits. */
export function isColor(text: string): boolean {
  return COLOR.test(text);
}

/** Relative luminance of an sRGB workspace color. */
export function colorLuminance(color: string): number {
  const rgb = Number.parseInt(color.slice(1), 16);
  function linear(shift: number) {
    const channel = ((rgb >> shift) & 255) / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  }
  return 0.2126 * linear(16) + 0.7152 * linear(8) + 0.0722 * linear(0);
}

/** The color for text on a fill that users chose. White only where it reaches 4.5:1. */
export function findInk(fill: string): string {
  const luminance = colorLuminance(fill);
  if (luminance <= 1.05 / 4.5 - 0.05) return "#fff";
  return luminance >= 0.25 ? "#202020" : "#000";
}
