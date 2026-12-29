// Plays one browser tab with an open page for the Go tests, without a browser: the session and the
// extensions are those of web/app/utils, the editor is Tiptap, and jsdom provides the document. What the
// components of the application add around them is imitated here, in `showEditor` and `authenticate`.
// It reads a command per line from standard input and answers each with a line of JSON. It asserts nothing:
// the Go test does.
import { registerHooks } from "node:module";
import { createInterface } from "node:readline";

// The packages come from web/, in the same copies that the files of the application import.
const webPackage = new URL("../../web/package.json", import.meta.url).href;
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier,
      context.parentURL === import.meta.url && !specifier.startsWith(".")
        ? { ...context, parentURL: webPackage }
        : context,
    ),
});

const { JSDOM } = await import("jsdom");
provideDocument();
const { Editor, getSchema } = await import("@tiptap/core");
const { Collaboration } = await import("@tiptap/extension-collaboration");
const { CollaborationCaret } = await import("@tiptap/extension-collaboration-caret");
const { hasUnknownContent, listPageExtensions, PAGE_FIELD } =
  await import("../../web/app/utils/pageExtensions.ts");
const { PagePassageMarks, readPassages, showPassageMarks } =
  await import("../../web/app/utils/pagePassageMarks.ts");
const { findText, quoteText, toAnchor, toRange } =
  await import("../../web/app/utils/pagePassages.ts");
const { encodeAccessToken } = await import("../../web/app/utils/pageProtocol.ts");
const { createPageSession } = await import("../../web/app/utils/pageSession.ts");

/** Longer than any test, for a tab that does not renew its token in time. */
const NEVER_MS = 3_600_000;

/** The open page, or `undefined` before the first `open`. */
let tab;

const commands = {
  /**
   * Opens a page in place of the former one. `api` is where the tab refreshes its tokens, and `renewAfterMs`
   * how long after its arrival it replaces one. Without that, it waits until the API refuses the token.
   */
  open({ address, api, accessToken, refreshToken, renewAfterMs = NEVER_MS }) {
    closeTab();
    const opened = {
      api,
      tokens: { accessToken, refreshToken },
      renewAfterMs,
      renewAt: Date.now() + renewAfterMs,
      connection: undefined,
      interruptions: 0,
      sessionChecks: 0,
      editor: undefined,
      document: undefined,
    };
    opened.session = createPageSession({
      address,
      authenticate: (socket, isRefused) => authenticate(opened, socket, isRefused),
      async checkSession() {
        opened.sessionChecks += 1;
      },
      onChange() {
        const { connection } = opened.session.state;
        if (connection === "interrupted" && connection !== opened.connection) {
          opened.interruptions += 1;
        }
        opened.connection = connection;
        showEditor(opened);
      },
    });
    tab = opened;
    tab.session.connect();
  },
  close: closeTab,
  /** Replaces everything on the page. */
  insert({ blocks }) {
    tab.editor.commands.setContent(
      { type: "doc", content: blocks },
      { errorOnInvalidContent: true },
    );
  },
  /** Types at the start or the end of a block at the top. A line break in `text` is the Enter key. */
  type({ block, side, text }) {
    const { view } = tab.editor;
    // A browser delivers no keys to a text that cannot be edited.
    if (!view.editable) return;
    let start = 0;
    for (let index = 0; index < block; index += 1) start += view.state.doc.child(index).nodeSize;
    const end = start + view.state.doc.child(block).nodeSize;
    tab.editor.commands.setTextSelection(side === "start" ? start + 1 : end - 1);
    for (const character of text) press(view, character);
  },
  /** Types in place of what is between two positions of the document. Without `text`, that is only deleted. */
  replace({ from, to, text }) {
    const { view } = tab.editor;
    if (!view.editable) return;
    tab.editor.commands.setTextSelection({ from, to });
    for (const character of text || "\b") press(view, character);
  },
  /** What the application takes of a selection: its text, the quote that it shows, and the anchor for the API. */
  select({ from, to }) {
    const { state } = tab.editor;
    const range = findText(state.doc, { from, to });
    if (!range) return undefined;
    return { ...range, quote: quoteText(state.doc, range), anchor: toAnchor(state, range) };
  },
  /** Where the place of a passage, as the API gives it, leads in this editor. */
  locate({ place }) {
    const { state } = tab.editor;
    const range = toRange(state, place);
    return range && { ...range, quote: quoteText(state.doc, range) };
  },
  /** Marks the place of a passage in the text, in place of the one before. */
  mark({ place: { start, end } }) {
    showPassageMarks(tab.editor.view, [
      { id: "passage", kind: "thread", isActive: false, start, end },
    ]);
  },
  /** The marked passage where it is now, with the text that is drawn as marked. */
  readMark() {
    const { state, view } = tab.editor;
    const drawn = [...view.dom.querySelectorAll('[data-passage="passage"]')];
    const range = readPassages(state).get("passage");
    return range && { ...range, quote: drawn.map(({ textContent }) => textContent).join("") };
  },
  look: () => describeTab(tab),
  /** Every node and mark that the editor knows, and their attributes as `heading.level`. */
  listKinds() {
    const { nodes, marks } = getSchema(listPageExtensions());
    return Object.values({ ...nodes, ...marks }).flatMap(({ name, spec }) => [
      name,
      ...Object.keys(spec.attrs ?? {}).map((attribute) => `${name}.${attribute}`),
    ]);
  },
};

