<script setup lang="ts">
import { useEventListener } from "@vueuse/core";

/**
 * Runs commands in the dashboard of `identity`, from the list of commands and with keys. Never takes a
 * key from what the user types or from an open dialog.
 */
const props = defineProps<{ identity: DashboardIdentity }>();
/** Why the other dashboard did not open. `undefined` once the user tries again. */
const emit = defineEmits<{ problem: [problem: string | undefined] }>();

const commands = useCommands(props.identity);
const { groups, workspacesStatus, identityProblem } = commands;
const { run, checkingId, cancel, refusedLabel } = useCommandRunner(props.identity, commands);
const { openDialog, showDialog, closeDialog } = useFrameDialogs();
const openWorkspace = useOpenWorkspace();

const allCommands = computed(() => groups.value.flatMap((group) => group.commands));

function toggleCommands(): void {
  if (openDialog.value === "commands") dismiss();
  else showDialog("commands");
}

function dismiss(): void {
  cancel();
  closeDialog();
}

function findByKey(event: KeyboardEvent): Command | undefined {
  if (hasOpenDialog()) return undefined;
  return allCommands.value.find(({ singleKey, modifiedKey }) => {
    if (modifiedKey) return !isInEditor(event) && isModifiedPress(event, modifiedKey);
    return singleKey && !isInField(event) && isSinglePress(event, singleKey);
  });
}

useEventListener(window, "keydown", (event) => {
  // Whatever has the focus comes first and says so.
  if (event.defaultPrevented || isComposing(event)) return;

  const opensCommands = isModifiedPress(event, COMMANDS_KEY);
  const command = opensCommands ? undefined : findByKey(event);
  if (!opensCommands && !command) return;
  event.preventDefault();
  // A key that is held down counts once.
  if (event.repeat) return;
  if (command) void run(command);
  else toggleCommands();
});

watch(
  () => openDialog.value === "commands",
  (isOpen) => {
    if (isOpen) {
      void commands.checkAccess();
      void commands.loadWorkspaces();
    } else {
      refusedLabel.value = undefined;
      commands.forgetWorkspaces();
    }
  },
  { immediate: true },
);

watch(identityProblem, (reason) => emit("problem", reason));

/** Another page or workspace has commands of its own. The new address of a workspace is neither. */
const stopFollowing = useRouter().afterEach((to, from) => {
  const isSameWorkspace =
    to.params.workspace === from.params.workspace ||
    to.params.workspace === openWorkspace.value?.slug;
  if (to.name !== from.name || !isSameWorkspace) closeDialog();
});
onScopeDispose(() => {
  stopFollowing();
  // The session has left this dashboard. The next one starts without a dialog.
  closeDialog();
});
</script>

<template>
  <CommandPalette
    :groups="groups"
    :checking-id="checkingId"
    :refused-label="refusedLabel"
    :workspaces-status="workspacesStatus"
    @run="run"
    @dismiss="dismiss"
  />
  <ShortcutHelp :commands="allCommands" />
  <SidebarSettingsDialog :identity="identity" />
</template>
