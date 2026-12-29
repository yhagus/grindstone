import * as encoding from "lib0/encoding";
import * as random from "lib0/random";
import * as Y from "yjs";

/**
 * Returns `update` with new Yjs client IDs in the place of those in `ends`, for edits whose ID belongs to
 * somebody else on the page. `ends` has the clock up to which the edits under an ID are of this tab. What
 * comes after that is of the other author and is left out: the API still has it.
 */
export function renameAuthors(
  update: Uint8Array,
  ends: ReadonlyMap<number, number>,
): Uint8Array<ArrayBufferLike> {
  const newIds = new Map([...ends.keys()].map((client) => [client, random.uint32()]));

  const isOfOther = (client: number, clock: number): boolean =>
    clock >= (ends.get(client) ?? Number.POSITIVE_INFINITY);
  const rename = (id: Y.ID): Y.ID => {
    const newId = newIds.get(id.client);
    return newId === undefined || isOfOther(id.client, id.clock) ? id : Y.createID(newId, id.clock);
  };

  const { structs, ds } = Y.decodeUpdate(update);
  const byClient = new Map<number, typeof structs>();
  for (const struct of structs) {
    if (isOfOther(struct.id.client, struct.id.clock)) continue;
    struct.id = rename(struct.id);
    if (struct instanceof Y.Item) {
      if (struct.origin) struct.origin = rename(struct.origin);
      if (struct.rightOrigin) struct.rightOrigin = rename(struct.rightOrigin);
      if (struct.parent instanceof Y.ID) struct.parent = rename(struct.parent);
    }
    const siblings = byClient.get(struct.id.client) ?? [];
    byClient.set(struct.id.client, [...siblings, struct]);
  }

  // Yjs can write a whole document, but not single structs, so this follows its format V1.
  const encoder = new Y.UpdateEncoderV1();
  const { restEncoder } = encoder;
  encoding.writeVarUint(restEncoder, byClient.size);
  for (const [client, own] of byClient) {
    encoding.writeVarUint(restEncoder, own.length);
    encoder.writeClient(client);
    encoding.writeVarUint(restEncoder, own[0]?.id.clock ?? 0);
    for (const struct of own) struct.write(encoder, 0);
  }
  encoding.writeVarUint(restEncoder, ds.clients.size);
  for (const [client, deletions] of ds.clients) {
    const own = deletions.filter(({ clock }) => !isOfOther(client, clock));
    encoder.resetDsCurVal();
    encoding.writeVarUint(restEncoder, newIds.get(client) ?? client);
    encoding.writeVarUint(restEncoder, own.length);
    for (const { clock, len } of own) {
      encoder.writeDsClock(clock);
      encoder.writeDsLen(len);
    }
  }
  return encoder.toUint8Array();
}
