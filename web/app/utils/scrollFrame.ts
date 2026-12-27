/**
 * Scrolls `frame` to the start of `element` when nothing of that is in sight there. Unlike
 * `scrollIntoView()`, it leaves the page around the frame where it is.
 */
export function revealInFrame(frame: Element, element: Element): void {
  const visible = frame.getBoundingClientRect();
  const { top, bottom } = element.getBoundingClientRect();
  if (bottom <= visible.top || top >= visible.bottom) frame.scrollTop += top - visible.top;
}
