/** What a dialog about the tree can do. The first two put something into the project or folder. */
export type TreeTask =
  | "create-folder"
  | "create-list"
  | "rename"
  | "change-icon"
  | "choose-workflow"
  | "move"
  | "share"
  | "restrict"
  | "unrestrict"
  | "archive"
  | "unarchive"
  | "trash";

interface TreeDialogSubject {
  task: TreeTask;
  /** The project, folder or list that it is about. */
  entryId: string;
}

interface TreeDialogControl {
  subject: Readonly<Ref<TreeDialogSubject | undefined>>;
  openTreeDialog(task: TreeTask, entryId: string): void;
}

/** Opens `<TreeDialog>`, which the frame of the dashboard holds, from wherever the tree appears. */
export function useTreeDialog(): TreeDialogControl {
  const subject = useState<TreeDialogSubject | undefined>("tree-dialog-subject", () => undefined);
  const { showDialog } = useFrameDialogs();

  return {
    subject: readonly(subject),
    openTreeDialog(task, entryId) {
      subject.value = { task, entryId };
      showDialog("tree");
    },
  };
}
