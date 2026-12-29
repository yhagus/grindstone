// Lets the Go tests drive one participant: a Tiptap editor and its session.
// Reads one JSON command per line and answers each with one JSON line.
import { createInterface } from "node:readline";
import { Awareness } from "y-protocols/awareness";
import * as Y from "yjs";

import { createEditor } from "./editor.mjs";
import { Session } from "./session.mjs";

let doc, awareness, editor, session, lastUpdate;

const commands = {
    open({ url, token, name }) {
        doc = new Y.Doc();
        awareness = new Awareness(doc);
        doc.on("update", (update, origin) => {
            if (origin !== session) lastUpdate = update;
        });
        editor = createEditor({ doc, awareness, user: { name, color: "#336699" } });
        session = new Session({ url, token, doc, awareness });
        session.connect();
    },
    connect: () => session.connect(),
    renew: ({ token }) => session.renew(token),
    disconnect: () => session.disconnect(),
    // Types at the start or the end of the document's text.
    type({ at, text }) {
        const position = at === "start" ? 1 : editor.state.doc.content.size - 1;
        editor.commands.insertContentAt(position, { type: "text", text });
    },
    setContent: ({ content }) => editor.commands.setContent(content),
    content: () => editor.getJSON(),
    text: () => editor.getText({ blockSeparator: "\n" }),
    state: () => ({
        connection: session.connection,
        scope: session.scope ?? "",
        unsaved: session.unsaved,
        refused: session.refused,
        renewing: session.renewing,
        closeCode: session.close?.code ?? 0,
        others: [...awareness.getStates()].filter(([id]) => id !== doc.clientID)
            .map(([, state]) => state.user?.name ?? "").sort(),
        carets: editor.view.dom.querySelectorAll(".collaboration-carets__caret").length,
    }),
    // Puts the cursor into the document. Only a focused editor shares it.
    focus() {
        editor.commands.setTextSelection(1);
        editor.view.dom.focus();
    },
    // The local edits as one update, for a test that sends or keeps it.
    lastUpdate: () => Buffer.from(lastUpdate).toString("hex"),
    fullUpdate: () => Buffer.from(Y.encodeStateAsUpdate(doc)).toString("hex"),
    // Sends bytes on the open connection past the session, as a hostile client can.
    sendRaw: ({ hex }) => session.socket.send(Buffer.from(hex, "hex")),
};

for await (const line of createInterface({ input: process.stdin })) {
    const { op, ...input } = JSON.parse(line);
    let answer;
    try {
        answer = { value: commands[op](input) ?? null };
    } catch (error) {
        answer = { error: String(error.stack ?? error) };
    }
    process.stdout.write(`${JSON.stringify(answer)}\n`);
}
process.exit(0);
