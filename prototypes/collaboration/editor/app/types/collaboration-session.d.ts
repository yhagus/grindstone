// The parts of the session in ../client that this page uses.
declare module "collaboration-session" {
  import type { Awareness } from "y-protocols/awareness";
  import type { Doc } from "yjs";

  export interface SessionOptions {
    url: string;
    token: string;
    doc: Doc;
    awareness: Awareness;
    onChange?: (session: Session) => void;
  }

  export class Session {
    constructor(options: SessionOptions);
    readonly connection: "connecting" | "connected" | "disconnected" | "closed";
    readonly scope: "read-write" | "readonly" | null;
    readonly close: { code: number; reason: string } | null;
    readonly refused: boolean;
    readonly unsaved: boolean;
    /** Edits that were sent and not answered yet. */
    readonly waiting: readonly unknown[];
    connect(): void;
    disconnect(): void;
    destroy(): void;
  }
}
