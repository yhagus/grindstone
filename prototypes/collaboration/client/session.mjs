// Keeps one Yjs document in step with the Go server over a WebSocket.
//
// It uses only what browsers have, so the Nuxt page can import it unchanged.
// README.md, "Protocol", describes the messages.
import * as decoding from "lib0/decoding";
import * as encoding from "lib0/encoding";
import {
    applyAwarenessUpdate,
    encodeAwarenessUpdate,
    removeAwarenessStates,
} from "y-protocols/awareness";
import * as Y from "yjs";

const message = { sync: 0, awareness: 1, auth: 2, status: 8 };
const sync = { step1: 0, step2: 1, update: 2 };
const auth = { token: 0, denied: 1, granted: 2 };

// After these the same connection attempt would end the same way.
const finalCodes = new Set([1007, 1009, 4401, 4403]);

export class Session {
    /**
     * @param {object} options
     * @param {string} options.url address of the document's live endpoint
     * @param {string} options.token access token, sent in the first message and never in the URL
     * @param {Y.Doc} options.doc
     * @param {import("y-protocols/awareness").Awareness} options.awareness
     * @param {(session: Session) => void} [options.onChange] runs when the state below changes
     */
    constructor({ url, token, doc, awareness, onChange = () => {} }) {
        Object.assign(this, { url, token, doc, awareness, onChange });

        /** "connecting", "connected", "disconnected" or, when no retry follows, "closed". */
        this.connection = "disconnected";
        /** "read-write", "readonly" or null before the server decided. */
        this.scope = null;
        /** Code and reason of the last close. */
        this.close = null;
        /** Whether the server refused an edit that this document still holds. */
        this.refused = false;

        /** Whether a new token waits for the server. Keep the old one valid until then. */
        this.renewing = false;

        // Edits sent and not answered yet, in the order they were sent.
        this.waiting = [];
        // Whether the document holds edits that no message carries yet.
        this.unsent = false;
        // Whether the server has asked for our edits on this connection.
        this.answered = false;
        this.attempts = 0;

        this.onUpdate = (update, origin) => {
            if (origin === this) return;
            if (this.answered && this.scope === "read-write") this.sendEdit(sync.update, update);
            else this.unsent = true;
            this.onChange(this);
        };
        this.onAwareness = ({ added, updated, removed }, origin) => {
            const local = this.awareness.clientID;
            if (origin !== this && [...added, ...updated, ...removed].includes(local)) {
                this.sendAwareness();
            }
            this.onChange(this);
        };
        doc.on("update", this.onUpdate);
        awareness.on("update", this.onAwareness);
    }

    /** Whether the document holds edits that the server has not stored. */
    get unsaved() {
        return this.unsent || this.refused || this.waiting.length > 0;
    }

    connect() {
        clearTimeout(this.retry);
        this.connection = "connecting";
        const socket = new WebSocket(this.url);
        socket.binaryType = "arraybuffer";
        this.socket = socket;
        socket.onopen = () => this.sendToken();
        socket.onmessage = (event) => {
            if (this.socket === socket) this.receive(new Uint8Array(event.data));
        };
        socket.onclose = (event) => {
            if (this.socket === socket) this.lost(event.code, event.reason);
        };
        this.onChange(this);
    }

    /** Continues the open connection with a new token of the same user. */
    renew(token) {
        this.token = token;
        this.renewing = true;
        this.sendToken();
    }

    /** Closes the connection until connect is called. Edits stay in the document. */
    disconnect() {
        clearTimeout(this.retry);
        const socket = this.socket;
        this.forget();
        this.connection = "disconnected";
        socket?.close();
        this.onChange(this);
    }

    destroy() {
        this.doc.off("update", this.onUpdate);
        this.awareness.off("update", this.onAwareness);
        this.disconnect();
    }

    lost(code, reason) {
        this.forget();
        this.close = { code, reason };
        if (finalCodes.has(code)) {
            this.connection = "closed";
        } else {
            this.connection = "disconnected";
            const delay = Math.min(5000, 100 * 2 ** this.attempts++);
            this.retry = setTimeout(() => this.connect(), delay * (0.5 + Math.random() / 2));
        }
        this.onChange(this);
    }

    // What was sent without an answer may or may not be stored. The next
    // connection offers it again, and a repeated edit changes nothing.
    forget() {
        if (this.waiting.length > 0) this.unsent = true;
        this.waiting = [];
        this.answered = false;
        this.scope = null;
        this.socket = null;
        const others = [...this.awareness.getStates().keys()].filter(
            (id) => id !== this.awareness.clientID,
        );
        removeAwarenessStates(this.awareness, others, this);
        // The server repeats the same states later. With their old clocks
        // still known they would look outdated and stay hidden for 15 seconds.
        for (const id of others) this.awareness.meta.delete(id);
    }

    send(write) {
        if (this.socket?.readyState !== 1) return;
        const out = encoding.createEncoder();
        write(out);
        this.socket.send(encoding.toUint8Array(out));
    }

    sendToken() {
        this.send((out) => {
            encoding.writeVarUint(out, message.auth);
            encoding.writeVarUint(out, auth.token);
            encoding.writeVarString(out, this.token);
        });
    }

    sendEdit(type, update) {
        this.waiting.push(type);
        this.send((out) => {
            encoding.writeVarUint(out, message.sync);
            encoding.writeVarUint(out, type);
            encoding.writeVarUint8Array(out, update);
        });
    }

    sendAwareness() {
        this.send((out) => {
            encoding.writeVarUint(out, message.awareness);
            encoding.writeVarUint8Array(
                out,
                encodeAwarenessUpdate(this.awareness, [this.awareness.clientID]),
            );
        });
    }

    receive(data) {
        const input = decoding.createDecoder(data);
        switch (decoding.readVarUint(input)) {
            case message.sync:
                this.receiveSync(input);
                break;
            case message.awareness:
                applyAwarenessUpdate(this.awareness, decoding.readVarUint8Array(input), this);
                break;
            case message.auth:
                if (decoding.readVarUint(input) === auth.granted) this.granted(decoding.readVarString(input));
                break;
            case message.status:
                this.answer(decoding.readVarUint(input) === 1);
                break;
        }
        this.onChange(this);
    }

    // Comes once after the token and again whenever the access changes.
    granted(scope) {
        const first = this.scope === null;
        this.scope = scope;
        this.renewing = false;
        this.connection = "connected";
        this.attempts = 0;
        if (scope !== "read-write") this.answered = false;
        if (!first) return;
        this.send((out) => {
            encoding.writeVarUint(out, message.sync);
            encoding.writeVarUint(out, sync.step1);
            encoding.writeVarUint8Array(out, Y.encodeStateVector(this.doc));
        });
        // Setting the same state again raises its clock, so that it replaces
        // the removal the server announced for the previous connection.
        this.awareness.setLocalState(this.awareness.getLocalState());
    }

    receiveSync(input) {
        const type = decoding.readVarUint(input);
        const payload = decoding.readVarUint8Array(input);
        if (type !== sync.step1) {
            Y.applyUpdate(this.doc, payload, this);
            return;
        }
        // The answer carries every edit the server lacks, refused ones included.
        this.answered = true;
        this.unsent = false;
        this.sendEdit(sync.step2, Y.encodeStateAsUpdate(this.doc, payload));
    }

    answer(stored) {
        const type = this.waiting.shift();
        if (!stored) this.refused = true;
        else if (type === sync.step2) this.refused = false;
    }
}
