import {
  Superso,
  type DatabaseEventPayload,
  type EventFrame,
  type PresenceFrame,
  type SupersoConfigOptions,
} from "supersosdk";

// Call with the target project's configuration. This recipe does not run on import.
export async function openRealtimeChat(
  options: SupersoConfigOptions,
  onMessage: (data: unknown) => void,
  onPresence: (frame: PresenceFrame) => void,
  onError: (error: unknown) => void,
) {
  const sdk = new Superso(options);
  const { realtime } = sdk;
  const chat = "broadcast/chat";
  const lobby = "presence/lobby";
  const handleEvent = (frame: EventFrame) => {
    if (frame.channel === chat && frame.event === "message.sent") {
      onMessage(frame.data);
    }
  };
  const handlePresence = (frame: PresenceFrame) => {
    if (frame.channel === lobby) onPresence(frame);
  };

  const subscribe = async () => {
    await realtime.subscribe(chat);
    await realtime.subscribe(lobby);
    await realtime.online(lobby, { page: "chat" });
  };

  // Register once the initial setup succeeds. Future handshakes need fresh subscriptions.
  const restoreSubscriptions = () => {
    void subscribe().catch(onError);
  };
  const disconnect = () => {
    realtime.off("connected", restoreSubscriptions);
    realtime.off("event", handleEvent);
    realtime.off("presence", handlePresence);
    realtime.off("error", onError);
    realtime.disconnect();
  };

  realtime.on("event", handleEvent);
  realtime.on("presence", handlePresence);
  realtime.on("error", onError);
  try {
    await realtime.connect();
    await subscribe();
    await realtime.ping();
    realtime.on("connected", restoreSubscriptions);
  } catch (error) {
    disconnect();
    throw error;
  }

  return {
    publish: (text: string) => realtime.publish(chat, "message.sent", { text }),
    broadcast: (text: string) => realtime.broadcast(chat, "message.sent", { text }),
    send: (text: string) => realtime.send(chat, "message.sent", { text }),
    away: () => realtime.away(lobby),
    busy: () => realtime.busy(lobby),
    invisible: () => realtime.invisible(lobby),
    setPresence: (displayName: string) =>
      realtime.setPresence(lobby, "online", { displayName }),
    getPresence: () => realtime.getPresence(lobby),
    subscriptions: () => realtime.subscriptions(),
    disconnect,
  };
}

// The caller owns connection setup/teardown. For private documents, verify backend
// ownership authorization for subscription and delivery; filtering frames here is not privacy.
export async function watchDocumentUpdates(
  sdk: Superso,
  collection: string,
  docId: string,
  handler: (data: unknown) => void,
) {
  const { realtime } = sdk;
  const document = realtime.database.document(collection, docId);
  const onEvent = (frame: EventFrame) => {
    if (frame.channel === document.channel && frame.event === "database.document.updated") {
      handler(frame.data);
    }
  };
  await realtime.waitUntilConnected();
  realtime.on("event", onEvent);
  try {
    await document.subscribe();
  } catch (error) {
    realtime.off("event", onEvent);
    throw error;
  }
  return async () => {
    realtime.off("event", onEvent);
    if (realtime.isConnected()) await document.unsubscribe();
  };
}

// Use the database convenience handler when its lifetime is the SDK instance's lifetime.
export async function watchNewDocuments(
  sdk: Superso,
  collection: string,
  onCreated: (payload: DatabaseEventPayload) => void,
) {
  const handle = sdk.realtime.database.collection(collection);
  handle.document.created(onCreated);
  await handle.subscribe();
  return handle;
}

export function realtimeRest(options: SupersoConfigOptions) {
  const { rest } = new Superso(options).realtime;
  return {
    publish: (text: string) => rest.publish({
      channel: "broadcast/chat",
      event: "message.sent",
      data: { text },
    }),
    broadcast: (text: string) => rest.broadcast({
      channel: "broadcast/chat",
      event: "message.sent",
      data: { text },
    }),
    presence: () => rest.presence("presence/lobby"),
  };
}
