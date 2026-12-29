// Reads updates from stdin, a JSON array of lists of hex strings, and writes
// what a Tiptap editor shows after applying each list to an empty document.
import { text } from "node:stream/consumers";
import * as Y from "yjs";

import { createEditor } from "./editor.mjs";

const answers = JSON.parse(await text(process.stdin)).map((updates) => {
    const doc = new Y.Doc();
    const editor = createEditor({ doc });
    for (const update of updates) Y.applyUpdate(doc, Buffer.from(update, "hex"));
    const received = Buffer.from(Y.encodeStateVector(doc)).toString("hex");
    // The editor repairs content its schema refuses, which would change the document.
    return { content: editor.getJSON(), changed: Buffer.from(Y.encodeStateVector(doc)).toString("hex") !== received };
});
process.stdout.write(JSON.stringify(answers), () => process.exit(0));
