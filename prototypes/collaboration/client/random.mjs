// Serves the random comparison of compare/: people who edit one page at once, in Yjs documents that
// the binding of the editor writes. Reads one JSON request a line and answers each with one line.
//
//   {"seed": 7}                            makes a document, see makeDocument
//   {"replays": [{"steps", "cleanup"}]}    reads what Yjs makes of updates, see replay
import { createInterface } from "node:readline";

import { getSchema } from "@tiptap/core";
import * as commands from "@tiptap/pm/commands";
import * as lists from "@tiptap/pm/schema-list";
import { EditorState, TextSelection } from "@tiptap/pm/state";
import * as tables from "@tiptap/pm/tables";
import { initProseMirrorDoc, updateYFragment, ySyncPluginKey } from "@tiptap/y-tiptap";
import * as random from "lib0/prng";
import * as Y from "yjs";

import { contentExtensions } from "./editor.mjs";
import { rich } from "./samples.mjs";

const schema = getSchema(contentExtensions);
const { nodes, marks } = schema;
const hex = (bytes) => Buffer.from(bytes).toString("hex");
const bytes = (text) => new Uint8Array(Buffer.from(text, "hex"));

const words = ["a", "xy", " ", "plan ", "naïve", "e\u0301", "日本語", "عربي", "👩‍👩‍👧 ", "🚀", "𝒳y", "\u200d"];

const markChoices = [
    () => marks.bold.create(),
    () => marks.italic.create(),
    () => marks.strike.create(),
    (g) => marks.link.create({ href: `https://example.com/${random.int32(g, 0, 1)}` }),
    (g) => marks.discussion.create({ thread: `t${random.int32(g, 0, 2)}` }),
];

const paragraph = (g) => nodes.paragraph.create(null, schema.text(random.oneOf(g, words)));
const table = (g) => nodes.table.create(null, [0, 1].map(() =>
    nodes.tableRow.create(null, [0, 1].map(() => nodes.tableCell.create(null, paragraph(g))))));

// What a person can do. Each returns a command, and one that does not fit the place changes nothing.
const insertText = (g) => (state, dispatch) => {
    const tr = state.tr.insertText(random.oneOf(g, words));
    if (random.int32(g, 0, 3) === 0) tr.addMark(state.selection.from, tr.selection.to, random.oneOf(g, markChoices)(g));
    dispatch(tr);
};
const addMark = (g) => (state, dispatch) =>
    dispatch(state.tr.addMark(state.selection.from, state.selection.to, random.oneOf(g, markChoices)(g)));
const removeMark = (g) => (state, dispatch) => {
    const mark = random.oneOf(g, markChoices)(g);
    dispatch(state.tr.removeMark(state.selection.from, state.selection.to, random.bool(g) ? mark : mark.type));
};
const insertNode = (g) => (state, dispatch) => {
    const node = random.oneOf(g, [
        () => nodes.mention.create({ id: random.int32(g, 1, 99), label: "Bo 🙂" }),
        () => nodes.hardBreak.create(),
        () => nodes.horizontalRule.create(),
        () => paragraph(g),
        () => table(g),
    ])();
    dispatch(state.tr.replaceSelectionWith(node));
};
const moveToEnd = () => (state, dispatch) => {
    const slice = state.selection.content();
    const tr = state.tr.deleteSelection();
    dispatch(tr.replaceRange(tr.doc.content.size, tr.doc.content.size, slice));
};
const changeAttributes = (g) => (state, dispatch) => {
    const { $from } = state.selection;
    const depth = random.int32(g, 1, $from.depth);
    const node = $from.node(depth);
    const changed = {
        heading: { level: random.int32(g, 1, 3) },
        orderedList: { start: random.int32(g, 1, 9) },
        codeBlock: { language: random.oneOf(g, ["go", "ts", null]) },
        tableCell: { colwidth: [random.int32(g, 50, 90)] },
    }[node.type.name];
    if (changed) dispatch(state.tr.setNodeMarkup($from.before(depth), null, { ...node.attrs, ...changed }));
};

const edits = [
    ...Array(6).fill(insertText),
    ...Array(6).fill(addMark),
    ...Array(4).fill(removeMark),
    ...Array(3).fill(() => commands.deleteSelection),
    ...Array(2).fill(() => commands.splitBlock),
    ...Array(2).fill(() => commands.joinUp),
    () => commands.joinBackward,
    () => commands.lift,
    (g) => commands.setBlockType(...random.oneOf(g, [[nodes.paragraph], [nodes.heading, { level: 2 }], [nodes.codeBlock]])),
    (g) => lists.wrapInList(random.oneOf(g, [nodes.bulletList, nodes.orderedList])),
    () => lists.splitListItem(nodes.listItem),
    () => lists.sinkListItem(nodes.listItem),
    () => lists.liftListItem(nodes.listItem),
    insertNode,
    moveToEnd,
    changeAttributes,
    (g) => random.oneOf(g, [tables.addRowAfter, tables.addColumnBefore, tables.deleteRow, tables.deleteColumn, tables.toggleHeaderRow]),
];

