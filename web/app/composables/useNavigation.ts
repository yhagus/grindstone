import { dashboardMessages } from "~/messages/dashboards";

interface Navigation {
  /** What the user can open from here, by section. Empty while the workspace is not known yet. */
  sections: ComputedRef<NavigationSection[]>;
  /** What the user can open outside the open workspace. Empty when none is open. */
  outerSections: ComputedRef<NavigationSection[]>;
  /** What the user can create, wherever they are in the dashboard. */
  creations: ComputedRef<NavigationLink[]>;
  /** The way from the start of the dashboard or workspace to the open screen. */
  breadcrumbs: ComputedRef<Breadcrumb[]>;
  /** The section of the open screen. */
  currentSectionId: ComputedRef<string | undefined>;
}

/**
 * The navigation of the dashboard of `identity`, from the registries `ADMINISTRATION_SECTIONS`,
 * `STAFF_SECTIONS`, `WORKSPACE_SECTIONS` and `STAFF_CREATIONS`. The frame of the dashboard loads the profile that decides
 * what is visible.
 */
export function useNavigation(identity: DashboardIdentity): Navigation {
  const route = useRoute();
  const { locale } = useLocale();
  const messages = useMessages(dashboardMessages);
  const profile = useLoadedProfile();
  const workspace = useOpenWorkspace();
  const isOpeningWorkspace = useIsOpeningWorkspace();

  const registry = computed<DestinationSection[]>(() => {
    if (identity === "administrator") return ADMINISTRATION_SECTIONS;
    if (workspace.value) return WORKSPACE_SECTIONS;
    return isOpeningWorkspace.value ? [] : STAFF_SECTIONS;
  });

  function isVisible({ visibleTo }: Destination): boolean {
    if (!visibleTo) return true;
    if (!profile.value) return false;
    if (visibleTo === "workspace-owner") return profile.value.id === workspace.value?.ownerId;
    return profile.value.permissions.includes(visibleTo);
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

  const creations = computed(() =>
    identity === "staff" ? toLinks(STAFF_CREATIONS, ({ path }) => path) : [],
  );

  const currentPath = computed(() => route.path.replace(/(?<=.)\/$/, ""));
  // Also a screen that the user may not see: it then says so itself.
  const currentSection = computed(() =>
    registry.value.find(({ destinations }) =>
      destinations.some((destination) => toPath(destination) === currentPath.value),
    ),
  );

  const start = computed<Breadcrumb>(() =>
    workspace.value
      ? { label: workspace.value.name, path: `/${workspace.value.slug}` }
      : { label: messages.value[identity].title, path: HOME_PATHS[identity] },
  );

  const breadcrumbs = computed<Breadcrumb[]>(() => {
    if (registry.value.length === 0) return [];
    const section = currentSection.value;
    const destination = section?.destinations.find((each) => toPath(each) === currentPath.value);
    if (!section || !destination || currentPath.value === start.value.path) return [start.value];

    const title = section.title ? [{ label: section.title[locale.value] }] : [];
    const screen = { label: destination.label[locale.value], path: currentPath.value };
    return [start.value, ...title, screen];
  });

  return {
    sections,
    outerSections,
    creations,
    breadcrumbs,
    currentSectionId: computed(() => currentSection.value?.id),
  };
}
