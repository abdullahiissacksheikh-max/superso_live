// Generated from shipped declarations. See scripts/render.py.
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// GET /media/sessions/:sessionId/attendance/events
Future<ApiResponse<MediaPage<MediaResource>>> mediaAttendanceModuleEvents(
  MediaAttendanceModule receiver,
  String sessionId, {
  int? limit,
  int? offset,
}) =>
    receiver.events(sessionId, limit: limit, offset: offset);

/// GET /media/sessions/:sessionId/attendance
Future<ApiResponse<List<MediaResource>>> mediaAttendanceModuleSummary(
        MediaAttendanceModule receiver, String sessionId) =>
    receiver.summary(sessionId);

/// POST /media/sessions/:sessionId/breakout-rooms/:roomId/close
Future<ApiResponse<void>> mediaBreakoutRoomsModuleClose(
        MediaBreakoutRoomsModule receiver, String sessionId, String roomId) =>
    receiver.close(sessionId, roomId);

/// POST /media/sessions/:sessionId/breakout-rooms/close-all
Future<ApiResponse<int>> mediaBreakoutRoomsModuleCloseAll(
        MediaBreakoutRoomsModule receiver, String sessionId) =>
    receiver.closeAll(sessionId);

/// POST /media/sessions/:sessionId/breakout-rooms
Future<ApiResponse<MediaBreakoutRoom>> mediaBreakoutRoomsModuleCreate(
  MediaBreakoutRoomsModule receiver,
  String sessionId, {
  required String title,
}) =>
    receiver.create(sessionId, title: title);

/// DELETE /media/sessions/:sessionId/breakout-rooms/:roomId
Future<ApiResponse<void>> mediaBreakoutRoomsModuleDelete(
        MediaBreakoutRoomsModule receiver, String sessionId, String roomId) =>
    receiver.delete(sessionId, roomId);

/// GET /media/sessions/:sessionId/breakout-rooms/:roomId
Future<ApiResponse<MediaBreakoutRoom>> mediaBreakoutRoomsModuleGet(
        MediaBreakoutRoomsModule receiver, String sessionId, String roomId) =>
    receiver.get(sessionId, roomId);

/// GET /media/sessions/:sessionId/breakout-rooms
Future<ApiResponse<List<MediaBreakoutRoom>>> mediaBreakoutRoomsModuleList(
        MediaBreakoutRoomsModule receiver, String sessionId) =>
    receiver.list(sessionId);

/// POST /media/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move
Future<ApiResponse<MediaResource>> mediaBreakoutRoomsModuleMove(
  MediaBreakoutRoomsModule receiver,
  String sessionId,
  String roomId,
  String participantId,
) =>
    receiver.move(sessionId, roomId, participantId);

/// POST /media/sessions/:sessionId/breakout-rooms/participants/:participantId/return
Future<ApiResponse<void>> mediaBreakoutRoomsModuleReturnToMain(
  MediaBreakoutRoomsModule receiver,
  String sessionId,
  String participantId,
) =>
    receiver.returnToMain(sessionId, participantId);

/// PATCH /media/sessions/:sessionId/breakout-rooms/:roomId
Future<ApiResponse<MediaBreakoutRoom>> mediaBreakoutRoomsModuleUpdate(
  MediaBreakoutRoomsModule receiver,
  String sessionId,
  String roomId, {
  required String title,
}) =>
    receiver.update(sessionId, roomId, title: title);

