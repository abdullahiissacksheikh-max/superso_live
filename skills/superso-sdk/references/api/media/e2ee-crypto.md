# media: e2ee-crypto

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## E2EECrypto

Root runtime export.

Evidence: `dist/src/media/e2ee-crypto.d.ts:28`.

```ts
export declare class E2EECrypto  {
  static generateKeyPair(algorithm?: 'p-256' | 'x25519'): Promise<E2EEKeyPair>;
  static importRemotePublicKey(base64: string, algorithm?: 'p-256' | 'x25519'): Promise<CryptoKey>;
  static deriveSharedKey(localPrivate: CryptoKey, remotePublic: CryptoKey): Promise<CryptoKey>;
  static encryptFrame(key: CryptoKey, plaintext: Uint8Array | ArrayBuffer, epoch: number): Promise<E2EEEncrypted>;
  static decryptFrame(key: CryptoKey, encrypted: E2EEEncrypted): Promise<Uint8Array>;
  static verifyEpochKey(remotePublicKeyBase64: string, algorithm: E2EEAlgorithm, epoch: number): Promise<boolean>;
}
```

## E2EEEncrypted

Root type-only export.

Evidence: `dist/src/media/e2ee-crypto.d.ts:23`.

```ts
export interface E2EEEncrypted  {
  ciphertext: ArrayBuffer;
  iv: ArrayBuffer;
  keyEpoch: number;
}
```

## E2EEKeyPair

Root type-only export.

Evidence: `dist/src/media/e2ee-crypto.d.ts:18`.

```ts
export interface E2EEKeyPair  {
  publicKeyBase64: string;
  algorithm: 'x25519' | 'p-256';
  _private: CryptoKey;
}
```

## MediaFrameCipher

Root runtime export.

Evidence: `dist/src/media/e2ee-crypto.d.ts:63`.

```ts
export declare class MediaFrameCipher  {
  constructor(key: CryptoKey, epoch: number);
  rotate(key: CryptoKey, epoch: number): void;
  seal(frame: Uint8Array): Promise<Uint8Array>;
  open(packet: Uint8Array): Promise<Uint8Array>;
  attach(endpoint: RTCRtpSender | RTCRtpReceiver, direction: 'send' | 'receive', signal?: AbortSignal): Promise<void>;
}
```
