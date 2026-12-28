/** The browser reports a click right after the end of a drag. */
const CLICK_WAIT_MS = 100;

/** Call this at the end of a drag, so that the click which follows opens nothing. */
export function ignoreNextClick(): void {
  const wait = new AbortController();
  window.addEventListener(
    "click",
    (event) => {
      event.preventDefault();
      event.stopPropagation();
    },
    { capture: true, once: true, signal: wait.signal },
  );
  setTimeout(() => wait.abort(), CLICK_WAIT_MS);
}
