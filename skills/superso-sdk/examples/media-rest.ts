import type { Superso } from "supersosdk";

// Compile-only per-operation examples. Supply context-appropriate credentials and typed arguments.
// Each action is a separate function so importing this file makes no requests.

export function analyticsOperations(sdk: Superso) {
  return {
    overview: () => sdk.media.analytics.overview(),
  };
}

export function attendanceOperations(sdk: Superso) {
  return {
    summary: (sessionId: Parameters<Superso["media"]["attendance"]["summary"]>[0]) => sdk.media.attendance.summary(sessionId),
    events: (sessionId: Parameters<Superso["media"]["attendance"]["events"]>[0], params?: Parameters<Superso["media"]["attendance"]["events"]>[1]) => sdk.media.attendance.events(sessionId, params),
  };
}

export function breakoutRoomsOperations(sdk: Superso) {
  return {
    list: (sessionId: Parameters<Superso["media"]["breakoutRooms"]["list"]>[0]) => sdk.media.breakoutRooms.list(sessionId),
    get: (sessionId: Parameters<Superso["media"]["breakoutRooms"]["get"]>[0], roomId: Parameters<Superso["media"]["breakoutRooms"]["get"]>[1]) => sdk.media.breakoutRooms.get(sessionId, roomId),
    create: (sessionId: Parameters<Superso["media"]["breakoutRooms"]["create"]>[0], request: Parameters<Superso["media"]["breakoutRooms"]["create"]>[1]) => sdk.media.breakoutRooms.create(sessionId, request),
    update: (sessionId: Parameters<Superso["media"]["breakoutRooms"]["update"]>[0], roomId: Parameters<Superso["media"]["breakoutRooms"]["update"]>[1], request: Parameters<Superso["media"]["breakoutRooms"]["update"]>[2]) => sdk.media.breakoutRooms.update(sessionId, roomId, request),
    close: (sessionId: Parameters<Superso["media"]["breakoutRooms"]["close"]>[0], roomId: Parameters<Superso["media"]["breakoutRooms"]["close"]>[1]) => sdk.media.breakoutRooms.close(sessionId, roomId),
    closeAll: (sessionId: Parameters<Superso["media"]["breakoutRooms"]["closeAll"]>[0]) => sdk.media.breakoutRooms.closeAll(sessionId),
    remove: (sessionId: Parameters<Superso["media"]["breakoutRooms"]["remove"]>[0], roomId: Parameters<Superso["media"]["breakoutRooms"]["remove"]>[1]) => sdk.media.breakoutRooms.remove(sessionId, roomId),
    move: (sessionId: Parameters<Superso["media"]["breakoutRooms"]["move"]>[0], roomId: Parameters<Superso["media"]["breakoutRooms"]["move"]>[1], participantId: Parameters<Superso["media"]["breakoutRooms"]["move"]>[2]) => sdk.media.breakoutRooms.move(sessionId, roomId, participantId),
    returnToMain: (sessionId: Parameters<Superso["media"]["breakoutRooms"]["returnToMain"]>[0], participantId: Parameters<Superso["media"]["breakoutRooms"]["returnToMain"]>[1]) => sdk.media.breakoutRooms.returnToMain(sessionId, participantId),
  };
}

