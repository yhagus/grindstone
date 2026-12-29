import type { PassageMark } from "~/utils/pagePassageMarks";
import type { PassageAnchor } from "~/utils/pagePassages";

/** A text that the user selected, as the discussion and the form for a work item take it. */
export interface SelectedPassage {
  anchor: PassageAnchor;
  quote: string;
}

type KnownPassage = PassageAnchor & { id: string };

/** Why a selection cannot be used now: its text is not saved yet, or no longer there. */
export class PassageProblem extends Error {
  readonly reason: "unsaved" | "gone";

  constructor(reason: "unsaved" | "gone") {
    super(`The selected text is ${reason}`);
    this.reason = reason;
  }
}

/** Where to go in the text. */
interface PassageRequest {
  id: string;
  /** Whether the focus goes there too. */
  takesFocus: boolean;
}

/** What the text of the open page and its discussion tell each other. */
export interface PagePassages {
  /** Those of the threads to mark in the text. */
  threads: ShallowRef<readonly KnownPassage[]>;
  /** The one that the address names with `?passage=`. */
  linked: ShallowRef<KnownPassage | undefined>;
  /** What the user is commenting on. */
  draft: ShallowRef<SelectedPassage | undefined>;
  /** The thread that the user is looking at. */
  activeId: Ref<string | undefined>;
  /** All of them, for the editor. */
  marks: ComputedRef<readonly PassageMark[]>;
  canComment: Ref<boolean>;
  /** Those in `marks` whose text the editor does not find. */
  lostIds: ShallowRef<ReadonlySet<string>>;
  /** Rises each time that the API may know the place of a passage better than the editor. */
  outdated: Ref<number>;
  /** Where the text goes next, as soon as it has that passage. */
  request: ShallowRef<PassageRequest | undefined>;
  /**
   * The present anchor of `draft`, once the API has its text. It throws a `PassageProblem` otherwise. `undefined`
   * while no text is open.
   */
  takeDraft: ShallowRef<(() => Promise<PassageAnchor>) | undefined>;
  /** Starts a comment about the passage, or lets the one that is being written be about it. */
  discuss(passage: SelectedPassage): void;
  /** Leads from the text to a thread. */
  openThread(id: string): void;
}

/** The ID that the passage of `draft` has among the marks. */
export const DRAFT_PASSAGE = "draft";

const PASSAGES: InjectionKey<PagePassages> = Symbol("page passages");

/**
 * Connects the text of the open page and its discussion, which are both below the calling component. `showForm` and
 * `openThread` do in the discussion what the user asks for in the text.
 */
export function providePagePassages({
  showForm,
  openThread,
}: {
  showForm: () => void;
  openThread: (id: string) => void;
}): PagePassages {
  const threads: PagePassages["threads"] = shallowRef([]);
  const linked: PagePassages["linked"] = shallowRef();
  const draft: PagePassages["draft"] = shallowRef();
  const activeId = ref<string>();

  const marks = computed((): PassageMark[] => [
    ...(linked.value ? [{ ...linked.value, kind: "link" as const, isActive: true }] : []),
    ...threads.value.map((passage) => ({
      ...passage,
      kind: "thread" as const,
      isActive: passage.id === activeId.value,
    })),
    ...(draft.value
      ? [{ ...draft.value.anchor, id: DRAFT_PASSAGE, kind: "draft" as const, isActive: true }]
      : []),
  ]);

  const passages: PagePassages = {
    threads,
    linked,
    draft,
    activeId,
    marks,
    canComment: ref(false),
    lostIds: shallowRef<ReadonlySet<string>>(new Set()),
    outdated: ref(0),
    request: shallowRef(),
    takeDraft: shallowRef(),
    discuss(passage) {
      draft.value = passage;
      showForm();
    },
    openThread,
  };
  provide(PASSAGES, passages);
  return passages;
}

export function usePagePassages(): PagePassages {
  const passages = inject(PASSAGES);
  if (!passages) throw new Error("There is no open page around this component");
  return passages;
}
