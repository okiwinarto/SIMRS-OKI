import { afterEach, describe, expect, it, vi } from 'vitest';
import { createEphemeralCryptoSession, SessionLockedError } from './crypto';
import { createIdleLockController } from './idleLock';
import {
  assertAllowedOfflineAction,
  OfflineProhibitedActionError,
  type OfflineMutationKind,
} from './legalGuard';
import { OfflineWriteQueue, type KVAdapter } from './queue';

function createInMemoryKVAdapter(): {
  adapter: KVAdapter;
  rawEntries: Map<string, ArrayBuffer>;
} {
  const store = new Map<string, ArrayBuffer>();
  return {
    rawEntries: store,
    adapter: {
      async get(key) {
        return store.get(key) ?? null;
      },
      async put(key, value) {
        store.set(key, value);
      },
      async del(key) {
        store.delete(key);
      },
      async keys(prefix) {
        return [...store.keys()].filter((k) => k.startsWith(prefix)).sort();
      },
    },
  };
}

afterEach(() => {
  vi.useRealTimers();
});

describe('Ephemeral WebCrypto AES-256-GCM & 120-180s Idle Lock', () => {
  it('encrypts patient draft without leaking plaintext name or NoRM in stored bytes', async () => {
    const session = await createEphemeralCryptoSession();
    const payload = {
      patientName: 'Ny. Rina Marlina',
      noRm: '00-77-88-99',
      complaint: 'Sesak napas akut RR 30x/mnt',
    };

    const cipher = await session.encryptJson(payload);
    const storedText = new TextDecoder().decode(new Uint8Array(cipher));
    expect(storedText).not.toContain('Rina');
    expect(storedText).not.toContain('00-77-88-99');

    const restored = await session.decryptJson<typeof payload>(cipher);
    expect(restored).toEqual(payload);
  });

  it('rejects idle timeout outside 120-180s, locks at 150s, and blocks decrypt after zeroize', async () => {
    expect(() => createIdleLockController(60_000, () => {})).toThrow(RangeError);
    expect(() => createIdleLockController(300_000, () => {})).toThrow(RangeError);

    vi.useFakeTimers();
    const session = await createEphemeralCryptoSession();
    const cipher = await session.encryptJson({ noRm: '00-77-88-99' });

    const onLock = vi.fn(() => {
      session.zeroize();
    });

    const controller = createIdleLockController(150_000, onLock);

    vi.advanceTimersByTime(100_000);
    controller.touch();
    vi.advanceTimersByTime(100_000);
    expect(onLock).not.toHaveBeenCalled();

    vi.advanceTimersByTime(50_000);
    expect(onLock).toHaveBeenCalledTimes(1);
    expect(session.isLocked()).toBe(true);

    await expect(session.decryptJson(cipher)).rejects.toThrow(SessionLockedError);
    await expect(session.encryptJson({ test: true })).rejects.toThrow(SessionLockedError);
    controller.dispose();
  });
});

describe('Offline legal guard (TDD §5.2)', () => {
  it('allows DRAFT_TRIAGE and DRAFT_TTV offline while blocking legal/financial finalization actions', () => {
    expect(() => assertAllowedOfflineAction('DRAFT_TRIAGE', false)).not.toThrow();
    expect(() => assertAllowedOfflineAction('DRAFT_TTV', false)).not.toThrow();

    const prohibited: OfflineMutationKind[] = [
      'SIGN_TTE',
      'FINALIZE_FEFO',
      'ISSUE_SEP',
      'VOID_PAYMENT',
    ];
    for (const action of prohibited) {
      expect(() => assertAllowedOfflineAction(action, false)).toThrow(
        OfflineProhibitedActionError
      );
      expect(() => assertAllowedOfflineAction(action, true)).not.toThrow();
    }
  });
});

describe('OfflineWriteQueue ordered encrypted flush', () => {
  it('stores encrypted queue items with UUIDv7 idempotencyKey and flushes strictly in clientSeq order', async () => {
    const session = await createEphemeralCryptoSession();
    const { adapter, rawEntries } = createInMemoryKVAdapter();
    const queue = new OfflineWriteQueue(adapter, session);

    const k1 = await queue.enqueueDraft('DRAFT_TRIAGE', {
      patientName: 'Ny. Rina Marlina',
      noRm: '00-77-88-99',
      esi: 2,
    });
    const k2 = await queue.enqueueDraft('DRAFT_TTV', {
      spo2: 91,
      rr: 28,
    });

    const uuidv7Regex = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
    expect(k1).toMatch(uuidv7Regex);
    expect(k2).toMatch(uuidv7Regex);
    expect(k1).not.toBe(k2);
    expect(rawEntries.size).toBe(2);

    for (const buf of rawEntries.values()) {
      const text = new TextDecoder().decode(new Uint8Array(buf));
      expect(text).not.toContain('Rina');
      expect(text).not.toContain('00-77-88-99');
    }

    const delivered: Array<{ seq: number; kind: string; idempotencyKey: string }> = [];
    const flushedCount = await queue.flushInOrder(async (item) => {
      delivered.push({
        seq: item.clientSeq,
        kind: item.kind,
        idempotencyKey: item.idempotencyKey,
      });
    });

    expect(flushedCount).toBe(2);
    expect(delivered).toEqual([
      { seq: 1, kind: 'DRAFT_TRIAGE', idempotencyKey: k1 },
      { seq: 2, kind: 'DRAFT_TTV', idempotencyKey: k2 },
    ]);
    expect(rawEntries.size).toBe(0);
  });
});