/// POST /media/sessions/:sessionId/participants/:participantId/approve-camera
Future<ApiResponse<MediaParticipant>> mediaModerationModuleApproveCamera(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.approveCamera(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/approve-microphone
Future<ApiResponse<MediaParticipant>> mediaModerationModuleApproveMicrophone(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.approveMicrophone(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/approve-screen
Future<ApiResponse<MediaParticipant>> mediaModerationModuleApproveScreen(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.approveScreen(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/approve-stage
Future<ApiResponse<MediaParticipant>> mediaModerationModuleApproveStageRequest(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.approveStageRequest(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/assign-role
Future<ApiResponse<MediaParticipant>> mediaModerationModuleAssignRole(
  MediaModerationModule receiver,
  String sessionId,
  String participantId,
  ClassroomRole role, {
  String? reason,
}) =>
    receiver.assignRole(sessionId, participantId, role, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/ban
Future<ApiResponse<MediaParticipant>> mediaModerationModuleBan(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.ban(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/clear-force-mute
Future<ApiResponse<MediaParticipant>> mediaModerationModuleClearForceMute(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.clearForceMute(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/demote
Future<ApiResponse<MediaParticipant>> mediaModerationModuleDemote(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.demote(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/force-mute
Future<ApiResponse<MediaParticipant>> mediaModerationModuleForceMute(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.forceMute(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/hide-video
Future<ApiResponse<MediaParticipant>> mediaModerationModuleHideVideo(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.hideVideo(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/invite-to-stage
Future<ApiResponse<MediaParticipant>> mediaModerationModuleInviteToStage(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.inviteToStage(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/kick
Future<ApiResponse<MediaParticipant>> mediaModerationModuleKick(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.kick(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/mute
Future<ApiResponse<MediaParticipant>> mediaModerationModuleMute(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.mute(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/pin
Future<ApiResponse<MediaParticipant>> mediaModerationModulePin(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.pin(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/promote
Future<ApiResponse<MediaParticipant>> mediaModerationModulePromote(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.promote(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/reject-camera
Future<ApiResponse<MediaParticipant>> mediaModerationModuleRejectCamera(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.rejectCamera(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/reject-microphone
Future<ApiResponse<MediaParticipant>> mediaModerationModuleRejectMicrophone(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.rejectMicrophone(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/reject-screen
Future<ApiResponse<MediaParticipant>> mediaModerationModuleRejectScreen(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.rejectScreen(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/reject-stage
Future<ApiResponse<MediaParticipant>> mediaModerationModuleRejectStageRequest(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.rejectStageRequest(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/remove-from-stage
Future<ApiResponse<MediaParticipant>> mediaModerationModuleRemoveFromStage(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.removeFromStage(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/revoke-camera
Future<ApiResponse<MediaParticipant>> mediaModerationModuleRevokeCamera(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.revokeCamera(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/revoke-microphone
Future<ApiResponse<MediaParticipant>> mediaModerationModuleRevokeMicrophone(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.revokeMicrophone(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/revoke-screen
Future<ApiResponse<MediaParticipant>> mediaModerationModuleRevokeScreen(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.revokeScreen(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/show-video
Future<ApiResponse<MediaParticipant>> mediaModerationModuleShowVideo(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.showVideo(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/spotlight
Future<ApiResponse<MediaParticipant>> mediaModerationModuleSpotlight(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.spotlight(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/unmute
Future<ApiResponse<MediaParticipant>> mediaModerationModuleUnmute(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.unmute(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/unpin
Future<ApiResponse<MediaParticipant>> mediaModerationModuleUnpin(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.unpin(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/participants/:participantId/unspotlight
Future<ApiResponse<MediaParticipant>> mediaModerationModuleUnspotlight(
        MediaModerationModule receiver, String sessionId, String participantId,
        {String? reason}) =>
    receiver.unspotlight(sessionId, participantId, reason: reason);

/// POST /media/sessions/:sessionId/e2ee/keys
Future<ApiResponse<E2EEKey>> mediaModuleAnnounceE2EEKey(
  MediaModule receiver,
  String sessionId, {
  required int epoch,
  required String publicKey,
  String algorithm = 'x25519',
}) =>
    receiver.announceE2EEKey(sessionId,
        epoch: epoch, publicKey: publicKey, algorithm: algorithm);

/// DELETE /media/sessions/:sessionId/ai-jobs/:jobId
Future<ApiResponse<void>> mediaModuleCancelAIJob(
        MediaModule receiver, String sessionId, String jobId) =>
    receiver.cancelAIJob(sessionId, jobId);

/// POST /media/sessions/:sessionId/rtmp-sources
Future<ApiResponse<RtmpSource>> mediaModuleCreateRtmpSource(
  MediaModule receiver,
  String sessionId, {
  required String name,
}) =>
    receiver.createRtmpSource(sessionId, name: name);

/// DELETE /media/sessions/:sessionId/rtmp-sources/:sourceId
Future<ApiResponse<void>> mediaModuleDeleteRtmpSource(
  MediaModule receiver,
  String sessionId,
  String sourceId,
) =>
    receiver.deleteRtmpSource(sessionId, sourceId);

/// POST /media/sessions/:sessionId/sip/dial
Future<ApiResponse<SipLeg>> mediaModuleDialOut(
  MediaModule receiver,
  String sessionId, {
  required String phoneNumber,
  String? displayName,
  String provider = 'internal',
}) =>
    receiver.dialOut(sessionId,
        phoneNumber: phoneNumber, displayName: displayName, provider: provider);

/// GET /media/sessions/:sessionId/ai-jobs/:jobId
Future<ApiResponse<AIJob>> mediaModuleGetAIJob(
        MediaModule receiver, String sessionId, String jobId) =>
    receiver.getAIJob(sessionId, jobId);

/// GET /media/capabilities
Future<ApiResponse<MediaCapabilitiesResponse>> mediaModuleGetCapabilities(
        MediaModule receiver) =>
    receiver.getCapabilities();

/// GET /media/settings
Future<ApiResponse<MediaSettings>> mediaModuleGetSettings(
        MediaModule receiver) =>
    receiver.getSettings();

/// DELETE /media/sessions/:sessionId/sip/legs/:legId
Future<ApiResponse<void>> mediaModuleHangupSipLeg(
        MediaModule receiver, String sessionId, String legId) =>
    receiver.hangupSipLeg(sessionId, legId);

/// GET /media/sessions/:sessionId/ai-jobs
Future<ApiResponse<List<AIJob>>> mediaModuleListAIJobs(
        MediaModule receiver, String sessionId) =>
    receiver.listAIJobs(sessionId);

/// GET /media/sessions/:sessionId/e2ee/keys
Future<ApiResponse<List<E2EEKey>>> mediaModuleListE2EEKeys(
        MediaModule receiver, String sessionId) =>
    receiver.listE2EEKeys(sessionId);

/// GET /media/regions
Future<ApiResponse<List<MediaRegion>>> mediaModuleListRegions(
        MediaModule receiver) =>
    receiver.listRegions();

/// GET /media/sessions/:sessionId/rtmp-sources
Future<ApiResponse<List<RtmpSource>>> mediaModuleListRtmpSources(
        MediaModule receiver, String sessionId) =>
    receiver.listRtmpSources(sessionId);

/// GET /media/sessions/:sessionId/sip/legs
Future<ApiResponse<List<SipLeg>>> mediaModuleListSipLegs(
        MediaModule receiver, String sessionId) =>
    receiver.listSipLegs(sessionId);

/// GET /media/overview
Future<ApiResponse<MediaResource>> mediaModuleOverview(MediaModule receiver) =>
    receiver.overview();

/// POST /media/sessions/:sessionId/ai-jobs/:jobId/process
Future<ApiResponse<AIJob>> mediaModuleProcessAIJob(MediaModule receiver,
        String sessionId, String jobId, String transcript) =>
    receiver.processAIJob(sessionId, jobId, transcript);

/// POST /media/sessions/:sessionId/rtmp-sources/:sourceId/regenerate-key
Future<ApiResponse<RtmpSource>> mediaModuleRegenerateStreamKey(
  MediaModule receiver,
  String sessionId,
  String sourceId,
) =>
    receiver.regenerateStreamKey(sessionId, sourceId);

/// POST /media/sessions/:sessionId/ai-jobs
Future<ApiResponse<AIJob>> mediaModuleRequestAIJob(
  MediaModule receiver,
  String sessionId, {
  required String purpose,
  String provider = 'internal',
}) =>
    receiver.requestAIJob(sessionId, purpose: purpose, provider: provider);

/// PUT /media/settings
Future<ApiResponse<MediaSettings>> mediaModuleUpdateSettings(
  MediaModule receiver, {
  bool? enabled,
  int? maxSessions,
  int? maxPublishersPerSession,
  int? maxParticipantsPerSession,
  int? maxSessionDurationSec,
  int? connectionTimeoutSec,
  bool? voiceRoomsEnabled,
  bool? webrtcEnabled,
  List<String>? stunUrls,
  bool? turnEnabled,
  String? turnUrl,
  String? turnUsername,
  String? turnCredential,
  int? maxVideoBitrateKbps,
  int? maxAudioBitrateKbps,
  String? defaultResolution,
  int? defaultFps,
  bool? noiseSuppression,
  bool? echoCancellation,
  bool? waitingRoomDefault,
  bool? screenShareDefault,
  bool? moderationEnabled,
  bool? analyticsEnabled,
  bool? auditEnabled,
}) =>
    receiver.updateSettings(
        enabled: enabled,
        maxSessions: maxSessions,
        maxPublishersPerSession: maxPublishersPerSession,
        maxParticipantsPerSession: maxParticipantsPerSession,
        maxSessionDurationSec: maxSessionDurationSec,
        connectionTimeoutSec: connectionTimeoutSec,
        voiceRoomsEnabled: voiceRoomsEnabled,
        webrtcEnabled: webrtcEnabled,
        stunUrls: stunUrls,
        turnEnabled: turnEnabled,
        turnUrl: turnUrl,
        turnUsername: turnUsername,
        turnCredential: turnCredential,
        maxVideoBitrateKbps: maxVideoBitrateKbps,
        maxAudioBitrateKbps: maxAudioBitrateKbps,
        defaultResolution: defaultResolution,
        defaultFps: defaultFps,
        noiseSuppression: noiseSuppression,
        echoCancellation: echoCancellation,
        waitingRoomDefault: waitingRoomDefault,
        screenShareDefault: screenShareDefault,
        moderationEnabled: moderationEnabled,
        analyticsEnabled: analyticsEnabled,
        auditEnabled: auditEnabled);

/// GET /media/usage
Future<ApiResponse<List<MediaResource>>> mediaModuleUsage(MediaModule receiver,
        {int? days}) =>
    receiver.usage(days: days);

/// GET /media/participants/:participantId
Future<ApiResponse<MediaParticipantDetail>> mediaParticipantsModuleGet(
        MediaParticipantsModule receiver, String participantId) =>
    receiver.get(participantId);

/// GET /media/participants
Future<ApiResponse<MediaParticipantList>> mediaParticipantsModuleList(
  MediaParticipantsModule receiver, {
  String? status,
  bool? publishersOnly,
  bool? isPublisher,
  String? voiceRole,
  int? limit,
  int? offset,
}) =>
    receiver.list(
        status: status,
        publishersOnly: publishersOnly,
        isPublisher: isPublisher,
        voiceRole: voiceRole,
        limit: limit,
        offset: offset);

/// PATCH /media/participants/:participantId/telemetry
Future<ApiResponse<MediaParticipant?>> mediaParticipantsModulePushTelemetry(
  MediaParticipantsModule receiver,
  String participantId, {
  int? bitrateKbps,
  double? packetLossPct,
  int? rttMs,
  double? jitterMs,
  String? networkType,
  String? iceState,
  String? dtlsState,
  String? participantToken,
}) =>
    receiver.pushTelemetry(participantId,
        bitrateKbps: bitrateKbps,
        packetLossPct: packetLossPct,
        rttMs: rttMs,
        jitterMs: jitterMs,
        networkType: networkType,
        iceState: iceState,
        dtlsState: dtlsState,
        participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/accept-call
Future<ApiResponse<MediaSelfServiceResult>> mediaPermissionsModuleAcceptCall(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
    receiver.acceptCall(sessionId, participantId,
        participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/accept-stage-invite
Future<ApiResponse<MediaSelfServiceResult>>
    mediaPermissionsModuleAcceptStageInvite(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
        receiver.acceptStageInvite(sessionId, participantId,
            participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/accept-succession
Future<ApiResponse<MediaSelfServiceResult>>
    mediaPermissionsModuleAcceptSuccession(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
        receiver.acceptSuccession(sessionId, participantId,
            participantToken: participantToken);

/// GET /media/sessions/:sessionId/permission-audit
Future<ApiResponse<MediaPage<MediaResource>>> mediaPermissionsModuleAudit(
  MediaPermissionsModule receiver,
  String sessionId, {
  int? limit,
  int? offset,
}) =>
    receiver.audit(sessionId, limit: limit, offset: offset);

/// POST /media/sessions/:sessionId/participants/:participantId/cancel-request
Future<ApiResponse<MediaSelfServiceResult>> mediaPermissionsModuleCancelRequest(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId,
  MediaRequestType requestType, {
  String? participantToken,
}) =>
    receiver.cancelRequest(sessionId, participantId, requestType,
        participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/cancel-stage-request
Future<ApiResponse<MediaSelfServiceResult>>
    mediaPermissionsModuleCancelStageRequest(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
        receiver.cancelStageRequest(sessionId, participantId,
            participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/decline-call
Future<ApiResponse<MediaSelfServiceResult>> mediaPermissionsModuleDeclineCall(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
    receiver.declineCall(sessionId, participantId,
        participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/decline-stage-invite
Future<ApiResponse<MediaSelfServiceResult>>
    mediaPermissionsModuleDeclineStageInvite(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
        receiver.declineStageInvite(sessionId, participantId,
            participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/decline-succession
Future<ApiResponse<MediaSelfServiceResult>>
    mediaPermissionsModuleDeclineSuccession(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
        receiver.declineSuccession(sessionId, participantId,
            participantToken: participantToken);

/// GET /media/sessions/:sessionId/permission-requests
Future<ApiResponse<List<PermissionRequest>>> mediaPermissionsModuleListRequests(
        MediaPermissionsModule receiver, String sessionId) =>
    receiver.listRequests(sessionId);

/// POST /media/sessions/:sessionId/participants/:participantId/request-camera
Future<ApiResponse<MediaSelfServiceResult>> mediaPermissionsModuleRequestCamera(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? reason,
  String? participantToken,
}) =>
    receiver.requestCamera(sessionId, participantId,
        reason: reason, participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/request-microphone
Future<ApiResponse<MediaSelfServiceResult>>
    mediaPermissionsModuleRequestMicrophone(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? reason,
  String? participantToken,
}) =>
        receiver.requestMicrophone(sessionId, participantId,
            reason: reason, participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/request-screen
Future<ApiResponse<MediaSelfServiceResult>> mediaPermissionsModuleRequestScreen(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? reason,
  String? participantToken,
}) =>
    receiver.requestScreen(sessionId, participantId,
        reason: reason, participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/request-stage
Future<ApiResponse<MediaSelfServiceResult>> mediaPermissionsModuleRequestStage(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? reason,
  String? participantToken,
}) =>
    receiver.requestStage(sessionId, participantId,
        reason: reason, participantToken: participantToken);

/// POST /media/sessions/:sessionId/participants/:participantId/stop-screen-share
Future<ApiResponse<MediaSelfServiceResult>>
    mediaPermissionsModuleStopScreenShare(
  MediaPermissionsModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
        receiver.stopScreenShare(sessionId, participantId,
            participantToken: participantToken);

/// GET /media/sessions/by-join-token
Future<ApiResponse<MediaJoinTokenResolution>> mediaSessionsModuleByJoinToken(
        MediaSessionsModule receiver, String joinToken) =>
    receiver.byJoinToken(joinToken);

/// DELETE /media/sessions/:sessionId
Future<ApiResponse<MediaSession>> mediaSessionsModuleCancel(
        MediaSessionsModule receiver, String sessionId) =>
    receiver.cancel(sessionId);

/// POST /media/sessions/:sessionId/jobs/:jobId/cancel
Future<ApiResponse<ProcessingJob>> mediaSessionsModuleCancelJob(
        MediaSessionsModule receiver, String sessionId, String jobId) =>
    receiver.cancelJob(sessionId, jobId);

/// POST /media/sessions
Future<ApiResponse<MediaSession>> mediaSessionsModuleCreate(
  MediaSessionsModule receiver, {
  required String title,
  String? description,
  String? type,
  String? visibility,
  String? password,
  String? sessionMode,
  int? maxPublishers,
  int? maxParticipants,
  bool? waitingRoom,
  bool? screenShareEnabled,
  bool? guestAllowed,
  bool? attendanceEnabled,
  bool? allowSelfUnmute,
  int? hostLeaveTimeoutSec,
  String? topic,
  String? scheduledAt,
  String? expiresAt,
  Map<String, dynamic>? metadata,
  String? hostUserId,
  List<String>? inviteSubjects,
  int? callRingDeadlineSec,
}) =>
    receiver.create(
        title: title,
        description: description,
        type: type,
        visibility: visibility,
        password: password,
        sessionMode: sessionMode,
        maxPublishers: maxPublishers,
        maxParticipants: maxParticipants,
        waitingRoom: waitingRoom,
        screenShareEnabled: screenShareEnabled,
        guestAllowed: guestAllowed,
        attendanceEnabled: attendanceEnabled,
        allowSelfUnmute: allowSelfUnmute,
        hostLeaveTimeoutSec: hostLeaveTimeoutSec,
        topic: topic,
        scheduledAt: scheduledAt,
        expiresAt: expiresAt,
        metadata: metadata,
        hostUserId: hostUserId,
        inviteSubjects: inviteSubjects,
        callRingDeadlineSec: callRingDeadlineSec);

/// POST /media/sessions/:sessionId/jobs
Future<ApiResponse<ProcessingJob>> mediaSessionsModuleCreateJob(
  MediaSessionsModule receiver,
  String sessionId,
  Map<String, dynamic> body,
) =>
    receiver.createJob(sessionId, body);

/// DELETE /media/sessions/:sessionId/jobs/:jobId
Future<ApiResponse<void>> mediaSessionsModuleDeleteJob(
        MediaSessionsModule receiver, String sessionId, String jobId) =>
    receiver.deleteJob(sessionId, jobId);

/// POST /media/sessions/:sessionId/end
Future<ApiResponse<MediaSession>> mediaSessionsModuleEnd(
        MediaSessionsModule receiver, String sessionId) =>
    receiver.end(sessionId);

/// GET /media/sessions/:sessionId
Future<ApiResponse<MediaSession>> mediaSessionsModuleGet(
        MediaSessionsModule receiver, String sessionId) =>
    receiver.get(sessionId);

/// GET /media/sessions/:sessionId/consent
Future<ApiResponse<RecordingConsent>> mediaSessionsModuleGetConsent(
        MediaSessionsModule receiver, String sessionId,
        {String? participantId}) =>
    receiver.getConsent(sessionId, participantId: participantId);

/// GET /media/sessions/:sessionId/jobs/:jobId
Future<ApiResponse<ProcessingJob>> mediaSessionsModuleGetJob(
        MediaSessionsModule receiver, String sessionId, String jobId) =>
    receiver.getJob(sessionId, jobId);

/// GET /media/sessions/:sessionId/participants/:participantId
Future<ApiResponse<MediaParticipant>> mediaSessionsModuleGetParticipant(
  MediaSessionsModule receiver,
  String sessionId,
  String participantId,
) =>
    receiver.getParticipant(sessionId, participantId);

/// GET /media/sessions/:sessionId/placement
Future<ApiResponse<SessionPlacement>> mediaSessionsModuleGetPlacement(
        MediaSessionsModule receiver, String sessionId) =>
    receiver.getPlacement(sessionId);

/// POST /media/sessions/:sessionId/leases
Future<ApiResponse<ViewerLease>> mediaSessionsModuleIssueViewerLease(
  MediaSessionsModule receiver,
  String sessionId,
  Map<String, dynamic> body, {
  String? participantToken,
}) =>
    receiver.issueViewerLease(sessionId, body,
        participantToken: participantToken);

/// POST /media/sessions/:sessionId/join
Future<ApiResponse<MediaJoinResult>> mediaSessionsModuleJoin(
  MediaSessionsModule receiver,
  String sessionId, {
  String? displayName,
  String? password,
  String? joinToken,
  String? participantToken,
  bool resume = true,
  String? platform,
  String? sdkVersion,
  String? appVersion,
  String? networkType,
}) =>
    receiver.join(sessionId,
        displayName: displayName,
        password: password,
        joinToken: joinToken,
        participantToken: participantToken,
        resume: resume,
        platform: platform,
        sdkVersion: sdkVersion,
        appVersion: appVersion,
        networkType: networkType);

/// POST /media/sessions/:sessionId/participants/:participantId/leave
Future<ApiResponse<void>> mediaSessionsModuleLeave(
  MediaSessionsModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
    receiver.leave(sessionId, participantId,
        participantToken: participantToken);

/// GET /media/sessions
Future<ApiResponse<MediaSessionList>> mediaSessionsModuleList(
  MediaSessionsModule receiver, {
  String? status,
  bool? voiceRoom,
  int? limit,
  int? offset,
}) =>
    receiver.list(
        status: status, voiceRoom: voiceRoom, limit: limit, offset: offset);

/// GET /media/sessions/:sessionId/jobs
Future<ApiResponse<List<ProcessingJob>>> mediaSessionsModuleListJobs(
        MediaSessionsModule receiver, String sessionId) =>
    receiver.listJobs(sessionId);

/// GET /media/sessions/:sessionId/participants
Future<ApiResponse<MediaParticipantList>> mediaSessionsModuleParticipants(
  MediaSessionsModule receiver,
  String sessionId, {
  String? status,
  bool? publishersOnly,
  bool? isPublisher,
  String? voiceRole,
  int? limit,
  int? offset,
}) =>
    receiver.participants(sessionId,
        status: status,
        publishersOnly: publishersOnly,
        isPublisher: isPublisher,
        voiceRole: voiceRole,
        limit: limit,
        offset: offset);

/// POST /media/sessions/:sessionId/recording/pause
Future<ApiResponse<void>> mediaSessionsModulePauseRecording(
        MediaSessionsModule receiver, String sessionId,
        {String? breakoutRoomId}) =>
    receiver.pauseRecording(sessionId, breakoutRoomId: breakoutRoomId);

/// GET /media/sessions/:sessionId/recording
Future<ApiResponse<RecordingStatus>> mediaSessionsModuleRecordingDetails(
        MediaSessionsModule receiver, String sessionId,
        {String? breakoutRoomId}) =>
    receiver.recordingDetails(sessionId, breakoutRoomId: breakoutRoomId);

/// GET /media/sessions/:sessionId/recording
Future<ApiResponse<bool>> mediaSessionsModuleRecordingStatus(
        MediaSessionsModule receiver, String sessionId,
        {String? breakoutRoomId}) =>
    receiver.recordingStatus(sessionId, breakoutRoomId: breakoutRoomId);

/// POST /media/leases/:leaseToken/renew
Future<ApiResponse<ViewerLease>> mediaSessionsModuleRenewViewerLease(
        MediaSessionsModule receiver, String leaseToken) =>
    receiver.renewViewerLease(leaseToken);

/// POST /media/sessions/:sessionId/recording/resume
Future<ApiResponse<void>> mediaSessionsModuleResumeRecording(
        MediaSessionsModule receiver, String sessionId,
        {String? breakoutRoomId}) =>
    receiver.resumeRecording(sessionId, breakoutRoomId: breakoutRoomId);

/// POST /media/leases/:leaseToken/revoke
Future<ApiResponse<void>> mediaSessionsModuleRevokeViewerLease(
        MediaSessionsModule receiver, String leaseToken) =>
    receiver.revokeViewerLease(leaseToken);

/// PUT /media/sessions/:sessionId/consent
Future<ApiResponse<RecordingConsent>> mediaSessionsModuleSetConsent(
  MediaSessionsModule receiver,
  String sessionId,
  Map<String, dynamic> body,
) =>
    receiver.setConsent(sessionId, body);

/// GET /media/sessions/:sessionId/speakers
Future<ApiResponse<List<MediaParticipant>>> mediaSessionsModuleSpeakers(
        MediaSessionsModule receiver, String sessionId) =>
    receiver.speakers(sessionId);

/// POST /media/sessions/:sessionId/start
Future<ApiResponse<MediaSession>> mediaSessionsModuleStart(
        MediaSessionsModule receiver, String sessionId) =>
    receiver.start(sessionId);

/// POST /media/sessions/:sessionId/recording/start
Future<ApiResponse<void>> mediaSessionsModuleStartRecording(
        MediaSessionsModule receiver, String sessionId,
        {String? breakoutRoomId}) =>
    receiver.startRecording(sessionId, breakoutRoomId: breakoutRoomId);

/// POST /media/sessions/:sessionId/recording/stop
Future<ApiResponse<ProcessingJob>> mediaSessionsModuleStopRecording(
        MediaSessionsModule receiver, String sessionId,
        {String? breakoutRoomId}) =>
    receiver.stopRecording(sessionId, breakoutRoomId: breakoutRoomId);

/// GET /media/leases/:leaseToken/stream
Future<ApiResponse<ViewerLease>> mediaSessionsModuleStreamDelivery(
        MediaSessionsModule receiver, String leaseToken) =>
    receiver.streamDelivery(leaseToken);

/// GET /media/sessions/:sessionId/timeline
Future<ApiResponse<MediaPage<MediaResource>>> mediaSessionsModuleTimeline(
  MediaSessionsModule receiver,
  String sessionId, {
  int? limit,
  int? offset,
}) =>
    receiver.timeline(sessionId, limit: limit, offset: offset);

/// GET /media/sessions/:sessionId/tracks
Future<ApiResponse<MediaPage<MediaResource>>> mediaSessionsModuleTracks(
  MediaSessionsModule receiver,
  String sessionId, {
  int? limit,
  int? offset,
}) =>
    receiver.tracks(sessionId, limit: limit, offset: offset);

/// PATCH /media/sessions/:sessionId
Future<ApiResponse<MediaSession>> mediaSessionsModuleUpdate(
  MediaSessionsModule receiver,
  String sessionId, {
  String? title,
  String? description,
  String? topic,
  bool? roomLocked,
  bool? waitingRoom,
  bool? guestAllowed,
  bool? screenShareEnabled,
  bool? allowSelfUnmute,
  int? maxPublishers,
  int? maxParticipants,
  int? hostLeaveTimeoutSec,
}) =>
    receiver.update(sessionId,
        title: title,
        description: description,
        topic: topic,
        roomLocked: roomLocked,
        waitingRoom: waitingRoom,
        guestAllowed: guestAllowed,
        screenShareEnabled: screenShareEnabled,
        allowSelfUnmute: allowSelfUnmute,
        maxPublishers: maxPublishers,
        maxParticipants: maxParticipants,
        hostLeaveTimeoutSec: hostLeaveTimeoutSec);

/// PATCH /media/sessions/:sessionId/participants/:participantId/media-state
Future<ApiResponse<MediaParticipant>> mediaSessionsModuleUpdateMediaState(
  MediaSessionsModule receiver,
  String sessionId,
  String participantId, {
  bool? cameraEnabled,
  bool? microphoneEnabled,
  bool? screenShareActive,
  String? participantToken,
}) =>
    receiver.updateMediaState(sessionId, participantId,
        cameraEnabled: cameraEnabled,
        microphoneEnabled: microphoneEnabled,
        screenShareActive: screenShareActive,
        participantToken: participantToken);

/// POST /media/sessions/:sessionId/speaker-queue/entries/:entryId/end
Future<ApiResponse<void>> mediaSpeakerQueueModuleEndTurn(
        MediaSpeakerQueueModule receiver, String sessionId, String entryId) =>
    receiver.endTurn(sessionId, entryId);

/// POST /media/sessions/:sessionId/speaker-queue
Future<ApiResponse<MediaSpeakerQueueEntry>> mediaSpeakerQueueModuleJoin(
  MediaSpeakerQueueModule receiver,
  String sessionId,
  String participantId, {
  String? reason,
  String? participantToken,
}) =>
    receiver.join(sessionId, participantId,
        reason: reason, participantToken: participantToken);

/// DELETE /media/sessions/:sessionId/speaker-queue/:participantId
Future<ApiResponse<void>> mediaSpeakerQueueModuleLeave(
  MediaSpeakerQueueModule receiver,
  String sessionId,
  String participantId, {
  String? participantToken,
}) =>
    receiver.leave(sessionId, participantId,
        participantToken: participantToken);

/// GET /media/sessions/:sessionId/speaker-queue
Future<ApiResponse<MediaSpeakerQueue>> mediaSpeakerQueueModuleList(
        MediaSpeakerQueueModule receiver, String sessionId) =>
    receiver.list(sessionId);

/// POST /media/sessions/:sessionId/speaker-queue/promote
Future<ApiResponse<MediaSpeakerQueueEntry>> mediaSpeakerQueueModulePromote(
  MediaSpeakerQueueModule receiver,
  String sessionId, {
  String? entryId,
}) =>
    receiver.promote(sessionId, entryId: entryId);

/// DELETE /media/sessions/:sessionId/speaker-queue/entries/:entryId
Future<ApiResponse<void>> mediaSpeakerQueueModuleRemove(
        MediaSpeakerQueueModule receiver, String sessionId, String entryId) =>
    receiver.remove(sessionId, entryId);

/// PATCH /media/sessions/:sessionId/speaker-queue/entries/:entryId/priority
Future<ApiResponse<void>> mediaSpeakerQueueModuleSetPriority(
  MediaSpeakerQueueModule receiver,
  String sessionId,
  String entryId,
  int priority,
) =>
    receiver.setPriority(sessionId, entryId, priority);

/// POST /media/voice-rooms/:roomId/participants/:participantId/accept-hand
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleAcceptHand(
        MediaVoiceRoomsModule receiver, String roomId, String participantId) =>
    receiver.acceptHand(roomId, participantId);

/// POST /media/voice-rooms/:roomId/participants/:participantId/add-moderator
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleAddModerator(
        MediaVoiceRoomsModule receiver, String roomId, String participantId) =>
    receiver.addModerator(roomId, participantId);

/// POST /media/voice-rooms
Future<ApiResponse<MediaSession>> mediaVoiceRoomsModuleCreate(
  MediaVoiceRoomsModule receiver, {
  required String title,
  String? description,
  String? visibility,
  String? password,
  String? roomType,
  bool? allowListenersToSpeak,
  bool? requireHandRaise,
  int? maxParticipants,
  bool? waitingRoom,
  bool? guestAllowed,
  String? topic,
  String? scheduledAt,
  String? expiresAt,
  String? hostUserId,
}) =>
    receiver.create(
        title: title,
        description: description,
        visibility: visibility,
        password: password,
        roomType: roomType,
        allowListenersToSpeak: allowListenersToSpeak,
        requireHandRaise: requireHandRaise,
        maxParticipants: maxParticipants,
        waitingRoom: waitingRoom,
        guestAllowed: guestAllowed,
        topic: topic,
        scheduledAt: scheduledAt,
        expiresAt: expiresAt,
        hostUserId: hostUserId);

/// POST /media/voice-rooms/:roomId/participants/:participantId/demote
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleDemote(
        MediaVoiceRoomsModule receiver, String roomId, String participantId) =>
    receiver.demote(roomId, participantId);

/// POST /media/voice-rooms/:roomId/end
Future<ApiResponse<MediaSession>> mediaVoiceRoomsModuleEnd(
        MediaVoiceRoomsModule receiver, String roomId) =>
    receiver.end(roomId);

/// GET /media/voice-rooms/:roomId
Future<ApiResponse<MediaSession>> mediaVoiceRoomsModuleGet(
        MediaVoiceRoomsModule receiver, String roomId) =>
    receiver.get(roomId);

/// POST /media/voice-rooms/:roomId/join
Future<ApiResponse<MediaJoinResult>> mediaVoiceRoomsModuleJoin(
  MediaVoiceRoomsModule receiver,
  String roomId, {
  String? displayName,
  String? password,
  String? joinToken,
  String? participantToken,
  bool resume = true,
  String? platform,
  String? sdkVersion,
  String? appVersion,
  String? networkType,
}) =>
    receiver.join(roomId,
        displayName: displayName,
        password: password,
        joinToken: joinToken,
        participantToken: participantToken,
        resume: resume,
        platform: platform,
        sdkVersion: sdkVersion,
        appVersion: appVersion,
        networkType: networkType);

/// GET /media/voice-rooms
Future<ApiResponse<MediaSessionList>> mediaVoiceRoomsModuleList(
  MediaVoiceRoomsModule receiver, {
  String? status,
  int? limit,
  int? offset,
}) =>
    receiver.list(status: status, limit: limit, offset: offset);

/// POST /media/voice-rooms/:roomId/participants/:participantId/lower-hand
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleLowerHand(
  MediaVoiceRoomsModule receiver,
  String roomId,
  String participantId, {
  String? participantToken,
}) =>
    receiver.lowerHand(roomId, participantId,
        participantToken: participantToken);

/// POST /media/voice-rooms/:roomId/participants/:participantId/mute
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleMute(
        MediaVoiceRoomsModule receiver, String roomId, String participantId) =>
    receiver.mute(roomId, participantId);

/// GET /media/voice-rooms/:roomId/participants
Future<ApiResponse<MediaParticipantList>> mediaVoiceRoomsModuleParticipants(
  MediaVoiceRoomsModule receiver,
  String roomId, {
  String? status,
  bool? publishersOnly,
  bool? isPublisher,
  String? voiceRole,
  int? limit,
  int? offset,
}) =>
    receiver.participants(roomId,
        status: status,
        publishersOnly: publishersOnly,
        isPublisher: isPublisher,
        voiceRole: voiceRole,
        limit: limit,
        offset: offset);

/// POST /media/voice-rooms/:roomId/participants/:participantId/promote
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModulePromote(
        MediaVoiceRoomsModule receiver, String roomId, String participantId) =>
    receiver.promote(roomId, participantId);

/// POST /media/voice-rooms/:roomId/participants/:participantId/raise-hand
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleRaiseHand(
  MediaVoiceRoomsModule receiver,
  String roomId,
  String participantId, {
  String? participantToken,
}) =>
    receiver.raiseHand(roomId, participantId,
        participantToken: participantToken);

/// POST /media/voice-rooms/:roomId/participants/:participantId/reject-hand
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleRejectHand(
        MediaVoiceRoomsModule receiver, String roomId, String participantId) =>
    receiver.rejectHand(roomId, participantId);

/// POST /media/voice-rooms/:roomId/participants/:participantId/remove-moderator
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleRemoveModerator(
        MediaVoiceRoomsModule receiver, String roomId, String participantId) =>
    receiver.removeModerator(roomId, participantId);

/// POST /media/voice-rooms/:roomId/start
Future<ApiResponse<MediaSession>> mediaVoiceRoomsModuleStart(
        MediaVoiceRoomsModule receiver, String roomId) =>
    receiver.start(roomId);

/// POST /media/voice-rooms/:roomId/transfer-host
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleTransferHost(
  MediaVoiceRoomsModule receiver,
  String roomId,
  String participantId,
) =>
    receiver.transferHost(roomId, participantId);

/// POST /media/voice-rooms/:roomId/participants/:participantId/unmute
Future<ApiResponse<MediaParticipant>> mediaVoiceRoomsModuleUnmute(
        MediaVoiceRoomsModule receiver, String roomId, String participantId) =>
    receiver.unmute(roomId, participantId);

/// PATCH /media/voice-rooms/:roomId
Future<ApiResponse<MediaSession>> mediaVoiceRoomsModuleUpdate(
  MediaVoiceRoomsModule receiver,
  String roomId, {
  String? title,
  String? description,
  String? topic,
  String? roomType,
  bool? allowListenersToSpeak,
  bool? requireHandRaise,
  bool? roomLocked,
}) =>
    receiver.update(roomId,
        title: title,
        description: description,
        topic: topic,
        roomType: roomType,
        allowListenersToSpeak: allowListenersToSpeak,
        requireHandRaise: requireHandRaise,
        roomLocked: roomLocked);

/// POST /media/sessions/:sessionId/waiting-room/:entryId/admit
Future<ApiResponse<MediaWaitingEntry>> mediaWaitingRoomModuleAdmit(
  MediaWaitingRoomModule receiver,
  String sessionId,
  String entryId, {
  String? reason,
}) =>
    receiver.admit(sessionId, entryId, reason: reason);

/// POST /media/sessions/:sessionId/waiting-room/admit-all
Future<ApiResponse<int>> mediaWaitingRoomModuleAdmitAll(
        MediaWaitingRoomModule receiver, String sessionId) =>
    receiver.admitAll(sessionId);

/// POST /media/sessions/:sessionId/waiting-room/:entryId/ban
Future<ApiResponse<MediaWaitingEntry>> mediaWaitingRoomModuleBan(
  MediaWaitingRoomModule receiver,
  String sessionId,
  String entryId, {
  String? reason,
}) =>
    receiver.ban(sessionId, entryId, reason: reason);

/// GET /media/sessions/:sessionId/waiting-room/queue
Future<ApiResponse<List<MediaWaitingEntry>>> mediaWaitingRoomModuleQueue(
        MediaWaitingRoomModule receiver, String sessionId) =>
    receiver.queue(sessionId);

/// POST /media/sessions/:sessionId/waiting-room/:entryId/reject
Future<ApiResponse<MediaWaitingEntry>> mediaWaitingRoomModuleReject(
  MediaWaitingRoomModule receiver,
  String sessionId,
  String entryId, {
  String? reason,
}) =>
    receiver.reject(sessionId, entryId, reason: reason);

/// GET /media/sessions/:sessionId/waiting-room/:entryId
Future<ApiResponse<MediaWaitingEntry>> mediaWaitingRoomModuleStatus(
  MediaWaitingRoomModule receiver,
  String sessionId,
  String entryId, {
  String? participantToken,
}) =>
    receiver.status(sessionId, entryId, participantToken: participantToken);
