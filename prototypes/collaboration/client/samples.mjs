// Writes the Yjs updates that compare/ replays: documents made and changed by
// real Tiptap editors, with the content and state Yjs reports for them.
import * as Y from "yjs";

import { createEditor } from "./editor.mjs";

const text = (value, ...marks) => ({ type: "text", text: value, ...(marks.length ? { marks } : {}) });
const paragraph = (...content) => ({ type: "paragraph", content });
const mark = (type, attrs) => ({ type, ...(attrs ? { attrs } : {}) });

/** One document that holds every shape the prototype has to read and write. */
export const rich = {
    type: "doc",
    content: [
        { type: "heading", attrs: { level: 2 }, content: [text("Release plan")] },
        paragraph(
            text("Ship "), text("today", mark("bold")), text(" or "),
            text("read this", mark("link", { href: "https://example.com/a?b=1&c=2" }), mark("italic")),
            text(" 🚀 naïve "),
            text("both", mark("discussion", { thread: "t1" }), mark("discussion", { thread: "t2" })),
            { type: "mention", attrs: { id: 7, label: "Bo" } },
            { type: "hardBreak" }, text("next line"),
        ),
        { type: "bulletList", content: [{ type: "listItem", content: [
            paragraph(text("outer")),
            { type: "orderedList", attrs: { start: 3 }, content: [{ type: "listItem", content: [paragraph(text("inner"))] }] },
        ] }] },
        { type: "codeBlock", attrs: { language: "go" }, content: [text("if a < b {\n\treturn\n}")] },
        { type: "table", content: [
            { type: "tableRow", content: [
                { type: "tableHeader", content: [paragraph(text("Name"))] },
                { type: "tableCell", attrs: { colspan: 1, rowspan: 1, colwidth: [120] }, content: [paragraph(text("Ada"))] },
            ] },
        ] },
        { type: "horizontalRule" },
        { type: "paragraph" },
    ],
};

function participant(updates) {
    const doc = new Y.Doc();
    const editor = createEditor({ doc });
    doc.on("update", (update, origin) => origin !== "remote" && updates.push(update));
    return { doc, editor };
}

function sample(name, updates, doc, editor) {
    return {
        name,
        updates: updates.map((update) => Buffer.from(update).toString("hex")),
        state: Buffer.from(Y.encodeStateAsUpdate(doc)).toString("hex"),
        content: editor.getJSON(),
    };
}

function richSample() {
    const updates = [];
    const { doc, editor } = participant(updates);
    editor.commands.setContent(rich);
    return sample("rich", updates, doc, editor);
}

// Two editors change the same words without seeing each other, then exchange
// everything twice and out of order.
function concurrentSample() {
    const updates = [];
    const ada = participant(updates);
    ada.editor.commands.setContent({ type: "doc", content: [paragraph(text("The quick brown fox")), paragraph(text("jumps"))] });
    const bo = participant(updates);
    Y.applyUpdate(bo.doc, Y.encodeStateAsUpdate(ada.doc), "remote");
    ada.editor.chain().setTextSelection({ from: 5, to: 10 }).toggleBold().run();
    ada.editor.commands.insertContentAt(5, "very ");
    bo.editor.commands.deleteRange({ from: 5, to: 11 });
    bo.editor.commands.insertContentAt(bo.editor.state.doc.content.size - 1, " high");
    bo.editor.chain().setTextSelection(3).splitBlock().run();
    const exchanged = [...updates].reverse().concat(updates);
    for (const { doc } of [ada, bo]) for (const update of exchanged) Y.applyUpdate(doc, update, "remote");
    return sample("concurrent", exchanged, ada.doc, ada.editor);
}

// One update per typed letter, as a long session leaves them.
function longSample() {
    const updates = [];
    const { doc, editor } = participant(updates);
    editor.commands.setContent({ type: "doc", content: Array.from({ length: 500 }, (_, i) => paragraph(text(`Paragraph ${i} with some words to carry.`))) });
    for (let i = 0; i < 5000; i++) {
        if (i % 10 === 9) editor.commands.deleteRange({ from: 20, to: 25 });
        else editor.commands.insertContentAt(15 + (i % 7), String.fromCharCode(97 + (i % 26)));
    }
    return sample("long", updates, doc, editor);
}

if (process.argv[1] === import.meta.filename) {
    process.stdout.write(JSON.stringify([richSample(), concurrentSample(), longSample()]), () => process.exit(0));
}
