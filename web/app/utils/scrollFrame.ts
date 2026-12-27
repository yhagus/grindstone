/**
 * Scrolls `frame` to the start of `element` when nothing of that is in sight there. Unlike
 * `scrollIntoView()`, it leaves the page around the frame where it is.
 */
export function revealInFrame(frame: Element, element: Element): void {
  const visible = frame.getBoundingClientRect();
  const { top, bottom } = element.getBoundingClientRect();
  if (bottom <= visible.top || top >= visible.bottom) frame.scrollTop += top - visible.top;
}

/** What can be at the top of a frame when its user has scrolled. */
const PLACES = "section, li, [role=group]";

/**
 * Remembers what is at the top of `frame`. Call the returned function after the content got another
 * layout, to have the same there again.
 */
export function holdPlace(frame: Element): () => void {
  const place = [...frame.querySelectorAll(PLACES)].find(
    (element) => element.getClientRects().length > 0 && measureOffset(frame, element) >= 0,
  );
  if (!place || frame.scrollTop === 0) return () => undefined;
  const offset = measureOffset(frame, place);
  return () => {
    frame.scrollTop += measureOffset(frame, place) - offset;
  };
}

/** How far `element` starts below the top of `frame`. */
function measureOffset(frame: Element, element: Element): number {
  return element.getBoundingClientRect().top - frame.getBoundingClientRect().top;
}