/** What ProseMirror expects of a browser. */
function provideDocument() {
  const { window } = new JSDOM("<!doctype html><body></body>", { pretendToBeVisual: true });
  const classes = [
    "Node",
    "Element",
    "HTMLElement",
    "Text",
    "DOMParser",
    "MutationObserver",
    "KeyboardEvent",
  ];
  const functions = [
    "getSelection",
    "getComputedStyle",
    "requestAnimationFrame",
    "cancelAnimationFrame",
  ];
  const { document, innerHeight, innerWidth } = window;
  Object.assign(globalThis, { window, document, innerHeight, innerWidth });
  for (const name of classes) globalThis[name] = window[name];
  for (const name of functions) globalThis[name] = window[name].bind(window);
  // jsdom has no layout, and scrolling to the cursor asks for one.
  window.Range.prototype.getClientRects = () => [{ left: 0, right: 0, top: 0, bottom: 0 }];
}

/** Does what `$authenticatePage` does: sends the token, after it replaced one that is old or refused. */
async function authenticate(opened, socket, isRefused) {
  if ((isRefused || Date.now() >= opened.renewAt) && !(await refreshTokens(opened)))
    return undefined;
  socket.send(encodeAccessToken(opened.tokens.accessToken));
  return opened.renewAt - Date.now();
}

/** Returns whether the session still exists. */
async function refreshTokens(opened) {
  const response = await fetch(`${opened.api}/api/v1/auth/refresh`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ refreshToken: opened.tokens.refreshToken }),
  });
  if (response.status === 401) return false;
  if (!response.ok) throw new Error(`The refresh answered ${response.status}.`);
  opened.tokens = await response.json();
  opened.renewAt = Date.now() + opened.renewAfterMs;
  return true;
}

/**
 * Does what `PageText.vue` and `PageTextEditor.vue` do: there is an editor only while the document may be
 * seen, one for each document, and only who may edit the page can write in it.
 */
function showEditor(opened) {
  const { state, document: shared } = opened.session;
  if (opened.editor && (!state.isLoaded || opened.document !== shared)) {
    opened.editor.destroy();
    opened.editor = undefined;
  }
  if (!state.isLoaded) return;
  const isEditable = state.access === "edit" && state.connection !== "ended";
  if (opened.editor) {
    opened.editor.setEditable(isEditable, false);
    return;
  }
  opened.document = shared;
  opened.editor = new Editor({
    element: document.createElement("div"),
    extensions: [
      ...listPageExtensions(),
      PagePassageMarks,
      Collaboration.configure({ document: shared.doc, field: PAGE_FIELD }),
      CollaborationCaret.configure({ provider: { awareness: shared.awareness }, user: {} }),
    ],
    editable: isEditable,
  });
}

const NAMED_KEYS = { "\n": "Enter", "\b": "Backspace" };

/** Offers a key to the extensions as a browser does. The browser itself types what none of them takes. */
function press(view, character) {
  const key = NAMED_KEYS[character];
  if (key) {
    const event = new KeyboardEvent("keydown", { key });
    view.someProp("handleKeyDown", (handle) => handle(view, event));
    return;
  }
  const { from, to } = view.state.selection;
  const insert = () => view.state.tr.insertText(character, from, to);
  if (!view.someProp("handleTextInput", (handle) => handle(view, from, to, character, insert))) {
    view.dispatch(insert());
  }
}

/** What the user sees: no text without an editor. */
function describeTab({ session, editor, interruptions, sessionChecks }) {
  return {
    ...session.state,
    interruptions,
    sessionChecks,
    isShown: editor !== undefined,
    isEditable: editor?.isEditable ?? false,
    isOutdated:
      editor !== undefined &&
      hasUnknownContent(session.document.doc.getXmlFragment(PAGE_FIELD), editor.schema),
    text: editor?.getText({ blockSeparator: "\n" }) ?? "",
    content: editor ? withoutNulls(editor.getJSON()) : null,
    // The text that the tab still holds, also while it shows none.
    heldText: session.document.doc.getXmlFragment(PAGE_FIELD).toString(),
  };
}

/** The API leaves out attributes that are null, where the editor lists them. */
function withoutNulls(value) {
  if (Array.isArray(value)) return value.map(withoutNulls);
  if (value === null || typeof value !== "object") return value;
  const entries = Object.entries(value)
    .filter(([, member]) => member !== null)
    .map(([name, member]) => [name, withoutNulls(member)])
    .filter(([name, member]) => name !== "attrs" || Object.keys(member).length > 0);
  return Object.fromEntries(entries);
}

function closeTab() {
  tab?.editor?.destroy();
  tab?.session.close();
  tab = undefined;
}

for await (const line of createInterface({ input: process.stdin })) {
  const { command, ...input } = JSON.parse(line);
  process.stdout.write(`${JSON.stringify({ value: commands[command](input) ?? null })}\n`);
}
process.exit(0);
