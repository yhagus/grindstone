// A real Tiptap editor bound to a Yjs document, without a browser: jsdom
// provides the DOM.
import { JSDOM } from "jsdom";

const { window } = new JSDOM("<!doctype html><body></body>", { pretendToBeVisual: true });
for (const name of [
    "window", "document", "Node", "Element", "HTMLElement", "Text", "DOMParser", "MutationObserver",
    "getSelection", "getComputedStyle", "requestAnimationFrame", "cancelAnimationFrame", "innerHeight", "innerWidth",
]) {
    globalThis[name] = name === "window" ? window : typeof window[name] === "function" && !/^[A-Z]/.test(name)
        ? window[name].bind(window) : window[name];
}

// jsdom has no layout, and scrolling to the cursor asks for one.
window.Range.prototype.getClientRects = () => [{ left: 0, right: 0, top: 0, bottom: 0 }];

const { Editor, Mark, Node } = await import("@tiptap/core");
const { Collaboration } = await import("@tiptap/extension-collaboration");
const { CollaborationCaret } = await import("@tiptap/extension-collaboration-caret");
const { TableKit } = await import("@tiptap/extension-table");
const { StarterKit } = await import("@tiptap/starter-kit");

// Two shapes the starter kit lacks and the page editor needs: an inline node
// with typed attributes, and a mark that may cover the same text twice, as the
// passages of two discussions do.
const Mention = Node.create({
    name: "mention",
    group: "inline",
    inline: true,
    atom: true,
    addAttributes: () => ({ id: { default: null }, label: { default: null } }),
    parseHTML: () => [{ tag: "span[data-mention]" }],
    renderHTML: () => ["span", { "data-mention": "" }],
});
const Discussion = Mark.create({
    name: "discussion",
    excludes: "",
    addAttributes: () => ({ thread: { default: null } }),
    parseHTML: () => [{ tag: "span[data-thread]" }],
    renderHTML: () => ["span", { "data-thread": "" }, 0],
});

/** The extensions that define the content of a page. */
export const contentExtensions = [
    StarterKit.configure({ undoRedo: false, trailingNode: false }),
    TableKit,
    Mention,
    Discussion,
];

/** Creates an editor on doc. With awareness it also shows the other participants. */
export function createEditor({ doc, awareness, user }) {
    return new Editor({
        element: window.document.body,
        extensions: [
            ...contentExtensions,
            Collaboration.configure({ document: doc }),
            ...(awareness ? [CollaborationCaret.configure({ provider: { awareness }, user })] : []),
        ],
    });
}