/** The position at, or the one before it if that is inside a character of two UTF-16 units, where no cursor goes. */
function besideCharacter(doc, at) {
    const { textOffset, parent, parentOffset } = doc.resolve(at);
    const before = textOffset > 0 ? parent.textBetween(parentOffset - 1, parentOffset, "", " ").charCodeAt(0) : 0;
    return before >= 0xd800 && before < 0xdc00 ? at - 1 : at;
}

/** Several people and the updates that their editors send, in the order of sending. */
class Meeting {
    constructor(g, size) {
        this.g = g;
        this.updates = [];
        this.people = Array.from({ length: size }, (_, index) => this.join(index));
    }

    join(index) {
        const doc = new Y.Doc();
        doc.clientID = 1000 + random.int32(this.g, 0, 1000) * 10 + index;
        const fragment = doc.getXmlFragment("default");
        const undo = new Y.UndoManager(fragment, { trackedOrigins: new Set([ySyncPluginKey]), captureTimeout: 1e9 });
        const person = { doc, fragment, undo, seen: new Set() };
        // An editor sends everything that did not come from the server, so what Yjs cleans up too.
        doc.on("update", (update, origin) => {
            if (origin === "remote") return;
            this.updates.push({ update, needs: [...person.seen] });
            person.seen.add(this.updates.length - 1);
        });
        return person;
    }

    unseen(person) {
        return [...this.updates.keys()].filter((i) => !person.seen.has(i));
    }

    write(person, change) {
        const { doc, meta } = initProseMirrorDoc(person.fragment, schema);
        const next = change(doc);
        if (!next.eq(doc)) person.doc.transact(() => updateYFragment(person.doc, person.fragment, next, meta), ySyncPluginKey);
    }

    edit(person) {
        const { g } = this;
        this.write(person, (doc) => {
            let state = EditorState.create({ doc });
            // Mostly short selections, so that those of several people overlap.
            const from = random.int32(g, 0, doc.content.size);
            const to = Math.min(doc.content.size, from + random.int32(g, 0, random.int32(g, 0, 5) === 0 ? 60 : 6));
            const edit = random.oneOf(g, edits)(g);
            try {
                const selection = TextSelection.between(doc.resolve(besideCharacter(doc, from)), doc.resolve(besideCharacter(doc, to)));
                state = state.apply(state.tr.setSelection(selection));
                edit(state, (tr) => { state = state.apply(tr); });
            } catch {
                // Concurrent changes can leave content that a command does not expect. An editor would throw too.
                return doc;
            }
            return state.doc;
        });
        if (random.int32(g, 0, 2) === 0) person.undo.stopCapturing();
    }

    receive(person, indexes) {
        const chosen = indexes.map((i) => this.updates[i].update);
        // Known before they are applied, because applying one can send what Yjs tidies up.
        for (const i of indexes) person.seen.add(i);
        if (random.bool(this.g)) Y.applyUpdate(person.doc, Y.mergeUpdates(chosen), "remote");
        else for (const update of chosen) Y.applyUpdate(person.doc, update, "remote");
    }
}

function shuffled(g, list) {
    const copy = [...list];
    for (let i = copy.length - 1; i > 0; i--) {
        const j = random.int32(g, 0, i);
        [copy[i], copy[j]] = [copy[j], copy[i]];
    }
    return copy;
}

/** The start of a page: a few blocks with marks that cover each other, and sometimes every shape. */
function firstContent(g) {
    if (random.int32(g, 0, 9) === 0) return rich;
    const block = () => {
        const content = Array.from({ length: random.int32(g, 1, 4) }, () => ({
            type: "text",
            text: random.oneOf(g, words) + random.oneOf(g, words),
            marks: shuffled(g, markChoices).slice(0, random.int32(g, 0, 2)).map((choose) => choose(g).toJSON()),
        }));
        const text = random.int32(g, 0, 4) === 0 ? { type: "heading", attrs: { level: 1 }, content } : { type: "paragraph", content };
        return random.int32(g, 0, 4) === 0 ? { type: "bulletList", content: [{ type: "listItem", content: [{ type: "paragraph", content }] }] } : text;
    };
    return { type: "doc", content: Array.from({ length: random.int32(g, 1, 3) }, block) };
}

/**
 * Lets two to four people edit one page. They receive each other's updates late, in any order, some
 * twice and some joined. At the end everybody has everything.
 */
