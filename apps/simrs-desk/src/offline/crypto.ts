export class SessionLockedError extends Error {
  constructor(
    message = 'Sesi enkripsi offline telah terkunci (idle timeout / logout). Silakan tap NFC / login ulang.'
  ) {
    super(message);
    this.name = 'SessionLockedError';
  }
}

export interface EphemeralCryptoSession {
  encryptJson(data: unknown): Promise<ArrayBuffer>;
  decryptJson<T>(cipher: ArrayBuffer): Promise<T>;
  zeroize(): void;
  isLocked(): boolean;
}

const AES_GCM_IV_BYTES = 12;

function toFreshBuffer(view: Uint8Array): ArrayBuffer {
  const buf = new ArrayBuffer(view.byteLength);
  new Uint8Array(buf).set(view);
  return buf;
}

/**
 * Creates a memory-ephemeral AES-256-GCM encryption session for offline IGD drafts.
 * The raw key material is discarded when zeroize() runs on logout or idle lock.
 */
export async function createEphemeralCryptoSession(): Promise<EphemeralCryptoSession> {
  const cryptoApi = globalThis.crypto;
  if (!cryptoApi?.subtle) {
    throw new Error('WebCrypto API tidak tersedia pada lingkungan ini.');
  }

  const rawKeyBytes = new Uint8Array(32);
  cryptoApi.getRandomValues(rawKeyBytes);

  let activeKey: CryptoKey | null = await cryptoApi.subtle.importKey(
    'raw',
    toFreshBuffer(rawKeyBytes),
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt', 'decrypt']
  );
  // Zeroize raw export buffer immediately after importing non-extractable CryptoKey.
  rawKeyBytes.fill(0);

  let locked = false;
  const encoder = new TextEncoder();
  const decoder = new TextDecoder();

  const requireKey = (): CryptoKey => {
    if (locked || activeKey === null) {
      throw new SessionLockedError();
    }
    return activeKey;
  };

  return {
    async encryptJson(data: unknown): Promise<ArrayBuffer> {
      const key = requireKey();
      const iv = new Uint8Array(AES_GCM_IV_BYTES);
      cryptoApi.getRandomValues(iv);

      const plaintext = encoder.encode(JSON.stringify(data));
      const encryptedBuf = await cryptoApi.subtle.encrypt(
        { name: 'AES-GCM', iv: toFreshBuffer(iv) },
        key,
        toFreshBuffer(plaintext)
      );

      const cipherBytes = new Uint8Array(encryptedBuf);
      const combined = new Uint8Array(AES_GCM_IV_BYTES + cipherBytes.byteLength);
      combined.set(iv, 0);
      combined.set(cipherBytes, AES_GCM_IV_BYTES);
      plaintext.fill(0);

      return toFreshBuffer(combined);
    },

    async decryptJson<T>(cipher: ArrayBuffer): Promise<T> {
      const key = requireKey();
      const combined = new Uint8Array(cipher);
      if (combined.byteLength <= AES_GCM_IV_BYTES) {
        throw new Error('Payload terenkripsi OPFS tidak valid.');
      }

      const iv = combined.subarray(0, AES_GCM_IV_BYTES);
      const payload = combined.subarray(AES_GCM_IV_BYTES);
      const plainBuf = await cryptoApi.subtle.decrypt(
        { name: 'AES-GCM', iv: toFreshBuffer(iv) },
        key,
        toFreshBuffer(payload)
      );

      const jsonText = decoder.decode(new Uint8Array(plainBuf));
      return JSON.parse(jsonText) as T;
    },

    zeroize(): void {
      locked = true;
      activeKey = null;
      rawKeyBytes.fill(0);
    },

    isLocked(): boolean {
      return locked || activeKey === null;
    },
  };
}
