import { AuthenticationError, Superso, type LoginRequest, type SupersoConfigOptions } from "supersosdk";

export function openWorkspace(options: SupersoConfigOptions) {
  const sdk = new Superso(options);
  return {
    async readAsUser(credentials: LoginRequest, collection: string) {
      try {
        const signedIn = await sdk.auth.login(credentials);
        if (!signedIn.success) throw new Error(signedIn.message);
        // A query filter does not enforce private ownership. The backend must
        // authorize this user for this collection/documents and realtime channel.
        const result = await sdk.database.collection(collection).limit(20).get();
        if (!result.success) throw new Error(result.message);
        return { kind: "ok" as const, data: result.data };
      } catch (error) {
        if (error instanceof AuthenticationError) return { kind: "unauthenticated" as const };
        throw error;
      }
    },
    async endSession() {
      try {
        return await sdk.auth.logout();
      } finally {
        sdk.clearAccessToken();
        sdk.clearRefreshToken();
        sdk.realtime.disconnect();
        sdk.media.disconnectRealtime();
        sdk.storage.disconnectRealtime();
      }
    },
  };
}
