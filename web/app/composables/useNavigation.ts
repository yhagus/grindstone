import { dashboardMessages } from "~/messages/dashboards";

interface Navigation {
  /** What the user can open from here, by section. Empty while the workspace is not known yet. */
  sections: ComputedRef<NavigationSection[]>;
  /** The way from the start of the dashboard or workspace to the open screen, or to the list it is in. */
  breadcrumbs: ComputedRef<Breadcrumb[]>;
  /** The section of the open screen. */
  currentSectionId: ComputedRef<string | undefined>;
}

/**
 * The navigation of the dashboard of `identity`, from the registries `ADMINISTRATION_SECTIONS`,
 * `STAFF_SECTIONS` and `WORKSPACE_SECTIONS`. The frame of the dashboard loads the profile that decides
 * what is visible.
 */
export function useNavigation(identity: DashboardIdentity): Navigation {
  const route = useRoute();
  const { locale } = useLocale();
  const messages = useMessages(dashboardMessages);
  const profile = useLoadedProfile();
  const workspace = useOpenWorkspace();
  const isOpeningWorkspace = useIsOpeningWorkspace();
  const { can } = useWorkspacePermissions(workspace);

  const registry = computed<DestinationSection[]>(() => {
    if (identity === "administrator") return ADMINISTRATION_SECTIONS;
    if (workspace.value) return WORKSPACE_SECTIONS;
    return isOpeningWorkspace.value ? [] : STAFF_SECTIONS;
  });

  function isVisible({ visibleTo }: Destination): boolean {
    if (!visibleTo) return true;
    if (typeof visibleTo !== "string") return visibleTo.some(can);
    return profile.value?.permissions.includes(visibleTo) ?? false;
  }

  function toPath({ path }: Destination): string {
    return workspace.value ? `/${workspace.value.slug}${path}` : path;
  }

  const sections = computed(() =>
    registry.value
      .map(({ id, title, destinations }) => ({
        id,
        title: title?.[locale.value],
        links: destinations.filter(isVisible).map((destination) => ({
          id: destination.id,
          path: toPath(destination),
          label: destination.label[locale.value],
          icon: destination.icon,
          isFrequent: destination.isFrequent,
        })),
      }))
      .filter(({ links }) => links.length > 0),
  );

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

  const breadcrumbs = computed<Breadcrumb[]>(() => {
    if (registry.value.length === 0) return [];
    const section = currentSection.value;
    const destination = section?.destinations.find(isAt);
    if (!section || !destination || currentPath.value === start.value.path) return [start.value];

    const title = section.title ? [{ label: section.title[locale.value] }] : [];
    const screen = { label: destination.label[locale.value], path: toPath(destination) };
    return [start.value, ...title, screen];
  });

  return { sections, breadcrumbs, currentSectionId: computed(() => currentSection.value?.id) };
}
