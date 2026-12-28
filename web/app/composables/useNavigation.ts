import { dashboardMessages } from "~/messages/dashboards";

interface Navigation {
  /** What the user can open from here, by section. Empty while the workspace is not known yet. */
  sections: ComputedRef<NavigationSection[]>;
  /** What the user can open outside the open workspace. Empty when none is open. */
  outerSections: ComputedRef<NavigationSection[]>;
  /** What the user can create, wherever they are in the dashboard. */
  creations: ComputedRef<NavigationLink[]>;
  /**
   * The way from the start of the dashboard or workspace to the open screen. For a screen below a
   * destination, the page adds the last steps with `announceBreadcrumbs()`.
   */
  breadcrumbs: ComputedRef<Breadcrumb[]>;
  /** The section of the open screen. */
  currentSectionId: ComputedRef<string | undefined>;
}

/**
 * The navigation of the dashboard of `identity`, from the registries `ADMINISTRATION_SECTIONS`,
 * `STAFF_SECTIONS`, `WORKSPACE_SECTIONS`, `STAFF_CREATIONS` and `WORKSPACE_CREATIONS`. The frame of the
 * dashboard loads the profile that decides what is visible.
 */
export function useNavigation(identity: DashboardIdentity): Navigation {
  const route = useRoute();
  const { locale } = useLocale();
  const messages = useMessages(dashboardMessages);
  const profile = useLoadedProfile();
  const workspace = useOpenWorkspace();
  const isOpeningWorkspace = useIsOpeningWorkspace();
  const { can } = useWorkspacePermissions(workspace);
  const { tree } = useWorkspaceTree();
  const { counts: inboxCounts } = useInboxCounts();

  const registry = computed<DestinationSection[]>(() => {
    if (identity === "administrator") return ADMINISTRATION_SECTIONS;
    if (workspace.value) return WORKSPACE_SECTIONS;
    return isOpeningWorkspace.value ? [] : STAFF_SECTIONS;
  });

  function isVisible({ visibleTo, visibleAnywhereTo }: Destination): boolean {
    if (!visibleTo) return true;
    if (visibleAnywhereTo && tree.value && holdsSomewhere(tree.value, visibleAnywhereTo))
      return true;
    if (typeof visibleTo !== "string") return visibleTo.some(can);
    return profile.value?.permissions.includes(visibleTo) ?? false;
  }

  function toPath({ path }: Destination): string {
    return workspace.value ? `/${workspace.value.slug}${path}` : path;
  }

  /** The destinations that the user can open, in their language. */
  function toLinks(
    destinations: Destination[],
    pathOf: (destination: Destination) => string,
  ): NavigationLink[] {
    return destinations.filter(isVisible).map((destination) => ({
      id: destination.id,
      path: pathOf(destination),
      label: destination.label[locale.value],
      icon: destination.icon,
      isFrequent: destination.isFrequent,
      unreadCount: destination.id === INBOX_DESTINATION ? inboxCounts.value?.unread : undefined,
    }));
  }

  /** The part of a registry that the user can open. */
  function toSections(
    sectionsOfRegistry: DestinationSection[],
    pathOf: (destination: Destination) => string,
  ): NavigationSection[] {
    return sectionsOfRegistry
      .map(({ id, title, destinations }) => ({
        id,
        title: title?.[locale.value],
        links: toLinks(destinations, pathOf),
      }))
      .filter(({ links }) => links.length > 0);
  }

  const sections = computed(() => toSections(registry.value, toPath));
  const outerSections = computed(() =>
    workspace.value ? toSections(STAFF_SECTIONS, ({ path }) => path) : [],
  );

  const creations = computed(() => {
    if (identity !== "staff") return [];
    const inWorkspace = workspace.value ? toLinks(WORKSPACE_CREATIONS, toPath) : [];
    return [...inWorkspace, ...toLinks(STAFF_CREATIONS, ({ path }) => path)];
  });

  const currentPath = computed(() => route.path.replace(/(?<=.)\/$/, ""));
  const start = computed<Breadcrumb>(() =>
    workspace.value
      ? { label: workspace.value.name, path: `/${workspace.value.slug}` }
      : { label: messages.value[identity].title, path: HOME_PATHS[identity] },
  );

  /** Whether the open screen is the destination, or one below it such as a single role. */
  function isAt(destination: Destination): boolean {
    const path = toPath(destination);
    if (path === currentPath.value) return true;
    return path !== start.value.path && currentPath.value.startsWith(`${path}/`);
  }

  // Also a screen that the user may not see: it then says so itself.
  const currentSection = computed(() =>
    registry.value.find(({ destinations }) => destinations.some(isAt)),
  );

  /** The way to the destination that the open screen is, or that it is below. */
  const wayToDestination = computed<Breadcrumb[]>(() => {
    const section = currentSection.value;
    const destination = section?.destinations.find(isAt);
    if (!section || !destination || currentPath.value === start.value.path) return [start.value];

    const title = section.title ? [{ label: section.title[locale.value] }] : [];
    const screen = { label: destination.label[locale.value], path: toPath(destination) };
    return [start.value, ...title, screen];
  });
  const announcedBreadcrumbs = useAnnouncedBreadcrumbs();
  const breadcrumbs = computed(() =>
    registry.value.length > 0 ? [...wayToDestination.value, ...announcedBreadcrumbs.value] : [],
  );

  return {
    sections,
    outerSections,
    creations,
    breadcrumbs,
    currentSectionId: computed(() => currentSection.value?.id),
  };
}
