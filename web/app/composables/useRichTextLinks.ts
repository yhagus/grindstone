import type { Editor } from "@tiptap/vue-3";

interface RichTextLinks {
  /** The address in the open form for links, which is `undefined` for a new one. */
  linkForm: Readonly<Ref<{ address: string | undefined } | undefined>>;
  toggleLinkForm(): void;
  closeLinkForm(): void;
  applyLink(href: string): void;
  removeLink(): void;
}

/** What `<RichTextLinkForm>` does with the link at the cursor of `editor`. */
export function useRichTextLinks(editor: Editor): RichTextLinks {
  const linkForm = shallowRef<{ address: string | undefined }>();

  function closeLinkForm(): void {
    linkForm.value = undefined;
    editor.commands.focus();
  }

  return {
    linkForm,
    closeLinkForm,
    toggleLinkForm() {
      if (linkForm.value) return closeLinkForm();
      const { href } = editor.getAttributes("link");
      linkForm.value = { address: typeof href === "string" ? href : undefined };
    },
    applyLink(href) {
      const isNew = editor.state.selection.empty && !editor.isActive("link");
      const chain = editor.chain().focus();
      if (isNew) {
        chain.insertContent({
          type: "text",
          text: href,
          marks: [{ type: "link", attrs: { href } }],
        });
      } else chain.extendMarkRange("link").setLink({ href });
      chain.run();
      linkForm.value = undefined;
    },
    removeLink() {
      editor.chain().focus().extendMarkRange("link").unsetLink().run();
      linkForm.value = undefined;
    },
  };
}