export function moderationOperations(sdk: Superso) {
  return {
    approveCamera: (sessionId: Parameters<Superso["media"]["moderation"]["approveCamera"]>[0], participantId: Parameters<Superso["media"]["moderation"]["approveCamera"]>[1], request?: Parameters<Superso["media"]["moderation"]["approveCamera"]>[2]) => sdk.media.moderation.approveCamera(sessionId, participantId, request),
    rejectCamera: (sessionId: Parameters<Superso["media"]["moderation"]["rejectCamera"]>[0], participantId: Parameters<Superso["media"]["moderation"]["rejectCamera"]>[1], request?: Parameters<Superso["media"]["moderation"]["rejectCamera"]>[2]) => sdk.media.moderation.rejectCamera(sessionId, participantId, request),
    revokeCamera: (sessionId: Parameters<Superso["media"]["moderation"]["revokeCamera"]>[0], participantId: Parameters<Superso["media"]["moderation"]["revokeCamera"]>[1], request?: Parameters<Superso["media"]["moderation"]["revokeCamera"]>[2]) => sdk.media.moderation.revokeCamera(sessionId, participantId, request),
    approveMicrophone: (sessionId: Parameters<Superso["media"]["moderation"]["approveMicrophone"]>[0], participantId: Parameters<Superso["media"]["moderation"]["approveMicrophone"]>[1], request?: Parameters<Superso["media"]["moderation"]["approveMicrophone"]>[2]) => sdk.media.moderation.approveMicrophone(sessionId, participantId, request),
    rejectMicrophone: (sessionId: Parameters<Superso["media"]["moderation"]["rejectMicrophone"]>[0], participantId: Parameters<Superso["media"]["moderation"]["rejectMicrophone"]>[1], request?: Parameters<Superso["media"]["moderation"]["rejectMicrophone"]>[2]) => sdk.media.moderation.rejectMicrophone(sessionId, participantId, request),
    revokeMicrophone: (sessionId: Parameters<Superso["media"]["moderation"]["revokeMicrophone"]>[0], participantId: Parameters<Superso["media"]["moderation"]["revokeMicrophone"]>[1], request?: Parameters<Superso["media"]["moderation"]["revokeMicrophone"]>[2]) => sdk.media.moderation.revokeMicrophone(sessionId, participantId, request),
    approveScreen: (sessionId: Parameters<Superso["media"]["moderation"]["approveScreen"]>[0], participantId: Parameters<Superso["media"]["moderation"]["approveScreen"]>[1], request?: Parameters<Superso["media"]["moderation"]["approveScreen"]>[2]) => sdk.media.moderation.approveScreen(sessionId, participantId, request),
    rejectScreen: (sessionId: Parameters<Superso["media"]["moderation"]["rejectScreen"]>[0], participantId: Parameters<Superso["media"]["moderation"]["rejectScreen"]>[1], request?: Parameters<Superso["media"]["moderation"]["rejectScreen"]>[2]) => sdk.media.moderation.rejectScreen(sessionId, participantId, request),
    revokeScreen: (sessionId: Parameters<Superso["media"]["moderation"]["revokeScreen"]>[0], participantId: Parameters<Superso["media"]["moderation"]["revokeScreen"]>[1], request?: Parameters<Superso["media"]["moderation"]["revokeScreen"]>[2]) => sdk.media.moderation.revokeScreen(sessionId, participantId, request),
    mute: (sessionId: Parameters<Superso["media"]["moderation"]["mute"]>[0], participantId: Parameters<Superso["media"]["moderation"]["mute"]>[1], request?: Parameters<Superso["media"]["moderation"]["mute"]>[2]) => sdk.media.moderation.mute(sessionId, participantId, request),
    unmute: (sessionId: Parameters<Superso["media"]["moderation"]["unmute"]>[0], participantId: Parameters<Superso["media"]["moderation"]["unmute"]>[1], request?: Parameters<Superso["media"]["moderation"]["unmute"]>[2]) => sdk.media.moderation.unmute(sessionId, participantId, request),
    forceMute: (sessionId: Parameters<Superso["media"]["moderation"]["forceMute"]>[0], participantId: Parameters<Superso["media"]["moderation"]["forceMute"]>[1], request?: Parameters<Superso["media"]["moderation"]["forceMute"]>[2]) => sdk.media.moderation.forceMute(sessionId, participantId, request),
    clearForceMute: (sessionId: Parameters<Superso["media"]["moderation"]["clearForceMute"]>[0], participantId: Parameters<Superso["media"]["moderation"]["clearForceMute"]>[1], request?: Parameters<Superso["media"]["moderation"]["clearForceMute"]>[2]) => sdk.media.moderation.clearForceMute(sessionId, participantId, request),
    hideVideo: (sessionId: Parameters<Superso["media"]["moderation"]["hideVideo"]>[0], participantId: Parameters<Superso["media"]["moderation"]["hideVideo"]>[1], request?: Parameters<Superso["media"]["moderation"]["hideVideo"]>[2]) => sdk.media.moderation.hideVideo(sessionId, participantId, request),
    showVideo: (sessionId: Parameters<Superso["media"]["moderation"]["showVideo"]>[0], participantId: Parameters<Superso["media"]["moderation"]["showVideo"]>[1], request?: Parameters<Superso["media"]["moderation"]["showVideo"]>[2]) => sdk.media.moderation.showVideo(sessionId, participantId, request),
    pin: (sessionId: Parameters<Superso["media"]["moderation"]["pin"]>[0], participantId: Parameters<Superso["media"]["moderation"]["pin"]>[1], request?: Parameters<Superso["media"]["moderation"]["pin"]>[2]) => sdk.media.moderation.pin(sessionId, participantId, request),
    unpin: (sessionId: Parameters<Superso["media"]["moderation"]["unpin"]>[0], participantId: Parameters<Superso["media"]["moderation"]["unpin"]>[1], request?: Parameters<Superso["media"]["moderation"]["unpin"]>[2]) => sdk.media.moderation.unpin(sessionId, participantId, request),
    spotlight: (sessionId: Parameters<Superso["media"]["moderation"]["spotlight"]>[0], participantId: Parameters<Superso["media"]["moderation"]["spotlight"]>[1], request?: Parameters<Superso["media"]["moderation"]["spotlight"]>[2]) => sdk.media.moderation.spotlight(sessionId, participantId, request),
    unspotlight: (sessionId: Parameters<Superso["media"]["moderation"]["unspotlight"]>[0], participantId: Parameters<Superso["media"]["moderation"]["unspotlight"]>[1], request?: Parameters<Superso["media"]["moderation"]["unspotlight"]>[2]) => sdk.media.moderation.unspotlight(sessionId, participantId, request),
    approveStageRequest: (sessionId: Parameters<Superso["media"]["moderation"]["approveStageRequest"]>[0], participantId: Parameters<Superso["media"]["moderation"]["approveStageRequest"]>[1], request?: Parameters<Superso["media"]["moderation"]["approveStageRequest"]>[2]) => sdk.media.moderation.approveStageRequest(sessionId, participantId, request),
    rejectStageRequest: (sessionId: Parameters<Superso["media"]["moderation"]["rejectStageRequest"]>[0], participantId: Parameters<Superso["media"]["moderation"]["rejectStageRequest"]>[1], request?: Parameters<Superso["media"]["moderation"]["rejectStageRequest"]>[2]) => sdk.media.moderation.rejectStageRequest(sessionId, participantId, request),
    inviteToStage: (sessionId: Parameters<Superso["media"]["moderation"]["inviteToStage"]>[0], participantId: Parameters<Superso["media"]["moderation"]["inviteToStage"]>[1], request?: Parameters<Superso["media"]["moderation"]["inviteToStage"]>[2]) => sdk.media.moderation.inviteToStage(sessionId, participantId, request),
    removeFromStage: (sessionId: Parameters<Superso["media"]["moderation"]["removeFromStage"]>[0], participantId: Parameters<Superso["media"]["moderation"]["removeFromStage"]>[1], request?: Parameters<Superso["media"]["moderation"]["removeFromStage"]>[2]) => sdk.media.moderation.removeFromStage(sessionId, participantId, request),
    promote: (sessionId: Parameters<Superso["media"]["moderation"]["promote"]>[0], participantId: Parameters<Superso["media"]["moderation"]["promote"]>[1], request?: Parameters<Superso["media"]["moderation"]["promote"]>[2]) => sdk.media.moderation.promote(sessionId, participantId, request),
    demote: (sessionId: Parameters<Superso["media"]["moderation"]["demote"]>[0], participantId: Parameters<Superso["media"]["moderation"]["demote"]>[1], request?: Parameters<Superso["media"]["moderation"]["demote"]>[2]) => sdk.media.moderation.demote(sessionId, participantId, request),
    assignRole: (sessionId: Parameters<Superso["media"]["moderation"]["assignRole"]>[0], participantId: Parameters<Superso["media"]["moderation"]["assignRole"]>[1], request: Parameters<Superso["media"]["moderation"]["assignRole"]>[2]) => sdk.media.moderation.assignRole(sessionId, participantId, request),
    kick: (sessionId: Parameters<Superso["media"]["moderation"]["kick"]>[0], participantId: Parameters<Superso["media"]["moderation"]["kick"]>[1], request?: Parameters<Superso["media"]["moderation"]["kick"]>[2]) => sdk.media.moderation.kick(sessionId, participantId, request),
    ban: (sessionId: Parameters<Superso["media"]["moderation"]["ban"]>[0], participantId: Parameters<Superso["media"]["moderation"]["ban"]>[1], request?: Parameters<Superso["media"]["moderation"]["ban"]>[2]) => sdk.media.moderation.ban(sessionId, participantId, request),
  };
}

