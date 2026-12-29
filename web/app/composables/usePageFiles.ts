import type { Editor } from "@tiptap/vue-3";

type Position = ReturnType<Editor["utils"]["createMappablePosition"]>;

interface PageFiles extends Omit<ReturnType<typeof useAttachmentUploads>, "add"> {
  /** Sends the files. Each appears in the text near `position`, or near the cursor, once it is attached. */
  addFiles(files: readonly File[], position?: number): void;
}

/**
 * Adds files to a page and shows them in its text. While they are on their way, the user and others go on
 * writing, so the place for them moves along with the text.
 */
export function usePageFiles(
  editor: Editor,
  attachments: OwnerAttachments,
  onAdded: (file: RichTextName, chosen: File) => void,
): PageFiles {
  /** Files that came together share a place, so that they appear one after the other. */
  const places = new Map<File, { position: Position }>();

  editor.on("transaction", ({ transaction }) => {
    if (!transaction.docChanged) return;
    for (const place of new Set(places.values())) {
      place.position = editor.utils.getUpdatedPosition(place.position, transaction).position;
    }
  });

  const { add, ...uploads } = useAttachmentUploads(
    attachments,
    () => attachments.reload(),
    (attached, file) => {
      const place = places.get(file);
      places.delete(file);
      onAdded(attached, file);
      // Without the right to edit, the page keeps the file, but its text stays as it is.
      if (!place || editor.isDestroyed || !editor.isEditable) return;
      const type = findAttachmentNode(findFileType(attached.id, file));
      const end = insertBlock(editor, place.position.position, {
        type,
        attrs: { attachmentId: attached.id },
      });
      place.position = editor.utils.createMappablePosition(end);
    },
  );

  /** The API knows the type better than the browser, which has none for some extensions. */
  function findFileType(id: string, file: File): string {
    return attachments.files.value?.find((known) => known.id === id)?.contentType ?? file.type;
  }

  return {
    ...uploads,
    addFiles(files, position = editor.state.selection.to) {
      const place = { position: editor.utils.createMappablePosition(position) };
      for (const file of files) places.set(file, place);
      add(files);
    },
  };
}
