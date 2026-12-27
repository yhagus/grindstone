/** The color of something new until the user chooses one. */
export const FIRST_COLOR = "#8b8d98";

const COLOR = /^#[0-9a-f]{6}$/;

/** Whether the API takes `text` as a color: red, green and blue in small hexadecimal digits. */
export function isColor(text: string): boolean {
  return COLOR.test(text);
}