export function participantsOperations(sdk: Superso) {
  return {
    list: (params?: Parameters<Superso["media"]["participants"]["list"]>[0]) => sdk.media.participants.list(params),
    get: (participantId: Parameters<Superso["media"]["participants"]["get"]>[0]) => sdk.media.participants.get(participantId),
    leave: (sessionId: Parameters<Superso["media"]["participants"]["leave"]>[0], participantId: Parameters<Superso["media"]["participants"]["leave"]>[1], options?: Parameters<Superso["media"]["participants"]["leave"]>[2]) => sdk.media.participants.leave(sessionId, participantId, options),
    updateMediaState: (sessionId: Parameters<Superso["media"]["participants"]["updateMediaState"]>[0], participantId: Parameters<Superso["media"]["participants"]["updateMediaState"]>[1], request: Parameters<Superso["media"]["participants"]["updateMediaState"]>[2], options?: Parameters<Superso["media"]["participants"]["updateMediaState"]>[3]) => sdk.media.participants.updateMediaState(sessionId, participantId, request, options),
  };
}

export function permissionsOperations(sdk: Superso) {
  return {
    requestStage: (sessionId: Parameters<Superso["media"]["permissions"]["requestStage"]>[0], participantId: Parameters<Superso["media"]["permissions"]["requestStage"]>[1], request?: Parameters<Superso["media"]["permissions"]["requestStage"]>[2], options?: Parameters<Superso["media"]["permissions"]["requestStage"]>[3]) => sdk.media.permissions.requestStage(sessionId, participantId, request, options),
    cancelStageRequest: (sessionId: Parameters<Superso["media"]["permissions"]["cancelStageRequest"]>[0], participantId: Parameters<Superso["media"]["permissions"]["cancelStageRequest"]>[1], options?: Parameters<Superso["media"]["permissions"]["cancelStageRequest"]>[2]) => sdk.media.permissions.cancelStageRequest(sessionId, participantId, options),
    acceptStageInvite: (sessionId: Parameters<Superso["media"]["permissions"]["acceptStageInvite"]>[0], participantId: Parameters<Superso["media"]["permissions"]["acceptStageInvite"]>[1], options?: Parameters<Superso["media"]["permissions"]["acceptStageInvite"]>[2]) => sdk.media.permissions.acceptStageInvite(sessionId, participantId, options),
    declineStageInvite: (sessionId: Parameters<Superso["media"]["permissions"]["declineStageInvite"]>[0], participantId: Parameters<Superso["media"]["permissions"]["declineStageInvite"]>[1], options?: Parameters<Superso["media"]["permissions"]["declineStageInvite"]>[2]) => sdk.media.permissions.declineStageInvite(sessionId, participantId, options),
    requestCamera: (sessionId: Parameters<Superso["media"]["permissions"]["requestCamera"]>[0], participantId: Parameters<Superso["media"]["permissions"]["requestCamera"]>[1], request?: Parameters<Superso["media"]["permissions"]["requestCamera"]>[2], options?: Parameters<Superso["media"]["permissions"]["requestCamera"]>[3]) => sdk.media.permissions.requestCamera(sessionId, participantId, request, options),
    requestMicrophone: (sessionId: Parameters<Superso["media"]["permissions"]["requestMicrophone"]>[0], participantId: Parameters<Superso["media"]["permissions"]["requestMicrophone"]>[1], request?: Parameters<Superso["media"]["permissions"]["requestMicrophone"]>[2], options?: Parameters<Superso["media"]["permissions"]["requestMicrophone"]>[3]) => sdk.media.permissions.requestMicrophone(sessionId, participantId, request, options),
    requestScreen: (sessionId: Parameters<Superso["media"]["permissions"]["requestScreen"]>[0], participantId: Parameters<Superso["media"]["permissions"]["requestScreen"]>[1], request?: Parameters<Superso["media"]["permissions"]["requestScreen"]>[2], options?: Parameters<Superso["media"]["permissions"]["requestScreen"]>[3]) => sdk.media.permissions.requestScreen(sessionId, participantId, request, options),
    cancelRequest: (sessionId: Parameters<Superso["media"]["permissions"]["cancelRequest"]>[0], participantId: Parameters<Superso["media"]["permissions"]["cancelRequest"]>[1], request: Parameters<Superso["media"]["permissions"]["cancelRequest"]>[2], options?: Parameters<Superso["media"]["permissions"]["cancelRequest"]>[3]) => sdk.media.permissions.cancelRequest(sessionId, participantId, request, options),
    stopScreenShare: (sessionId: Parameters<Superso["media"]["permissions"]["stopScreenShare"]>[0], participantId: Parameters<Superso["media"]["permissions"]["stopScreenShare"]>[1], options?: Parameters<Superso["media"]["permissions"]["stopScreenShare"]>[2]) => sdk.media.permissions.stopScreenShare(sessionId, participantId, options),
    listRequests: (sessionId: Parameters<Superso["media"]["permissions"]["listRequests"]>[0]) => sdk.media.permissions.listRequests(sessionId),
    audit: (sessionId: Parameters<Superso["media"]["permissions"]["audit"]>[0], params?: Parameters<Superso["media"]["permissions"]["audit"]>[1]) => sdk.media.permissions.audit(sessionId, params),
  };
}

