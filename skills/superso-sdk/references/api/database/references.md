# database: references

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## DatabaseDocumentReference

Root type-only export.

Evidence: `dist/src/database/references.d.ts:8`.

```ts
export interface DatabaseDocumentReference  {
  collection: string;
  docId: string;
  path: string;
}
```

## documentReference

Root runtime export.

Evidence: `dist/src/database/references.d.ts:14`.

```ts
export declare function documentReference(collection: string, docId: string): DatabaseDocumentReference;
```

## parseDocumentReference

Root runtime export.

Evidence: `dist/src/database/references.d.ts:16`.

```ts
export declare function parseDocumentReference(path: string): DatabaseDocumentReference;
```
