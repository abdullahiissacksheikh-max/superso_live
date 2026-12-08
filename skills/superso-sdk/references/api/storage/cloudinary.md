# storage: cloudinary

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CloudinaryResourceType

Root type-only export.

Evidence: `dist/src/storage/cloudinary.d.ts:14`.

```ts
export type CloudinaryResourceType = 'image' | 'video' | 'raw';
```

## resolveCloudinaryResourceType

Root runtime export.

Evidence: `dist/src/storage/cloudinary.d.ts:22`.

```ts
export declare function resolveCloudinaryResourceType(mimeType: string): CloudinaryResourceType;
```
