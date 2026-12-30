/** The operations of the API for the publication of one resource. */
interface PublicationRequests {
  read(): Promise<PublicationState>;
  publish(): Promise<PublicationState>;
  withdraw(): Promise<PublicationState>;
  /** The latest first. */
  listHistory(): Promise<PublicationEntry[]>;
}

/** The publication of one resource, as `<PublicationPanel>` and `<PublicationBadge>` show and change it. */
export interface Publication {
  /** `undefined` until it is loaded. */
  state: ComputedRef<PublicationState | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The state stays when it gives no verdict. */
  reload(): Promise<void>;
  publish(): Promise<void>;
  withdraw(): Promise<void>;
  listHistory(): Promise<PublicationEntry[]>;
}

/**
 * The publication behind `requests`. Everybody with the same `key` shares one state. It follows the messages of the live
 * connection about pages, and each return to the tab, because no message tells that an
 * Administrator turned public sharing on or off.
 */
export function usePublication(
  workspaceId: string,
  key: string,
  requests: PublicationRequests,
): Publication {
  const { answer: state, failure, reload, show } = useSharedAnswer(key, requests.read);
  useLiveReload(workspaceId, reload, { alsoAfter: "pages", isReadOnReturn: true });

  return {
    state,
    failure,
    reload,
    async publish() {
      await show(await requests.publish());
    },
    async withdraw() {
      await show(await requests.withdraw());
    },
    listHistory: () => requests.listHistory(),
  };
}
