/** Opens the section, and ends once its content can take the focus. */
type RevealSection = () => Promise<void>;

const REVEAL_SECTION: InjectionKey<RevealSection> = Symbol("reveal section");

/** Lets everything below the calling section open it. */
export function provideSectionReveal(reveal: RevealSection): void {
  provide(REVEAL_SECTION, reveal);
}

/** Opens the section around the calling component. Does nothing outside any section. */
export function useSectionReveal(): RevealSection {
  return inject(REVEAL_SECTION, () => Promise.resolve(), false);
}
