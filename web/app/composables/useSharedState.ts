interface SharedHolder<State> {
  state: State;
  userCount: number;
}

/**
 * State that everyone who calls this with the same `key` shares, for what is loaded piece by piece. It is gone
 * with the last of them, so that nobody finds outdated answers later. For one answer of the API, take
 * `useSharedAnswer()`.
 */
export function useSharedState<State extends object>(key: string, create: () => State): State {
  const shared = useState<SharedHolder<State> | undefined>(key, () => undefined);
  const holder = shared.value ?? markRaw({ state: create(), userCount: 0 });
  shared.value = holder;
  holder.userCount += 1;
  onScopeDispose(() => {
    holder.userCount -= 1;
    if (holder.userCount === 0 && shared.value === holder) shared.value = undefined;
  });
  return holder.state;
}
