import { timesheetMessages } from "~/messages/timesheets";

interface TimesheetNames {
  /** The text of each project and person that a filter offers, by their ID. */
  projects: ComputedRef<Record<string, string>>;
  people: ComputedRef<Record<string, string>>;
  /** Also for an ID that is not on offer, such as that of a former member. */
  nameProject(id: string): string;
  namePerson(id: string): string;
  /** Whether the members could not be loaded, so that `people` is incomplete. */
  isIncomplete: ComputedRef<boolean>;
}

/** Names what a timesheet can be narrowed to. */
export function useTimesheetNames(workspaceId: string): TimesheetNames {
  const messages = useMessages(timesheetMessages);
  const { tree } = useWorkspaceTree();
  const { data: members, error } = useWorkspaceMembers(workspaceId);

  const projects = computed(() =>
    Object.fromEntries(
      (tree.value?.projects ?? []).flatMap((project) =>
        project.isPathOnly ? [] : [[project.id, project.name]],
      ),
    ),
  );
  const people = computed(() =>
    Object.fromEntries(
      (members.value ?? []).map(({ user }) => [user.id, `${user.name} (${user.email})`]),
    ),
  );

  return {
    projects,
    people,
    nameProject: (id) => projects.value[id] ?? messages.value.filters.unknownProject,
    namePerson: (id) => people.value[id] ?? messages.value.filters.unknownPerson,
    isIncomplete: computed(() => Boolean(error.value) && !members.value),
  };
}
