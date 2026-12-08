import {
  Superso,
  DocumentNotFoundError,
  PermissionDeniedError,
  documentReference,
  executeCount,
  executeExists,
  executeQuery,
  increment,
  parseDocumentReference,
  serverTimestamp,
  type SupersoConfigOptions,
  type WhereFilter,
} from "supersosdk";

export function createDatabaseSdk(options: SupersoConfigOptions): Superso {
  return new Superso(options);
}

export async function provisionCollection(sdk: Superso, path: string, parentPath?: string) {
  const { collections } = sdk.database;
  const { data: created } = await collections.create({
    path,
    name: "Tasks",
    ...(parentPath === undefined ? {} : { parent_path: parentPath }),
  });
  const { data: metadata } = await collections.get(created.path);
  const { data: renamed } = await collections.rename(created.path, "Team tasks");
  const { data: siblings } = await collections.list(parentPath);
  return { metadata, renamed, siblings };
}

export async function removeCollection(sdk: Superso, path: string) {
  return sdk.database.collections.delete(path);
}

export async function taskLifecycle(sdk: Superso, collection: string) {
  const { documents } = sdk.database;
  const { data: created } = await documents.create(collection, {
    title: "Review draft",
    status: "open",
    created_at: serverTimestamp(),
    attempts: 0,
  });
  const ref = documentReference(collection, created.doc_id);
  const { docId } = parseDocumentReference(ref.path);

  await documents.set(collection, docId, { title: "Review draft", status: "open", attempts: 0 });
  await documents.update(collection, docId, { attempts: increment(1) });
  await documents.patch(collection, docId, { status: "done" });
  const { data: stored } = await documents.get(collection, docId);
  const existsBeforeDelete = await documents.exists(collection, docId);
  await documents.delete(collection, docId);
  const { data: restored } = await documents.restore(collection, docId);
  const { data: page } = await documents.list(collection, { limit: 20, offset: 0 });
  return { existsBeforeDelete, stored, restored, page };
}

export async function queryTasks(sdk: Superso, collection: string, after?: string) {
  const db = sdk.database;
  const where: WhereFilter[] = [{ field: "status", op: "==", value: "open" }];
  const query = db.collection(collection)
    .where("status", "==", "open")
    .orderBy("created_at", "desc")
    .select(["title", "created_at"])
    .limit(20);
  if (after === undefined) {
    query.offset(0);
  } else {
    query.startAfter(after);
  }
  const { data: page } = await query.get();
  const { data: flatCount } = await db.count(collection, where);
  const { data: flatExists } = await db.exists(collection, where);
  const { data: rawPage } = await db.query(query.toQuery());
  const { data: fluentCount } = await db.collection(collection).where("status", "==", "open").count();
  const { data: fluentExists } = await db.collection(collection).where("status", "==", "open").exists();
  return { page, rawPage, flatCount, flatExists, fluentCount, fluentExists };
}

export async function diagnoseTasks(sdk: Superso, collection: string, firstDocId: string) {
  const db = sdk.database;
  const query = db.collection(collection).startAt(firstDocId).distinct("status").explain().toQuery();
  const { data: planPage } = await executeQuery(db.client, query);
  const { data: count } = await executeCount(db.client, { collection });
  const { data: exists } = await executeExists(db.client, { collection });
  return { planPage, count, exists };
}

export async function writeTaskBatch(
  sdk: Superso,
  collection: string,
  ids: { replace: string; merge: string; remove: string },
) {
  const batch = sdk.database.batch()
    .create(collection, { title: "New task", status: "open" })
    .update(collection, ids.replace, { title: "New title", status: "open" })
    .patch(collection, ids.merge, { attempts: increment(1) })
    .delete(collection, ids.remove);
  const queued = batch.size();
  const { data: result } = await batch.commit();
  return { queued, succeeded: result.succeeded, failed: result.failed, errors: result.errors };
}

export async function importTasks(sdk: Superso, collection: string, existingDocId: string) {
  const { data: result } = await sdk.database.bulkUpsert(collection, [
    { doc_id: existingDocId, data: { title: "Replace existing", status: "open" } },
    { data: { title: "Server-generated ID", status: "open" } },
  ]);
  return result;
}

export async function findTask(sdk: Superso, collection: string, docId: string) {
  try {
    return { kind: "found" as const, document: (await sdk.database.documents.get(collection, docId)).data };
  } catch (error) {
    if (error instanceof DocumentNotFoundError) return { kind: "missing" as const };
    if (error instanceof PermissionDeniedError) return { kind: "denied" as const };
    throw error;
  }
}
