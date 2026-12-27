import { treeMessages } from "~/messages/tree";

interface TreeMenuControl {
  isMenuOpen: Ref<boolean>;
  /** What the menu is about and where it opens. It stays while the menu closes. */
  menu: Readonly<Ref<{ entryId: string; kind: TreeMenuKind; anchor: MenuAnchor } | undefined>>;
  menuLabel: ComputedRef<string>;
  menuActions: ComputedRef<TreeAction[]>;
  openMenu(entryId: string, kind: TreeMenuKind, anchor: MenuAnchor): void;
  /** For a button, which also closes the menu that it opened. */
  toggleMenu(entryId: string, kind: TreeMenuKind, button: Element): void;
}

/** The one menu that all rows of a tree share, for `<TreeMenu>`. */
export function useTreeMenu(listActions: (entry: TreeEntry) => TreeAction[]): TreeMenuControl {
  const messages = useMessages(treeMessages);
  const { tree } = useWorkspaceTree();
  const { nameEntry } = useTreeNames();

  const isMenuOpen = ref(false);
  const menu = shallowRef<{ entryId: string; kind: TreeMenuKind; anchor: MenuAnchor }>();
  const entry = computed(() => menu.value && tree.value?.find(menu.value.entryId));

  const menuActions = computed(() => {
    const actions = entry.value ? listActions(entry.value) : [];
    if (menu.value?.kind === "all") return actions;
    return actions.filter(({ group }) => group === "create");
  });

  watch(menuActions, (actions) => {
    // The entry is gone, or the user may do nothing with it any more.
    if (actions.length === 0) isMenuOpen.value = false;
  });

  function openMenu(entryId: string, kind: TreeMenuKind, anchor: MenuAnchor): void {
    menu.value = { entryId, kind, anchor };
    isMenuOpen.value = true;
  }

  return {
    isMenuOpen,
    menu,
    menuLabel: computed(() =>
      entry.value ? messages.value.actions.more(nameEntry(entry.value)) : "",
    ),
    menuActions,
    openMenu,
    toggleMenu(entryId, kind, button) {
      const isShown =
        isMenuOpen.value && menu.value?.entryId === entryId && menu.value.kind === kind;
      if (isShown) isMenuOpen.value = false;
      else openMenu(entryId, kind, button);
    },
  };
}
