/** What a menu opens beside: an element, or a point such as that of a right click. */
export type MenuAnchor = Element | { getBoundingClientRect(): DOMRect };

/**
 * Where the menu opens that `event` asks for on `element`. A keyboard asks for it too, and not every
 * browser then reports a point on the element.
 */
export function findMenuAnchor({ clientX, clientY }: MouseEvent, element: Element): MenuAnchor {
  const { left, right, top, bottom } = element.getBoundingClientRect();
  const isInside = clientX >= left && clientX <= right && clientY >= top && clientY <= bottom;
  if (!isInside) return element;
  return { getBoundingClientRect: () => new DOMRect(clientX, clientY, 0, 0) };
}
