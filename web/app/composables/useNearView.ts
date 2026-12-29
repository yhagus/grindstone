import { useIntersectionObserver } from "@vueuse/core";

/** Turns true once `target` is on the screen or close to it, and stays so. For what is costly to load. */
export function useNearView(target: Readonly<Ref<HTMLElement | null>>): Readonly<Ref<boolean>> {
  const isNear = ref(false);
  const { stop } = useIntersectionObserver(
    target,
    (entries) => {
      if (!entries.some(({ isIntersecting }) => isIntersecting)) return;
      isNear.value = true;
      stop();
    },
    { rootMargin: "400px" },
  );
  return isNear;
}
