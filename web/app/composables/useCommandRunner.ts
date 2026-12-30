interface CommandRunner {
  /** Runs `command`, after another look at the access of the user when it depends on that. */
  run(command: Command): Promise<void>;
  /** The command that waits for this look. */
  checkingId: Readonly<Ref<string | undefined>>;
  /** Forgets the command that waits. */
  cancel(): void;
  /** The name of the command that the user lost since it was shown. */
  refusedLabel: Ref<string | undefined>;
}

/**
 * Runs the commands of the dashboard of `identity`. Between the moment when a command is shown and its
 * choice, the user can lose the access to what it opens. It then does not run, and `refusedLabel` says
 * so in the list of commands, also on the dashboard that opens when this one is closed to the user.
 */
export function useCommandRunner(
  identity: DashboardIdentity,
  { findCommand, checkAccess }: Pick<ReturnType<typeof useCommands>, "findCommand" | "checkAccess">,
): CommandRunner {
  const { isSignedIn, activeIdentity, availableIdentities } = useNuxtApp().$session;
  const { openDialog, closeDialog, showDialog } = useFrameDialogs();
  const openWorkspace = useOpenWorkspace();
  const router = useRouter();

  const checkingId = ref<string>();
  const refusedLabel = useState<string | undefined>("refused-command", () => undefined);
  /** Tells the latest run from one that was cancelled. */
  let latestRun = 0;

  function cancel(): void {
    latestRun++;
    checkingId.value = undefined;
  }

  function hasLostIdentity(): boolean {
    const identities = availableIdentities.value;
    return isSignedIn.value && identities.length > 0 && !identities.includes(identity);
  }

  /** Returns a function that tells whether the user went on to another page or workspace since. */
  function watchPlace(): () => boolean {
    const { name, params } = router.currentRoute.value;
    const workspaceId = openWorkspace.value?.id;
    return () => {
      const now = router.currentRoute.value;
      if (now.name !== name || activeIdentity.value !== identity) return true;
      // The address of a workspace can change while it stays the same one.
      const isSameWorkspace = openWorkspace.value
        ? openWorkspace.value.id === workspaceId
        : now.params.workspace === params.workspace;
      return !isSameWorkspace;
    };
  }

  function refuse({ label, recheck, hint }: Command): void {
    showDialog("commands");
    // A result that is no longer visible must not leave its old title in the dialog.
    refusedLabel.value = recheck ? hint : label;
    // What is on the page may be out of reach too. Each part asks again and explains itself.
    void refreshNuxtData();
  }

  /** The command as it is after the check, or `undefined` when it must not run. */
  async function confirm(command: Command): Promise<Command | undefined> {
    const run = ++latestRun;
    const hasMovedOn = watchPlace();
    checkingId.value = command.id;
    const result = command.recheck ? await command.recheck() : await checkAccess();
    if (run !== latestRun) return undefined;
    checkingId.value = undefined;

    if (hasLostIdentity()) refuse(command);
    else if (!hasMovedOn()) {
      const current = command.recheck ? result : findCommand(command.id);
      if (current) return current;
      refuse(command);
    }
    return undefined;
  }

  return {
    async run(command) {
      if (command.isCurrent || checkingId.value) return;
      refusedLabel.value = undefined;
      const confirmed = command.scope ? await confirm(command) : command;
      if (!confirmed) return;

      const isDone = confirmed.run();
      // A command that opens another dialog has put it in place of the list.
      if (openDialog.value === "commands") closeDialog();
      await isDone;
    },
    checkingId: readonly(checkingId),
    cancel,
    refusedLabel,
  };
}