export function sessionsOperations(sdk: Superso) {
  return {
    join: (sessionId: Parameters<Superso["media"]["sessions"]["join"]>[0], request?: Parameters<Superso["media"]["sessions"]["join"]>[1], options?: Parameters<Superso["media"]["sessions"]["join"]>[2]) => sdk.media.sessions.join(sessionId, request, options),
    list: (params?: Parameters<Superso["media"]["sessions"]["list"]>[0]) => sdk.media.sessions.list(params),
    create: (request: Parameters<Superso["media"]["sessions"]["create"]>[0]) => sdk.media.sessions.create(request),
    resolveJoinToken: (joinToken: Parameters<Superso["media"]["sessions"]["resolveJoinToken"]>[0]) => sdk.media.sessions.resolveJoinToken(joinToken),
    get: (sessionId: Parameters<Superso["media"]["sessions"]["get"]>[0]) => sdk.media.sessions.get(sessionId),
    update: (sessionId: Parameters<Superso["media"]["sessions"]["update"]>[0], request: Parameters<Superso["media"]["sessions"]["update"]>[1]) => sdk.media.sessions.update(sessionId, request),
    start: (sessionId: Parameters<Superso["media"]["sessions"]["start"]>[0]) => sdk.media.sessions.start(sessionId),
    end: (sessionId: Parameters<Superso["media"]["sessions"]["end"]>[0]) => sdk.media.sessions.end(sessionId),
    delete: (sessionId: Parameters<Superso["media"]["sessions"]["delete"]>[0]) => sdk.media.sessions.delete(sessionId),
    participants: (sessionId: Parameters<Superso["media"]["sessions"]["participants"]>[0], params?: Parameters<Superso["media"]["sessions"]["participants"]>[1]) => sdk.media.sessions.participants(sessionId, params),
    getParticipant: (sessionId: Parameters<Superso["media"]["sessions"]["getParticipant"]>[0], participantId: Parameters<Superso["media"]["sessions"]["getParticipant"]>[1]) => sdk.media.sessions.getParticipant(sessionId, participantId),
    timeline: (sessionId: Parameters<Superso["media"]["sessions"]["timeline"]>[0], params?: Parameters<Superso["media"]["sessions"]["timeline"]>[1]) => sdk.media.sessions.timeline(sessionId, params),
    tracks: (sessionId: Parameters<Superso["media"]["sessions"]["tracks"]>[0], params?: Parameters<Superso["media"]["sessions"]["tracks"]>[1]) => sdk.media.sessions.tracks(sessionId, params),
  };
}

