/**
 * Calls `listener` once each time the user comes back to this tab, from another tab, window or
 * application. The browser can report one return twice: the page is visible again, and has the focus.
 */
export function onTabReturn(listener: () => void): void {
  let isAway = document.visibilityState === "hidden";

  function handleReturn(): void {
    if (!isAway || document.visibilityState === "hidden") return;
    isAway = false;
    listener();
  }

  window.addEventListener("blur", () => {
    isAway = true;
  });
  window.addEventListener("focus", handleReturn);
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") isAway = true;
    else handleReturn();
  });
}