function makeDocument(seed) {
    const g = random.create(seed);
    const meeting = new Meeting(g, random.int32(g, 2, 4));
    const { people, updates } = meeting;
    meeting.write(people[0], () => schema.nodeFromJSON(firstContent(g)));
    for (const person of people.slice(1)) meeting.receive(person, meeting.unseen(person));
    for (let left = random.int32(g, 10, 60); left > 0; left--) {
        const person = random.oneOf(g, people);
        const what = random.int32(g, 0, 11);
        if (what < 8) meeting.edit(person);
        else if (what === 8) person.undo.undo();
        else if (what === 9) person.undo.redo();
        else {
            const unseen = shuffled(g, meeting.unseen(person));
            const some = unseen.slice(0, random.int32(g, 1, unseen.length || 1));
            meeting.receive(person, [...some, random.int32(g, 0, updates.length - 1)]);
        }
    }
    // Receiving can send again, since Yjs tidies formats, so this goes on until nobody lacks anything.
    for (let waiting = true; waiting;) {
        waiting = false;
        for (const person of people) {
            const unseen = meeting.unseen(person);
            if (unseen.length === 0) continue;
            meeting.receive(person, shuffled(g, unseen));
            if (waits(person.doc)) Y.applyUpdate(person.doc, Y.mergeUpdates(updates.map(({ update }) => update)), "remote");
            waiting = true;
        }
    }
    const read = people.map((person) => JSON.stringify(content(person.fragment)));
    return {
        updates: updates.map(({ update }) => hex(update)),
        anyOrder: anyOrder(g, updates),
        causalOrder: causalOrder(g, updates),
        state: hex(Y.encodeStateAsUpdate(people[0].doc)),
        vector: hex(Y.encodeStateVector(people[0].doc)),
        content: content(people[0].fragment),
        converged: read.every((text) => text === read[0]) && !people.some(({ doc }) => waits(doc)),
    };
}

/**
 * Whether doc still waits for something. After a joined update with a gap, Yjs can do so although
 * everything arrived, until it gets one more update.
 */
function waits({ store }) {
    return store.pendingStructs !== null || store.pendingDs !== null;
}

/** Every update at least once, in any order, some joined with others and some twice. */
function anyOrder(g, updates) {
    const all = [...updates.keys()];
    const rest = shuffled(g, [...all, ...all.filter(() => random.int32(g, 0, 4) === 0)]);
    const steps = [];
    while (rest.length > 0) steps.push(rest.splice(0, random.oneOf(g, [1, 1, 1, 2, 5])));
    return steps;
}

/** An order in which the server can get the updates: each after everything that its author had. */
function causalOrder(g, updates) {
    const done = new Set();
    while (done.size < updates.length) {
        const ready = [...updates.keys()].filter((i) => !done.has(i) && updates[i].needs.every((need) => done.has(need)));
        done.add(random.oneOf(g, ready));
    }
    return [...done].map((i) => [i]);
}

/**
 * Everything in the root, as Yjs has it and without the repairs of an editor. Marks and attributes have
 * a fixed order, and texts side by side with the same marks are one, since neither is part of the content.
 */
function content(fragment) {
    const sorted = (object) => Object.fromEntries(Object.entries(object).sort(([a], [b]) => (a < b ? -1 : 1)));
    const text = ({ insert, attributes = {} }) => ({
        type: "text",
        text: insert,
        marks: Object.entries(attributes)
            .map(([key, attrs]) => ({ type: key.replace(/--[a-zA-Z0-9+/=]{8}$/, ""), attrs: sorted(attrs) }))
            .sort((a, b) => (JSON.stringify(a) < JSON.stringify(b) ? -1 : 1)),
    });
    const children = (parent) => {
        const found = [];
        for (const child of parent.toArray()) {
            if (child instanceof Y.XmlElement) {
                found.push({ type: child.nodeName, attrs: sorted(child.getAttributes()), content: children(child) });
                continue;
            }
            for (const next of child.toDelta().map(text)) {
                const last = found.at(-1);
                if (last?.type === "text" && JSON.stringify(last.marks) === JSON.stringify(next.marks)) last.text += next.text;
                else found.push(next);
            }
        }
        return found;
    };
    return { type: "doc", content: children(fragment) };
}

/**
 * Applies each step, a list of updates that are joined first, to one new Yjs document. Without cleanup
 * it keeps the formats that Yjs removes after a change of somebody else.
 */
function replay({ steps, cleanup }) {
    const doc = new Y.Doc();
    const fragment = doc.getXmlFragment("default");
    for (const step of steps) {
        const update = step.length === 1 ? bytes(step[0]) : Y.mergeUpdates(step.map(bytes));
        if (cleanup) Y.applyUpdate(doc, update);
        else doc.transact((transaction) => {
            Y.applyUpdate(doc, update);
            transaction.local = true;
        });
    }
    const { clients } = Y.snapshot(doc).ds;
    return {
        content: content(fragment),
        vector: hex(Y.encodeStateVector(doc)),
        waits: waits(doc),
        // Which parts are gone. Two documents can show the same and differ here.
        deleted: [...clients].sort(([a], [b]) => a - b).map(([client, ranges]) => [client, ...ranges.flatMap(({ clock, len }) => [clock, len])]),
    };
}

for await (const line of createInterface({ input: process.stdin })) {
    const request = JSON.parse(line);
    process.stdout.write(JSON.stringify(request.replays ? request.replays.map(replay) : makeDocument(request.seed)) + "\n");
}
process.exit(0);
