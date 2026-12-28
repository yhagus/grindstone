import type { Page } from "@playwright/test";

/** What is too faint, and its contrast with what is behind it. */
interface FaintPart {
  part: string;
  contrast: number;
}

const LEAST_TEXT_CONTRAST = 4.5;
const LEAST_CONTROL_CONTRAST = 3;

/**
 * Measures what `page` shows in the first `region` that is open: its text, the borders of its
 * controls and the outline of the element that has the focus. Returns what is too faint to read.
 */
export function findFaintParts(page: Page, region = "body"): Promise<FaintPart[]> {
  return page.evaluate(
    ({ selector, leastText, leastControl }) => {
      type Color = [red: number, green: number, blue: number];
      const canvas = document.createElement("canvas").getContext("2d", {
        willReadFrequently: true,
      });
      if (!canvas) throw new Error("The browser cannot draw.");

      /** Paints `colors` over each other, because each of them can be translucent. */
      const paint = (colors: string[]): Color => {
        canvas.clearRect(0, 0, 1, 1);
        for (const color of colors) {
          canvas.fillStyle = color;
          canvas.fillRect(0, 0, 1, 1);
        }
        const [red = 0, green = 0, blue = 0] = canvas.getImageData(0, 0, 1, 1).data;
        return [red, green, blue];
      };
      const backgroundsOf = (element: Element | null): string[] =>
        element
          ? [...backgroundsOf(element.parentElement), getComputedStyle(element).backgroundColor]
          : ["white"];
      const luminance = (color: Color): number => {
        const [red = 0, green = 0, blue = 0] = color.map((channel) => {
          const value = channel / 255;
          return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
        });
        return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
      };
      const contrast = (color: string, backgrounds: string[]): number => {
        const front = luminance(paint([...backgrounds, color]));
        const back = luminance(paint(backgrounds));
        return (Math.max(front, back) + 0.05) / (Math.min(front, back) + 0.05);
      };

      const faint: { part: string; contrast: number }[] = [];
      const require = (part: string, measured: number, least: number): void => {
        if (measured < least) faint.push({ part, contrast: Number(measured.toFixed(2)) });
      };

      const root = document.querySelector(selector);
      if (!root) throw new Error(`Nothing matches ${selector}.`);

      const texts = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
      while (texts.nextNode()) {
        const element = texts.currentNode.parentElement;
        const text = texts.currentNode.textContent?.trim();
        if (!text || !element?.checkVisibility({ visibilityProperty: true })) continue;
        if (element.closest("script, style, [aria-disabled=true], :disabled")) continue;
        require(`text ${text}`, contrast(
          getComputedStyle(element).color,
          backgroundsOf(element),
        ), leastText);
      }

      for (const control of root.querySelectorAll(
        "input, select, textarea, [role=radio], [role=checkbox]",
      )) {
        // Nobody sees a hidden control, such as the file input behind a button.
        if (!control.checkVisibility({ visibilityProperty: true })) continue;
        const { borderTopColor, borderTopWidth } = getComputedStyle(control);
        const name = `border of ${control.getAttribute("name") ?? control.id}`;
        const measured = contrast(borderTopColor, backgroundsOf(control.parentElement));
        require(name, borderTopWidth === "0px" ? 1 : measured, leastControl);
      }

      const focused = document.activeElement;
      if (focused && focused !== document.body) {
        const { outlineColor, outlineStyle, outlineWidth } = getComputedStyle(focused);
        const isDrawn = outlineStyle !== "none" && Number.parseFloat(outlineWidth) >= 2;
        const measured = contrast(outlineColor, backgroundsOf(focused.parentElement));
        require(`focus of ${focused.outerHTML.slice(0, 80)}`, isDrawn ? measured : 1, leastControl);
      }
      return faint;
    },
    { selector: region, leastText: LEAST_TEXT_CONTRAST, leastControl: LEAST_CONTROL_CONTRAST },
  );
}
