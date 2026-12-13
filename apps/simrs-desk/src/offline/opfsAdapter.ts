import type { KVAdapter } from './queue';

export const SQLITE_WASM_PACKAGE = '@sqlite.org/sqlite-wasm';

export function supportsOpfsStorage(): boolean {
  return (
    typeof navigator !== 'undefined' &&
    typeof navigator.storage?.getDirectory === 'function'
  );
}

/**
 * Browser Origin Private File System (OPFS) adapter for encrypted IGD offline queues.
 * Paired with encrypted blobs from EphemeralCryptoSession so no plaintext PHI hits disk.
 */
export async function createOpfsKvAdapter(
  directoryName = 'simrs-igd-opfs-v1'
): Promise<KVAdapter> {
  if (!supportsOpfsStorage()) {
    throw new Error('OPFS (Origin Private File System) tidak tersedia pada peramban ini.');
  }

  const root = await navigator.storage.getDirectory();
  const dir = await root.getDirectoryHandle(directoryName, { create: true });

  return {
    async get(key: string): Promise<ArrayBuffer | null> {
      try {
        const handle = await dir.getFileHandle(encodeKey(key));
        const file = await handle.getFile();
        return await file.arrayBuffer();
      } catch {
        return null;
      }
    },

    async put(key: string, value: ArrayBuffer): Promise<void> {
      const handle = await dir.getFileHandle(encodeKey(key), { create: true });
      const writable = await handle.createWritable();
      await writable.write(value);
      await writable.close();
    },

    async del(key: string): Promise<void> {
      try {
        await dir.removeEntry(encodeKey(key));
      } catch {
        // Ignore missing entries during idempotent cleanup.
      }
    },

    async keys(prefix: string): Promise<string[]> {
      const matched: string[] = [];
      const iterableDir = dir as unknown as {
        keys(): AsyncIterable<string>;
      };
      for await (const rawName of iterableDir.keys()) {
        const decoded = decodeKey(rawName);
        if (decoded.startsWith(prefix)) {
          matched.push(decoded);
        }
      }
      return matched.sort();
    },
  };
}

function encodeKey(key: string): string {
  return encodeURIComponent(key);
}

function decodeKey(fileName: string): string {
  return decodeURIComponent(fileName);
}
