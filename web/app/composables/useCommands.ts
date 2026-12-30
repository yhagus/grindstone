import {
  AlarmClock,
  AppWindow,
  ArrowDown,
  ArrowLeftRight,
  ArrowUp,
  Building2,
  CornerDownLeft,
  FilePlus,
  Keyboard,
  LogOut,
  NotebookPen,
  PanelLeft,
  Settings2,
  SlidersHorizontal,
  SquarePen,
  SunMoon,
  X,
} from "@lucide/vue";

import type { components } from "~/generated/api";
import { commandMessages } from "~/messages/commands";
import { dashboardMessages } from "~/messages/dashboards";
import { navigationMessages } from "~/messages/navigation";
import { pageMessages } from "~/messages/pages";
import { preferenceMessages } from "~/messages/preferences";
import { reminderMessages } from "~/messages/reminders";
import { treeMessages } from "~/messages/tree";
import { workItemCreationMessages } from "~/messages/workItemCreation";
import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemView";

type Workspace = components["schemas"]["v1WorkspaceView"];

/** The most that the API puts into one answer. */
const WORKSPACES_PER_PAGE = 100;

interface Commands {
  /** What the user can run at the moment, by group. */
  groups: ComputedRef<CommandGroup[]>;
  /** Finds a command as it is now, or `undefined` when the user cannot run it any more. */
  findCommand(id: string): Command | undefined;
  /** Asks the API what the user may open now. Without an answer, everything stays as it is. */
  checkAccess(): Promise<void>;
  /** Loads the workspaces to switch to. */
  loadWorkspaces(): Promise<void>;
  /** Drops them, together with an answer that is still on its way. */
  forgetWorkspaces(): void;
  workspacesStatus: ComputedRef<"loading" | "failed" | "ready">;
}

/**
 * Every command of the dashboard of `identity`. To add one, put an entry into `actions`. A screen in the
 * registries of the navigation is a command without one.
 */
