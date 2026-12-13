import type { EphemeralCryptoSession } from './crypto';
import {
  assertAllowedOfflineAction,
  type OfflineMutationKind,
} from './legalGuard';

export interface KVAdapter {
  get(key: string): Promise<ArrayBuffer | null>;
  put(key: string, value: ArrayBuffer): Promise<void>;
  del(key: string): Promise<void>;
  keys(prefix: string): Promise<string[]>;
}

export interface QueuedOfflineRecord<T = unknown> {
  clientSeq: number;
  kind: OfflineMutationKind;
  idempotencyKey: string;
  createdAtIso: string;
  payload: T;
}

/** Generates an RFC 9562 UUIDv7 string for idempotent offline mutation replay. */
export function generateUUIDv7(): string {
  const bytes = new Uint8Array(16);
  globalThis.crypto.getRandomValues(bytes);

  const nowMs = BigInt(Date.now());
  bytes[0] = Number((nowMs >> 40n) & 0xffn);
  bytes[1] = Number((nowMs >> 32n) & 0xffn);
  bytes[2] = Number((nowMs >> 24n) & 0xffn);
  bytes[3] = Number((nowMs >> 16n) & 0xffn);
  bytes[4] = Number((nowMs >> 8n) & 0xffn);
  bytes[5] = Number(nowMs & 0xffn);

  // Version 7 (0111) + Variant RFC 4122/9562 (10xx)
  bytes[6] = ((bytes[6] ?? 0) & 0x0f) | 0x70;
  bytes[8] = ((bytes[8] ?? 0) & 0x3f) | 0x80;

  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20, 32)}`;
}

export class OfflineWriteQueue {
  private readonly storage: KVAdapter;
  private readonly crypto: EphemeralCryptoSession;
  private readonly prefix: string;
  private nextSeq = 1;

  constructor(
    storage: KVAdapter,
    crypto: EphemeralCryptoSession,
    prefix = 'simrs:offline:draft:'
  ) {
    this.storage = storage;
    this.crypto = crypto;
    this.prefix = prefix;
  }

  async enqueueDraft<T>(kind: OfflineMutationKind, payload: T): Promise<string> {
    assertAllowedOfflineAction(kind, false);

    const existingKeys = await this.storage.keys(this.prefix);
    const maxExistingSeq = existingKeys.reduce((max, key) => {
      const seqPart = key.slice(this.prefix.length);
      const parsed = Number.parseInt(seqPart, 10);
      return Number.isFinite(parsed) && parsed > max ? parsed : max;
    }, 0);

    const clientSeq = Math.max(this.nextSeq, maxExistingSeq + 1);
    this.nextSeq = clientSeq + 1;

    const idempotencyKey = generateUUIDv7();
    const record: QueuedOfflineRecord<T> = {
      clientSeq,
      kind,
      idempotencyKey,
      createdAtIso: new Date().toISOString(),
      payload,
    };

    const encrypted = await this.crypto.encryptJson(record);
    const key = `${this.prefix}${String(clientSeq).padStart(12, '0')}`;
    await this.storage.put(key, encrypted);
    return idempotencyKey;
  }

  async flushInOrder(
    syncFn: (record: QueuedOfflineRecord) => Promise<void>
  ): Promise<number> {
    const keys = (await this.storage.keys(this.prefix)).sort();
    const loaded: Array<{ key: string; record: QueuedOfflineRecord }> = [];

    for (const key of keys) {
      const cipher = await this.storage.get(key);
      if (!cipher) {
        continue;
      }
      const record = await this.crypto.decryptJson<QueuedOfflineRecord>(cipher);
      loaded.push({ key, record });
    }

    loaded.sort((a, b) => a.record.clientSeq - b.record.clientSeq);

    let flushed = 0;
    for (const entry of loaded) {
      await syncFn(entry.record);
      await this.storage.del(entry.key);
      flushed += 1;
    }

    return flushed;
  }
}