export function voiceRoomsOperations(sdk: Superso) {
  return {
    join: (roomId: Parameters<Superso["media"]["voiceRooms"]["join"]>[0], request?: Parameters<Superso["media"]["voiceRooms"]["join"]>[1], options?: Parameters<Superso["media"]["voiceRooms"]["join"]>[2]) => sdk.media.voiceRooms.join(roomId, request, options),
    list: (params?: Parameters<Superso["media"]["voiceRooms"]["list"]>[0]) => sdk.media.voiceRooms.list(params),
    create: (request: Parameters<Superso["media"]["voiceRooms"]["create"]>[0]) => sdk.media.voiceRooms.create(request),
    get: (roomId: Parameters<Superso["media"]["voiceRooms"]["get"]>[0]) => sdk.media.voiceRooms.get(roomId),
    update: (roomId: Parameters<Superso["media"]["voiceRooms"]["update"]>[0], request: Parameters<Superso["media"]["voiceRooms"]["update"]>[1]) => sdk.media.voiceRooms.update(roomId, request),
    start: (roomId: Parameters<Superso["media"]["voiceRooms"]["start"]>[0]) => sdk.media.voiceRooms.start(roomId),
    end: (roomId: Parameters<Superso["media"]["voiceRooms"]["end"]>[0]) => sdk.media.voiceRooms.end(roomId),
    transferHost: (roomId: Parameters<Superso["media"]["voiceRooms"]["transferHost"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["transferHost"]>[1]) => sdk.media.voiceRooms.transferHost(roomId, participantId),
    participants: (roomId: Parameters<Superso["media"]["voiceRooms"]["participants"]>[0], params?: Parameters<Superso["media"]["voiceRooms"]["participants"]>[1]) => sdk.media.voiceRooms.participants(roomId, params),
    raiseHand: (roomId: Parameters<Superso["media"]["voiceRooms"]["raiseHand"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["raiseHand"]>[1], options?: Parameters<Superso["media"]["voiceRooms"]["raiseHand"]>[2]) => sdk.media.voiceRooms.raiseHand(roomId, participantId, options),
    lowerHand: (roomId: Parameters<Superso["media"]["voiceRooms"]["lowerHand"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["lowerHand"]>[1], options?: Parameters<Superso["media"]["voiceRooms"]["lowerHand"]>[2]) => sdk.media.voiceRooms.lowerHand(roomId, participantId, options),
    promote: (roomId: Parameters<Superso["media"]["voiceRooms"]["promote"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["promote"]>[1]) => sdk.media.voiceRooms.promote(roomId, participantId),
    demote: (roomId: Parameters<Superso["media"]["voiceRooms"]["demote"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["demote"]>[1]) => sdk.media.voiceRooms.demote(roomId, participantId),
    mute: (roomId: Parameters<Superso["media"]["voiceRooms"]["mute"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["mute"]>[1]) => sdk.media.voiceRooms.mute(roomId, participantId),
    unmute: (roomId: Parameters<Superso["media"]["voiceRooms"]["unmute"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["unmute"]>[1]) => sdk.media.voiceRooms.unmute(roomId, participantId),
    acceptHand: (roomId: Parameters<Superso["media"]["voiceRooms"]["acceptHand"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["acceptHand"]>[1]) => sdk.media.voiceRooms.acceptHand(roomId, participantId),
    rejectHand: (roomId: Parameters<Superso["media"]["voiceRooms"]["rejectHand"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["rejectHand"]>[1]) => sdk.media.voiceRooms.rejectHand(roomId, participantId),
    addModerator: (roomId: Parameters<Superso["media"]["voiceRooms"]["addModerator"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["addModerator"]>[1]) => sdk.media.voiceRooms.addModerator(roomId, participantId),
    removeModerator: (roomId: Parameters<Superso["media"]["voiceRooms"]["removeModerator"]>[0], participantId: Parameters<Superso["media"]["voiceRooms"]["removeModerator"]>[1]) => sdk.media.voiceRooms.removeModerator(roomId, participantId),
  };
}

export function settingsOperations(sdk: Superso) {
  return {
    get: () => sdk.media.settings.get(),
    update: (request: Parameters<Superso["media"]["settings"]["update"]>[0]) => sdk.media.settings.update(request),
  };
}

export function speakerQueueOperations(sdk: Superso) {
  return {
    list: (sessionId: Parameters<Superso["media"]["speakerQueue"]["list"]>[0]) => sdk.media.speakerQueue.list(sessionId),
    join: (sessionId: Parameters<Superso["media"]["speakerQueue"]["join"]>[0], participantId: Parameters<Superso["media"]["speakerQueue"]["join"]>[1], request?: Parameters<Superso["media"]["speakerQueue"]["join"]>[2], options?: Parameters<Superso["media"]["speakerQueue"]["join"]>[3]) => sdk.media.speakerQueue.join(sessionId, participantId, request, options),
    leave: (sessionId: Parameters<Superso["media"]["speakerQueue"]["leave"]>[0], participantId: Parameters<Superso["media"]["speakerQueue"]["leave"]>[1], options?: Parameters<Superso["media"]["speakerQueue"]["leave"]>[2]) => sdk.media.speakerQueue.leave(sessionId, participantId, options),
    promote: (sessionId: Parameters<Superso["media"]["speakerQueue"]["promote"]>[0], request?: Parameters<Superso["media"]["speakerQueue"]["promote"]>[1]) => sdk.media.speakerQueue.promote(sessionId, request),
    endTurn: (sessionId: Parameters<Superso["media"]["speakerQueue"]["endTurn"]>[0], entryId: Parameters<Superso["media"]["speakerQueue"]["endTurn"]>[1]) => sdk.media.speakerQueue.endTurn(sessionId, entryId),
    remove: (sessionId: Parameters<Superso["media"]["speakerQueue"]["remove"]>[0], entryId: Parameters<Superso["media"]["speakerQueue"]["remove"]>[1]) => sdk.media.speakerQueue.remove(sessionId, entryId),
    setPriority: (sessionId: Parameters<Superso["media"]["speakerQueue"]["setPriority"]>[0], entryId: Parameters<Superso["media"]["speakerQueue"]["setPriority"]>[1], priority: Parameters<Superso["media"]["speakerQueue"]["setPriority"]>[2]) => sdk.media.speakerQueue.setPriority(sessionId, entryId, priority),
  };
}

export function speakersOperations(sdk: Superso) {
  return {
    list: (sessionId: Parameters<Superso["media"]["speakers"]["list"]>[0]) => sdk.media.speakers.list(sessionId),
  };
}

export function telemetryOperations(sdk: Superso) {
  return {
    push: (participantId: Parameters<Superso["media"]["telemetry"]["push"]>[0], payload: Parameters<Superso["media"]["telemetry"]["push"]>[1], options?: Parameters<Superso["media"]["telemetry"]["push"]>[2]) => sdk.media.telemetry.push(participantId, payload, options),
  };
}

export function usageOperations(sdk: Superso) {
  return {
    get: (days?: Parameters<Superso["media"]["usage"]["get"]>[0]) => sdk.media.usage.get(days),
  };
}

export function waitingRoomOperations(sdk: Superso) {
  return {
    queue: (sessionId: Parameters<Superso["media"]["waitingRoom"]["queue"]>[0]) => sdk.media.waitingRoom.queue(sessionId),
    status: (sessionId: Parameters<Superso["media"]["waitingRoom"]["status"]>[0], entryId: Parameters<Superso["media"]["waitingRoom"]["status"]>[1], options?: Parameters<Superso["media"]["waitingRoom"]["status"]>[2]) => sdk.media.waitingRoom.status(sessionId, entryId, options),
    admitAll: (sessionId: Parameters<Superso["media"]["waitingRoom"]["admitAll"]>[0]) => sdk.media.waitingRoom.admitAll(sessionId),
    admit: (sessionId: Parameters<Superso["media"]["waitingRoom"]["admit"]>[0], entryId: Parameters<Superso["media"]["waitingRoom"]["admit"]>[1], request?: Parameters<Superso["media"]["waitingRoom"]["admit"]>[2]) => sdk.media.waitingRoom.admit(sessionId, entryId, request),
    reject: (sessionId: Parameters<Superso["media"]["waitingRoom"]["reject"]>[0], entryId: Parameters<Superso["media"]["waitingRoom"]["reject"]>[1], request?: Parameters<Superso["media"]["waitingRoom"]["reject"]>[2]) => sdk.media.waitingRoom.reject(sessionId, entryId, request),
    ban: (sessionId: Parameters<Superso["media"]["waitingRoom"]["ban"]>[0], entryId: Parameters<Superso["media"]["waitingRoom"]["ban"]>[1], request?: Parameters<Superso["media"]["waitingRoom"]["ban"]>[2]) => sdk.media.waitingRoom.ban(sessionId, entryId, request),
  };
}

export function publisherPermissionOperations(sdk: Superso) {
  return {
    requestCamera: (...args: Parameters<Superso["media"]["publishers"]["requestCamera"]>) =>
      sdk.media.publishers.requestCamera(...args),
    requestMicrophone: (...args: Parameters<Superso["media"]["publishers"]["requestMicrophone"]>) =>
      sdk.media.publishers.requestMicrophone(...args),
    requestScreen: (...args: Parameters<Superso["media"]["publishers"]["requestScreen"]>) =>
      sdk.media.publishers.requestScreen(...args),
    stopScreenShare: (...args: Parameters<Superso["media"]["publishers"]["stopScreenShare"]>) =>
      sdk.media.publishers.stopScreenShare(...args),
  };
}