export function useCommands(identity: DashboardIdentity): Commands {
  const { $api, $session } = useNuxtApp();
  const { locale } = useLocale();
  const messages = useMessages(commandMessages);
  const dashboards = useMessages(dashboardMessages);
  const navigation = useMessages(navigationMessages);
  const preferenceTexts = useMessages(preferenceMessages);

  const openWorkspace = useOpenWorkspace();
  const { sections, outerSections } = useNavigation(identity);
  const { toggleSidebar, isPersonal } = useSidebar(identity);
  const { preferences, setPreferences } = usePreferences();
  const { selectIdentity } = useIdentitySelection();
  const { refresh: refreshProfile } = useProfile();
  const { signOut } = useSignOut();
  const { showDialog } = useFrameDialogs();
  const hasSidebar = useHasSidebar();
  const treeTexts = useMessages(treeMessages);
  const pageTexts = useMessages(pageMessages);
  const { tree, reload: reloadTree } = useWorkspaceTree();
  const { links: treeLinks } = useTreeLinks();
  const { nameEntry } = useTreeNames();
  const openEntry = useOpenTreeEntry();
  const { listActions } = useTreeActions();
  const workItemTexts = useMessages(workItemViewMessages);
  const workItems = useWorkItemNavigation();
  const itemTexts = useMessages(workItemMessages);
  const creationTexts = useMessages(workItemCreationMessages);
  const { canCreate, openCreation } = useWorkItemCreation();
  const { canCreatePage, openPageCreation } = usePageCreation();
  const reminderTexts = useMessages(reminderMessages);
  const { openReminder } = useReminderForm();

  const {
    data: workspaces,
    error: workspacesError,
    refresh: loadWorkspaces,
    clear: forgetWorkspaces,
  } = useAsyncData(
    "command-workspaces",
    async (): Promise<Workspace[]> => {
      const known = workspaces.value;
      try {
        return await listWorkspaces();
      } catch (failure) {
        if (known && !isVerdict(failure)) return known;
        throw failure;
      }
    },
    { immediate: false },
  );

  async function listWorkspaces(): Promise<Workspace[]> {
    const found: Workspace[] = [];
    let total = 0;
    let page = 1;
    do {
      const query = { page, limit: WORKSPACES_PER_PAGE };
      const answer = await unwrap($api.GET("/api/v1/workspaces", { params: { query } }));
      if (answer.items.length === 0) break;
      found.push(...answer.items);
      total = answer.total;
      page++;
    } while (found.length < total);
    return found;
  }

  /** What each scope is about at the moment. */
  const scopes = computed<Record<CommandScope, unknown>>(() => ({
    identity: $session.activeIdentity.value === identity,
    workspace: openWorkspace.value,
    selection: workItems.value?.selectedId,
  }));

  const destinations = computed<Command[]>(() =>
    [...sections.value, ...outerSections.value].flatMap(({ title, links }) =>
      links.map(({ id, label, icon, path }) => ({
        id: `go-to:${id}`,
        label,
        icon,
        hint: title,
        scope: "identity",
        run: () => navigateTo(path),
      })),
    ),
  );

  const themes = computed<Command[]>(() => {
    const { name, options } = preferenceTexts.value.theme;
    return PREFERENCE_CHOICES.theme.map((theme) => ({
      id: `theme:${theme}`,
      label: `${name}: ${options[theme]}`,
      icon: SunMoon,
      isCurrent: preferences.value.theme === theme,
      run: () => setPreferences({ theme }),
    }));
  });

  const identitySwitches = computed<Command[]>(() =>
    $session.availableIdentities.value
      .filter((other) => other !== identity)
      .map((other) => ({
        id: `switch-to:${other}`,
        label: dashboards.value[other].switchTo,
        icon: ArrowLeftRight,
        scope: "identity",
        run: () => selectIdentity(other),
      })),
  );

  const actions = computed<Command[]>(() => [
    {
      id: "create-work-item",
      label: itemTexts.value.create.title,
      icon: SquarePen,
      scope: "workspace",
      isAvailable: canCreate.value,
      singleKey: "c",
      run: () => openCreation(),
    },
    {
      id: "create-page",
      label: pageTexts.value.create.title,
      icon: FilePlus,
      scope: "workspace",
      isAvailable: canCreatePage.value,
      run: openPageCreation,
    },
    {
      id: "work-item-drafts",
      label: creationTexts.value.drafts.show,
      icon: NotebookPen,
      scope: "workspace",
      run: () => navigateTo(toDraftsPath(openWorkspace.value?.slug ?? "")),
    },
    {
      id: "set-reminder",
      label: reminderTexts.value.set,
      icon: AlarmClock,
      scope: "workspace",
      run: () => openReminder(),
    },
    {
      id: "toggle-sidebar",
      label: messages.value.toggleSidebar,
      icon: PanelLeft,
      isAvailable: hasSidebar.value,
      modifiedKey: "b",
      run: toggleSidebar,
    },
    {
      id: "customize-sidebar",
      label: navigation.value.customize.title,
      icon: SlidersHorizontal,
      scope: "workspace",
      isAvailable: isPersonal.value,
      run: () => showDialog("sidebar"),
    },
    ...themes.value,
    {
      id: "preferences",
      label: preferenceTexts.value.title,
      icon: Settings2,
      run: () => showDialog("preferences"),
    },
    {
      id: "shortcuts",
      label: messages.value.shortcuts.title,
      icon: Keyboard,
      singleKey: "?",
      run: () => showDialog("shortcuts"),
    },
    ...identitySwitches.value,
    { id: "sign-out", label: dashboards.value.signOut, icon: LogOut, run: signOut },
  ]);

  /** What the user can do with the project, folder, list or page that is open. */
  const entryActions = computed<Command[]>(() => {
    const entry = openEntry.value;
    if (!entry) return [];
    return listActions(entry).map(({ id, label, icon, run }) => ({
      id: `entry:${entry.id}:${id}`,
      label,
      icon,
      scope: "workspace",
      run,
    }));
  });

  /** What the user can do in the list of work items on the open page. They only change what is shown. */
  const workItemActions = computed<Command[]>(() => {
    const { next, previous, open, close, presentation, present } = workItems.value ?? {};
    const texts = workItemTexts.value;
    const keyed: Command[] = [
      {
        id: "work-item:next",
        label: texts.next,
        icon: ArrowDown,
        isAvailable: next !== undefined,
        singleKey: "j",
        run: () => next?.(),
      },
      {
        id: "work-item:previous",
        label: texts.previous,
        icon: ArrowUp,
        isAvailable: previous !== undefined,
        singleKey: "k",
        run: () => previous?.(),
      },
      {
        id: "work-item:open",
        label: texts.open,
        icon: CornerDownLeft,
        isAvailable: open !== undefined,
        singleKey: "enter",
        run: () => open?.(),
      },
      {
        id: "work-item:close",
        label: texts.close,
        icon: X,
        isAvailable: close !== undefined,
        singleKey: "escape",
        hasFixedKey: true,
        run: () => close?.(),
      },
    ];
    const presentations: Command[] = WORK_ITEM_PRESENTATIONS.map((choice) => ({
      id: `work-item:show-as:${choice}`,
      label: texts.showAs[choice],
      icon: AppWindow,
      isAvailable: present !== undefined,
      isCurrent: presentation === choice,
      run: () => present?.(choice),
    }));
    return [...keyed, ...presentations];
  });

  const treeEntries = computed<Command[]>(() =>
    treeLinks.value.map(({ id, label, icon, path, detail }) => ({
      id: `open:${id}`,
      label,
      icon,
      hint: detail,
      scope: "workspace",
      run: () => navigateTo(path),
    })),
  );

  /** The intake of each project, which is no place in the tree itself. */
  const intakes = computed<Command[]>(() => {
    const { label, icon } = PROJECT_FEATURES.intake;
    const slug = openWorkspace.value?.slug ?? "";
    return (tree.value?.projects ?? [])
      .filter((project) => isShownProject(project, openEntry.value?.projectId))
      .filter(({ id }) => tree.value?.featuresOf(id).some(({ key }) => key === "intake"))
      .map((project) => ({
        id: `intake:${project.id}`,
        label: label[locale.value],
        icon,
        hint: nameEntry(project),
        scope: "workspace",
        run: () => navigateTo(toIntakePath(slug, project)),
      }));
  });

  const workspaceSwitches = computed<Command[]>(() =>
    (workspaces.value ?? []).map(({ id, name, slug }) => ({
      id: `workspace:${id}`,
      label: messages.value.switchTo(name),
      icon: Building2,
      scope: "identity",
      isCurrent: id === openWorkspace.value?.id,
      run: () => navigateTo(`/${slug}`),
    })),
  );

  /** Turned off, single keys neither work nor appear anywhere. */
  function applyPreferences(command: Command): Command {
    return preferences.value.singleKeyShortcuts || command.hasFixedKey
      ? command
      : { ...command, singleKey: undefined };
  }

  function isOffered({ scope, isAvailable = true }: Command): boolean {
    return isAvailable && (!scope || Boolean(scopes.value[scope]));
  }

  const groups = computed<CommandGroup[]>(() => {
    const entryTitle = openEntry.value ? nameEntry(openEntry.value) : "";
    const { goTo, actions: actionsTitle, workspaces: workspacesTitle } = messages.value.groups;
    return [
      { id: "go-to", title: goTo, commands: destinations.value },
      {
        id: "tree",
        title: treeTexts.value.navigation.title,
        isSearchOnly: true,
        commands: [...treeEntries.value, ...intakes.value],
      },
      { id: "entry", title: entryTitle, commands: entryActions.value },
      { id: "work-items", title: workItemTexts.value.title, commands: workItemActions.value },
      { id: "actions", title: actionsTitle, commands: actions.value },
      { id: "workspaces", title: workspacesTitle, commands: workspaceSwitches.value },
    ]
      .map((group) => ({
        ...group,
        commands: group.commands.filter(isOffered).map(applyPreferences),
      }))
      .filter(({ commands }) => commands.length > 0);
  });

  return {
    groups,
    findCommand: (id) =>
      groups.value.flatMap(({ commands }) => commands).find((command) => command.id === id),
    async checkAccess() {
      await Promise.all([
        $session.check(),
        refreshProfile(),
        reloadOpenWorkspace(),
        openWorkspace.value && reloadTree(),
        workspaces.value && loadWorkspaces(),
      ]);
      // The page hands its workspace to the frame a moment after the answer.
      await nextTick();
    },
    async loadWorkspaces() {
      if (identity === "staff") await loadWorkspaces();
    },
    forgetWorkspaces,
    workspacesStatus: computed(() => {
      if (identity !== "staff" || workspaces.value) return "ready";
      return workspacesError.value ? "failed" : "loading";
    }),
  };
}
