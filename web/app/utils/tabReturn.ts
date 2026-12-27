/**
 * Calls `listener` once each time the user comes back to this tab, from another tab, window or
 * application. The browser can report one return twice: the page is visible again, and has the focus.
 * Returns a function that ends this.
 */
export function onTabReturn(listener: () => void): () => void {
  let isAway = document.visibilityState === "hidden";

  function handleLeave(): void {
    isAway = true;
  }

  function handleReturn(): void {
    if (!isAway || document.visibilityState === "hidden") return;
    isAway = false;
    listener();
  }

  function handleVisibilityChange(): void {
    if (document.visibilityState === "hidden") handleLeave();
    else handleReturn();
  }

  window.addEventListener("blur", handleLeave);
  window.addEventListener("focus", handleReturn);
  document.addEventListener("visibilitychange", handleVisibilityChange);

  return () => {
    window.removeEventListener("blur", handleLeave);
    window.removeEventListener("focus", handleReturn);
    document.removeEventListener("visibilitychange", handleVisibilityChange);
  };
}
