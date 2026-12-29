/** How many rows a long table shows at first, and with each request for more. */
const ROWS_AT_ONCE = 50;

interface ShownRows<Row> {
  shown: ComputedRef<Row[]>;
  /** How many the next request for more adds. 0 when all are shown. */
  nextCount: ComputedRef<number>;
  /** For a button that goes with the last rows. The focus then moves to `frame`. */
  showMore(): Promise<void>;
}

/** The first rows of a table that is loaded as a whole, and more on request. */
export function useShownRows<Row>(
  readRows: () => readonly Row[],
  frame: Readonly<ShallowRef<HTMLElement | null>>,
): ShownRows<Row> {
  const most = ref(ROWS_AT_ONCE);
  return {
    shown: computed(() => readRows().slice(0, most.value)),
    nextCount: computed(() => Math.min(ROWS_AT_ONCE, Math.max(0, readRows().length - most.value))),
    async showMore() {
      most.value += ROWS_AT_ONCE;
      await nextTick();
      if (document.activeElement === document.body) frame.value?.focus({ preventScroll: true });
    },
  };
}
