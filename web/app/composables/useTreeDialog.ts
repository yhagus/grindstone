/** What a dialog about the tree can do. The first three put something into the entry. */
export type TreeTask =
  | "create-folder"
  | "create-list"
  | "create-page"
  | "save-template"
  | "export"
  | "rename"
  | "change-icon"
  | "choose-workflow"
  | "move"
  | "share"
  | "publish"
  | "restrict"
  | "unrestrict"
  | "archive"
  | "unarchive"
  | "trash";

interface TreeDialogSubject {
  task: TreeTask;
  /** The project, folder, list or page that it is about. */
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
