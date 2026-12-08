import {
  QuotaExceededError,
  Superso,
  UploadError,
  resolveCloudinaryResourceType,
  type InitiateUploadRequest,
  type StorageEventHandler,
  type StorageFileEventHandler,
  type StorageProviderName,
  type UploadableFile,
} from "supersosdk";

export async function prepareBucket(sdk: Superso, name: string, provider: StorageProviderName) {
  const { bucket } = sdk.storage;
  const { data: created } = await bucket.create({ name, provider, visibility: "private" });
  const { data: available } = await bucket.list();
  const { data: metadata } = await bucket.get(created.id);
  const { data: updated } = await bucket.update(created.id, {
    description: "Project attachments",
    allowed_types: ["text/plain"],
  });
  return { metadata, updated, available };
}

export async function deleteBucket(sdk: Superso, bucketId: string) {
  return sdk.storage.bucket.delete(bucketId);
}

export async function uploadAttachment(
  sdk: Superso,
  bucketId: string,
  file: UploadableFile,
  filename: string,
) {
  try {
    const { data: uploaded } = await sdk.storage.file.upload(file, {
      bucketId,
      filename,
      path: "attachments",
      visibility: "private",
      metadata: { category: "document" },
      tags: ["project", "attachment"],
    });
    const { data: metadata } = await sdk.storage.file.get(uploaded.id);
    const { data: page } = await sdk.storage.file.list(bucketId, { limit: 25, offset: 0 });
    return { kind: "uploaded" as const, metadata, page };
  } catch (error) {
    if (error instanceof QuotaExceededError) return { kind: "quota" as const };
    if (error instanceof UploadError) return { kind: "upload-error" as const, status: error.status };
    throw error;
  }
}

export async function deleteAttachment(sdk: Superso, fileId: string) {
  return sdk.storage.file.delete(fileId);
}

export async function startUploadSession(sdk: Superso, request: InitiateUploadRequest) {
  const { data: session } = await sdk.storage.uploads.create(request);
  return session;
}

export async function readUploadSession(sdk: Superso, uploadId: string) {
  const { data: session } = await sdk.storage.uploads.status(uploadId);
  return session;
}

export function watchStorage(
  sdk: Superso,
  handlers: {
    uploaded: StorageFileEventHandler;
    deleted: StorageFileEventHandler;
    event: StorageEventHandler;
  },
): () => void {
  const stopUploaded = sdk.storage.onUploaded(handlers.uploaded);
  const stopDeleted = sdk.storage.onDeleted(handlers.deleted);
  const stopEvents = sdk.storage.subscribe(handlers.event);
  return () => {
    stopUploaded();
    stopDeleted();
    stopEvents();
  };
}

// Use when the owner is done with all storage realtime subscriptions on this SDK instance.
export function closeStorageConnection(sdk: Superso): void {
  sdk.storage.disconnectRealtime();
}

export function classifyCloudinaryFile(file: Blob) {
  return resolveCloudinaryResourceType(file.type);
}
