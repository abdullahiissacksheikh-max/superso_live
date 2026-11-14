# Complete page inventory

Source of truth is [AppRoutes.tsx](../frontend/src/routes/AppRoutes.tsx) at baseline `aed3d5b`. The register below contains 101 URL entries, including redirect-only entries and the wildcard fallback. Path parameters retain their source names. Group headings specify the shared layout, persona, source-observed issue, redesign direction and accessibility baseline for each row. Each row adds its page source, directly imported local dependencies, a task family and its acceptance checkpoint. Dependency lists are limited to direct imports. Confirm transitive hooks, requests, error states and actions in Phase 0 before modifying presentation.

Across all pages preserve existing labels, essential actions, loading and error states. Verify 320px reflow, keyboard access, selected state, focus visibility and no page-level overflow. Tables and code may scroll locally. Detailed checks are in [20](20-TESTING-AND-VISUAL-REGRESSION.md).

## Entry and fallback

Visitor or owner during setup, under AuthLayout where applicable. Keep branding, auth transitions, keyboard form access and deep-link fallback.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/admin/setup` | [OwnerSetup](../frontend/src/pages/auth/OwnerSetup.tsx) | `Input`, `Button`, `api` | ENTRY · High. Retain setup availability, proof and one-time submit; test setup guard and denied state. |
| `/login` | [Login](../frontend/src/pages/auth/Login.tsx) | `Input`, `LoginPresentation`, `websiteSettings`, `Button`, `auth.service`, `authStore`; calls `websiteSettingsService.publicConfig`, `authService.login` | ENTRY · High. Retain authentication submission, session restore, error display and role redirect; test all configured layouts. |
| `/register` | Redirect to `/login`; see route registrar. | Router redirects and inherited guards. | ENTRY · High. Preserve final URL, replace/history behavior and role guard. |
## Administration

Platform owner in AdminArea. Source uses separate admin and Website Settings styles. Align page headings, status and control groups. Preserve owner guards and mobile form reachability.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/admin` | [AdminOverview](../frontend/src/pages/admin/AdminArea.tsx) | `websiteSettings`, `Button`, `Input`, `authStore`, `ThemeContext`, `developer-access.service`; route params; calls `service.stats` | ADMIN · Medium. Retain dashboard metrics and global developer access control; test confirmation and both gate states. |
| `/admin/website-settings` | [WebsiteSettingsPage](../frontend/src/pages/admin/WebsiteSettingsPage.tsx) | `Button`, `Input`, `Modal`, `LoginPresentation`, `websiteSettings`; calls `websiteSettingsService.get`, `websiteSettingsService.upload`, `websiteSettingsService.save`, `websiteSettingsService.publish`, `websiteSettingsService.discard`, `websiteSettingsService.restore` | ADMIN · High. Retain each branding asset, draft/publish/discard/restore and preview; test revision conflicts and failed replacement. |
| `/admin/developers` | [DeveloperList](../frontend/src/pages/admin/AdminArea.tsx) | `websiteSettings`, `Button`, `Input`, `authStore`, `ThemeContext`, `developer-access.service`; route params; calls `service.list` | ADMIN · High. Retain search, filter, pagination and detail links; test empty and disabled accounts. |
| `/admin/developers/new` | [DeveloperCreate](../frontend/src/pages/admin/AdminArea.tsx) | `websiteSettings`, `Button`, `Input`, `authStore`, `ThemeContext`, `developer-access.service`; route params; calls `service.create` | ADMIN · High. Retain required fields and validation; test rejection and successful return flow. |
| `/admin/developers/:developerId` | [DeveloperDetail](../frontend/src/pages/admin/AdminArea.tsx) | `websiteSettings`, `Button`, `Input`, `authStore`, `ThemeContext`, `developer-access.service`; route params; calls `service.get`, `service.audit`, `service.update`, `service.status`, `service.resetPassword`, `service.deactivate` | ADMIN · High. Retain profile editing, role restrictions, password and access lifecycle; test pending and denied actions. |
## Dashboard and account

Developer working from the dashboard or account form. Source uses inline layout and page-specific toolbar treatment. Keep the actions in existing order and bring related filters and feedback together.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard` | [Dashboard](../frontend/src/pages/dashboard/Dashboard.tsx) | `useProjects`, `ProjectCard`, `CreateProjectModal`, `EditProjectModal`, `DeleteProjectModal`, `ArchiveProjectModal`, `projectLifecycle` | DASH · Medium. Retain search, filters, creation, edit, archive/restore and confirmed deletion; test populated and empty results. |
| `/dashboard/profile` | [Profile](../frontend/src/pages/dashboard/Profile.tsx) | `authStore`, `admin.service`; calls `adminService.updateProfile` | DASH · Medium. Retain profile edits and avatar upload; test saved values and failed image update. |
| `/dashboard/change-password` | [ChangePassword](../frontend/src/pages/dashboard/ChangePassword.tsx) | `auth.service`, `admin.service`, `authStore`; calls `adminService.changePassword`, `authService.me` | DASH · Medium. Retain forced and voluntary flows, validation and session transition; test both paths. |
| `/dashboard/delete-account` | [DeleteAccount](../frontend/src/pages/dashboard/DeleteAccount.tsx) | `admin.service`, `authStore`, `Modal`; calls `adminService.deleteAccount` | DASH · High. Retain password/confirmation and error/redirect path; use disposable account only. |
## Project shell and summary

Developer in ProjectLayout. Source uses a fixed sidebar and inline styles. Keep identity, environment and status visible and improve content width and keyboard navigation.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id` | Redirect to `overview`; see route registrar. | Router redirects and inherited guards. | WORK · High. Preserve final URL, replace/history behavior and role guard. |
| `/dashboard/projects/:id/overview` | [ProjectOverview](../frontend/src/pages/projects/ProjectOverview.tsx) | Local state or inherited route context; project outlet context | WORK · Medium. Retain description and all six metadata fields with null fallback; test archived and long-name records. |
| `/dashboard/projects/:id/analytics` | [ProjectAnalytics](../frontend/src/pages/projects/analytics/ProjectAnalytics.tsx) | `analytics.service`, `Skeleton`; project outlet context; calls `analyticsService.overview`, `analyticsService.activity` | WORK · Medium. Retain date range, source selectors, chart units and errors; test no-data and populated selections. |
| `/dashboard/projects/:id/api-keys` | [ProjectApiKeys](../frontend/src/pages/projects/ProjectApiKeys.tsx) | `useApiKeys`, `ApiKeyCard`, `CreateApiKeyModal`, `ApiKeyRevealModal`, `EditApiKeyModal`, `RotateApiKeyModal`, `DeleteApiKeyModal`; project outlet context | WORK · High. Retain create, copy, rotate and available lifecycle controls; test exact copy and secret clearing. |
| `/dashboard/projects/:id/settings` | [ProjectSettings](../frontend/src/pages/projects/ProjectSettings.tsx) | `project.service`, `ArchiveProjectModal`, `DeleteProjectModal`; project outlet context; calls `projectService.update`, `projectService.archive`, `projectService.restore`, `projectService.delete`, `projectService.getById` | WORK · High. Retain all editable fields plus archive/restore and current destructive actions; test confirmation. |
| `/dashboard/projects/:id/auth` | Redirect to `users`; see route registrar. | Router redirects and inherited guards. | WORK · High. Preserve final URL, replace/history behavior and role guard. |
## Auth

Developer identity operator, within ProjectLayout and its module tabs. Inspect dense technical controls, wide data and tab overflow. Use user tables and scoped forms as appropriate. Protect role, project scope, user status and provider configuration. Ensure keyboard access and preserve scroll scope.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/auth/users` | [AuthUsers](../frontend/src/pages/projects/auth/AuthUsers.tsx) | `auth-module.service`, `AddUserModal`; route params; calls `authUserService.list`, `authUserService.create`, `authUserService.disable`, `authUserService.enable`, `authUserService.delete` | DEV-AUTH · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/auth/users/:userId` | [AuthUserDetail](../frontend/src/pages/projects/auth/AuthUserDetail.tsx) | `auth-module.service`; route params; calls `authUserService.get`, `authUserService.enable`, `authUserService.disable`, `authUserService.delete`, `authUserService.getSessions`, `authUserService.revokeSession`, `authUserService.getDevices`, `authUserService.untrustDevice` | DEV-AUTH · High. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/auth/providers` | [AuthProviders](../frontend/src/pages/projects/auth/AuthProviders.tsx) | `ProviderCard`, `EmailProviderModal`, `GoogleProviderModal`, `FacebookProviderModal`, `PhoneProviderModal`, `auth-module.service`; route params; calls `authProviderService.list`, `authIntegrationService.list`, `authProviderService.upsertEmail`, `authProviderService.upsertGoogle`, `authProviderService.upsertFacebook`, `authProviderService.upsertPhone` | DEV-AUTH · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
| `/dashboard/projects/:id/auth/integrations` | [AuthIntegrations](../frontend/src/pages/projects/auth/AuthIntegrations.tsx) | `auth-module.service`, `ResendIntegrationModal`, `AfricasTalkingIntegrationModal`, `HormuudIntegrationModal`, `GoogleIntegrationModal`, `FacebookIntegrationModal`; route params; calls `authIntegrationService.list`, `authIntegrationService.upsertResend`, `authIntegrationService.upsertAfricasTalking`, `authIntegrationService.upsertHormuud`, `authIntegrationService.upsertGoogle`, `authIntegrationService.upsertFacebook` | DEV-AUTH · Medium. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
| `/dashboard/projects/:id/auth/templates` | [AuthTemplates](../frontend/src/pages/projects/auth/AuthTemplates.tsx) | `auth-module.service`, `AuthPanel`; route params; calls `authTemplateService.list`, `authIntegrationService.list`, `authTemplateService.upsert` | DEV-AUTH · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/auth/usage` | [AuthUsage](../frontend/src/pages/projects/auth/AuthUsage.tsx) | `auth-module.service`; route params; calls `authUsageService.get` | DEV-AUTH · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/auth/settings` | [AuthSettingsPage](../frontend/src/pages/projects/auth/AuthSettings.tsx) | `auth-module.service`; route params; calls `authSettingsService.get`, `authSettingsService.update`, `authSecurityPolicyService.get`, `authSecurityPolicyService.update`, `authOTPPolicyService.get`, `authOTPPolicyService.update`, `authNotificationPolicyService.listAll`, `authNotificationPolicyService.update` | DEV-AUTH · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
## Project shell and summary

Developer in ProjectLayout. Source uses a fixed sidebar and inline styles. Keep identity, environment and status visible and improve content width and keyboard navigation.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/database` | Redirect to `overview`; see route registrar. | Router redirects and inherited guards. | WORK · High. Preserve final URL, replace/history behavior and role guard. |
## Database

Data operator, within ProjectLayout and its module tabs. Inspect dense technical controls, wide data and tab overflow. Use split browser, table or structured editor as appropriate. Keep collection/document context, request semantics, rule text and export payloads. Ensure keyboard access and preserve scroll scope.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/database/overview` | [DatabaseOverview](../frontend/src/pages/projects/database/DatabaseOverview.tsx) | `database.service`; route params; calls `databaseService.getOverview` | DEV-DB · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/database/data` | [DatabaseData](../frontend/src/pages/projects/database/DatabaseData.tsx) | `database.service`; route params; calls `databaseService.createDocument`, `databaseService.updateDocument`, `databaseService.getDocumentHistory`, `databaseService.restoreDocumentVersion`, `databaseService.createCollection`, `databaseService.deleteCollection`, `databaseService.listCollections`, `databaseService.listDocuments` | DEV-DB · Medium. Retain collection/document selection and existing delete confirmation; test selection and JSON fidelity. |
| `/dashboard/projects/:id/database/query` | [DatabaseQuery](../frontend/src/pages/projects/database/DatabaseQuery.tsx) | `api`, `database.service`; route params; calls `databaseService.query`, `databaseService.listSavedQueries`, `databaseService.createSavedQuery`, `databaseService.setSavedQueryFavorite`, `databaseService.renameSavedQuery`, `databaseService.duplicateSavedQuery`, `databaseService.deleteSavedQuery`, `databaseService.listQueryHistory` | DEV-DB · Medium. Retain query filters, execution, results and Excel export; test typed values and error recovery. |
| `/dashboard/projects/:id/database/indexes` | [DatabaseIndexes](../frontend/src/pages/projects/database/DatabaseIndexes.tsx) | `database.service`; route params; calls `databaseService.createIndex`, `databaseService.listIndexes`, `databaseService.disableIndex`, `databaseService.enableIndex`, `databaseService.deleteIndex` | DEV-DB · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/database/rules` | [DatabaseRules](../frontend/src/pages/projects/database/DatabaseRules.tsx) | `database.service`; route params; calls `databaseService.upsertRules`, `databaseService.deployRules`, `databaseService.listRules`, `databaseService.deleteRules` | DEV-DB · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
| `/dashboard/projects/:id/database/usage` | [DatabaseUsage](../frontend/src/pages/projects/database/DatabaseUsage.tsx) | `database.service`; route params; calls `databaseService.getUsage` | DEV-DB · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/database/logs` | [DatabaseLogs](../frontend/src/pages/projects/database/DatabaseLogs.tsx) | `database.service`; route params; calls `databaseService.listAuditLogs` | DEV-DB · Medium. Compare fetch filters, status and timestamp display; verify available detail and empty/error states. |
| `/dashboard/projects/:id/database/settings` | [DatabaseSettings](../frontend/src/pages/projects/database/DatabaseSettings.tsx) | `database.service`; route params; calls `databaseService.getSettings`, `databaseService.updateSettings` | DEV-DB · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
## Project shell and summary

Developer in ProjectLayout. Source uses a fixed sidebar and inline styles. Keep identity, environment and status visible and improve content width and keyboard navigation.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/realtime` | Redirect to `overview`; see route registrar. | Router redirects and inherited guards. | WORK · High. Preserve final URL, replace/history behavior and role guard. |
## Realtime

Realtime operator, within ProjectLayout and its module tabs. Inspect dense technical controls, wide data and tab overflow. Use context toolbar and live data rows as appropriate. Preserve channel encoding, polling, presence and connection actions. Ensure keyboard access and preserve scroll scope.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/realtime/overview` | [RealtimeOverview](../frontend/src/pages/projects/realtime/RealtimeOverview.tsx) | `realtime.service`; route params; calls `realtimeService.getOverview` | DEV-RT · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/realtime/connections` | [RealtimeConnections](../frontend/src/pages/projects/realtime/RealtimeConnections.tsx) | `api`, `realtime.service`; route params; calls `realtimeService.listConnections`, `realtimeService.disconnectClient` | DEV-RT · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/realtime/channels` | [RealtimeChannels](../frontend/src/pages/projects/realtime/RealtimeChannels.tsx) | `realtime.service`; route params; calls `realtimeService.listChannels`, `realtimeService.createChannel` | DEV-RT · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/realtime/channels/:channelParam` | [RealtimeChannelInspector](../frontend/src/pages/projects/realtime/RealtimeChannelInspector.tsx) | `realtime.service`; route params | DEV-RT · Medium. Retain encoded channel identifier and inspected channel controls; test refresh on a channel deep link. |
| `/dashboard/projects/:id/realtime/presence` | [RealtimePresence](../frontend/src/pages/projects/realtime/RealtimePresence.tsx) | `realtime.service`; route params; calls `realtimeService.getPresence` | DEV-RT · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/realtime/usage` | [RealtimeUsage](../frontend/src/pages/projects/realtime/RealtimeUsage.tsx) | `realtime.service`; route params; calls `realtimeService.getUsage` | DEV-RT · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/realtime/audit` | [RealtimeAudit](../frontend/src/pages/projects/realtime/RealtimeAudit.tsx) | `realtime.service`; route params; calls `realtimeService.getAudit` | DEV-RT · Medium. Compare fetch filters, status and timestamp display; verify available detail and empty/error states. |
| `/dashboard/projects/:id/realtime/settings` | [RealtimeSettings](../frontend/src/pages/projects/realtime/RealtimeSettings.tsx) | `realtime.service`; route params; calls `realtimeService.getSettings`, `realtimeService.updateSettings` | DEV-RT · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
## Project shell and summary

Developer in ProjectLayout. Source uses a fixed sidebar and inline styles. Keep identity, environment and status visible and improve content width and keyboard navigation.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/media` | Redirect to `overview`; see route registrar. | Router redirects and inherited guards. | WORK · High. Preserve final URL, replace/history behavior and role guard. |
## Media

Media operator, within ProjectLayout and its module tabs. Inspect dense technical controls, wide data and tab overflow. Use operational table and detail controls as appropriate. Preserve SSE, roles, eligibility and pending/denied outcomes. Ensure keyboard access and preserve scroll scope.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/media/overview` | [MediaOverview](../frontend/src/pages/projects/media/MediaOverview.tsx) | `media.service`, `useMediaEvents`; route params; calls `mediaService.getOverview`, `mediaService.listSessions` | DEV-MEDIA · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/media/sessions` | [MediaSessions](../frontend/src/pages/projects/media/MediaSessions.tsx) | `media.service`, `useMediaEvents`; route params; calls `mediaService.startSession`, `mediaService.endSession`, `mediaService.cancelSession`, `mediaService.archiveSession`, `mediaService.purgeSession`, `mediaService.createSession` | DEV-MEDIA · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/media/sessions/:sessionId` | [MediaSessionDetail](../frontend/src/pages/projects/media/MediaSessionDetail.tsx) | `media.service`, `useMediaEvents`; route params; calls `mediaService.getSession`, `mediaService.listSessionParticipants`, `mediaService.purgeSession`, `mediaService.startSession`, `mediaService.endSession`, `mediaService.cancelSession`, `mediaService.archiveSession`, `mediaService.updateSession` | DEV-MEDIA · High. Retain scoped session navigation and controls; test stream teardown and pending action behavior. |
| `/dashboard/projects/:id/media/participants` | [MediaParticipants](../frontend/src/pages/projects/media/MediaParticipants.tsx) | Local state or inherited route context | DEV-MEDIA · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/media/publishers` | [MediaPublishers](../frontend/src/pages/projects/media/MediaPublishers.tsx) | Local state or inherited route context | DEV-MEDIA · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/media/subscribers` | [MediaSubscribers](../frontend/src/pages/projects/media/MediaSubscribers.tsx) | Local state or inherited route context | DEV-MEDIA · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/media/voice-rooms` | [MediaVoiceRooms](../frontend/src/pages/projects/media/MediaVoiceRooms.tsx) | `media.service`, `useMediaEvents`; route params; calls `mediaService.startVoiceRoom`, `mediaService.endVoiceRoom`, `mediaService.createVoiceRoom` | DEV-MEDIA · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/media/voice-rooms/:roomId` | [MediaVoiceRoomDetail](../frontend/src/pages/projects/media/MediaVoiceRoomDetail.tsx) | `media.service`, `useMediaEvents`; route params; calls `mediaService.getVoiceRoom`, `mediaService.startVoiceRoom`, `mediaService.endVoiceRoom`, `mediaService.updateVoiceRoom`, `mediaService.listVoiceParticipants`, `mediaService.voiceAction`, `mediaService.transferVoiceHost`, `mediaService.getSessionTimeline` | DEV-MEDIA · High. Retain room role and action eligibility; test participant updates and pending actions. |
| `/dashboard/projects/:id/media/breakout-rooms` | [MediaBreakoutRooms](../frontend/src/pages/projects/media/MediaBreakoutRooms.tsx) | `media.service`, `useMediaEvents`; route params; calls `mediaService.listBreakoutRooms`, `mediaService.listSessionParticipants`, `mediaService.createBreakoutRoom`, `mediaService.closeAllBreakoutRooms`, `mediaService.moveToBreakoutRoom`, `mediaService.renameBreakoutRoom`, `mediaService.returnFromBreakout`, `mediaService.closeBreakoutRoom` | DEV-MEDIA · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/media/waiting-queue` | [MediaWaitingQueue](../frontend/src/pages/projects/media/MediaWaitingQueue.tsx) | `media.service`, `useMediaEvents`; route params; calls `mediaService.getWaitingQueue`, `mediaService.decideWaiting`, `mediaService.admitAllWaiting` | DEV-MEDIA · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/media/tracks` | [MediaTracks](../frontend/src/pages/projects/media/MediaTracks.tsx) | `media.service`, `useMediaEvents`; route params; calls `mediaService.listSessionTracks`, `mediaService.listSessionParticipants` | DEV-MEDIA · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/media/devices` | [MediaDevices](../frontend/src/pages/projects/media/MediaDevices.tsx) | `media.service`; route params; calls `mediaService.listProjectParticipants` | DEV-MEDIA · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/media/analytics` | [MediaAnalytics](../frontend/src/pages/projects/media/MediaAnalytics.tsx) | `media.service`; route params | DEV-MEDIA · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/media/usage` | [MediaUsage](../frontend/src/pages/projects/media/MediaUsage.tsx) | `media.service`; route params | DEV-MEDIA · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/media/audit` | [MediaAudit](../frontend/src/pages/projects/media/MediaAudit.tsx) | `media.service`; route params; calls `mediaService.getAuditLogs` | DEV-MEDIA · Medium. Compare fetch filters, status and timestamp display; verify available detail and empty/error states. |
| `/dashboard/projects/:id/media/settings` | [MediaSettings](../frontend/src/pages/projects/media/MediaSettings.tsx) | `media.service`; route params; calls `mediaService.updateSettings` | DEV-MEDIA · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
## Project shell and summary

Developer in ProjectLayout. Source uses a fixed sidebar and inline styles. Keep identity, environment and status visible and improve content width and keyboard navigation.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/storage` | Redirect to `overview`; see route registrar. | Router redirects and inherited guards. | WORK · High. Preserve final URL, replace/history behavior and role guard. |
## Storage

Storage operator, within ProjectLayout and its module tabs. Inspect dense technical controls, wide data and tab overflow. Use bucket context with files or configuration as appropriate. Preserve bucket scope and upload/provider/delete flows. Ensure keyboard access and preserve scroll scope.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/storage/overview` | [StorageOverview](../frontend/src/pages/projects/storage/StorageOverview.tsx) | `storage.service`; route params | DEV-STOR · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/storage/buckets` | [StorageBuckets](../frontend/src/pages/projects/storage/StorageBuckets.tsx) | `storage.service`; route params | DEV-STOR · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/storage/files` | [StorageFiles](../frontend/src/pages/projects/storage/StorageFiles.tsx) | `storage.service`; route params | DEV-STOR · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/storage/uploads` | [StorageUploads](../frontend/src/pages/projects/storage/StorageUploads.tsx) | `storage.service`; route params | DEV-STOR · High. Retain upload session state and progress; test failure and retry if existing. |
| `/dashboard/projects/:id/storage/usage` | [StorageUsage](../frontend/src/pages/projects/storage/StorageUsage.tsx) | `storage.service`; route params | DEV-STOR · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/storage/analytics` | [StorageAnalytics](../frontend/src/pages/projects/storage/StorageAnalytics.tsx) | `storage.service`; route params | DEV-STOR · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/storage/providers` | [StorageProviders](../frontend/src/pages/projects/storage/StorageProviders.tsx) | `storage.service`; route params | DEV-STOR · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
| `/dashboard/projects/:id/storage/activity` | [StorageActivity](../frontend/src/pages/projects/storage/StorageActivity.tsx) | `storage.service`; route params | DEV-STOR · Medium. Compare fetch filters, status and timestamp display; verify available detail and empty/error states. |
| `/dashboard/projects/:id/storage/logs` | [StorageLogs](../frontend/src/pages/projects/storage/StorageLogs.tsx) | `storage.service`; route params | DEV-STOR · Medium. Compare fetch filters, status and timestamp display; verify available detail and empty/error states. |
| `/dashboard/projects/:id/storage/settings` | [StorageSettings](../frontend/src/pages/projects/storage/StorageSettings.tsx) | `storage.service`; route params | DEV-STOR · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
## Project shell and summary

Developer in ProjectLayout. Source uses a fixed sidebar and inline styles. Keep identity, environment and status visible and improve content width and keyboard navigation.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/notifications` | Redirect to `overview`; see route registrar. | Router redirects and inherited guards. | WORK · High. Preserve final URL, replace/history behavior and role guard. |
## Notifications

Delivery operator, within ProjectLayout and its module tabs. Inspect dense technical controls, wide data and tab overflow. Use composer, operational table or settings form as appropriate. Preserve targeting, payloads, channel, schedule and confirmation semantics. Ensure keyboard access and preserve scroll scope.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/notifications/overview` | [NotificationOverview](../frontend/src/pages/projects/notification/NotificationOverview.tsx) | `notification.service`; route params | DEV-NOTIF · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/notifications/channels` | [NotificationChannels](../frontend/src/pages/projects/notification/NotificationChannels.tsx) | `notification.service`; route params | DEV-NOTIF · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/notifications/send` | [NotificationSend](../frontend/src/pages/projects/notification/NotificationSend.tsx) | `notification.service`; route params | DEV-NOTIF · High. Retain composer recipient/channel/payload fields; validate sandbox-only dispatch. |
| `/dashboard/projects/:id/notifications/broadcast` | [NotificationBroadcast](../frontend/src/pages/projects/notification/NotificationBroadcast.tsx) | `notification.service`; route params | DEV-NOTIF · High. Retain audience and send workflow; verify actual preview, confirmation and error states. |
| `/dashboard/projects/:id/notifications/templates` | [NotificationTemplates](../frontend/src/pages/projects/notification/NotificationTemplates.tsx) | `notification.service`; route params | DEV-NOTIF · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/notifications/events` | [NotificationEvents](../frontend/src/pages/projects/notification/NotificationEvents.tsx) | `notification.service`; route params | DEV-NOTIF · Medium. Compare fetch filters, status and timestamp display; verify available detail and empty/error states. |
| `/dashboard/projects/:id/notifications/analytics` | [NotificationAnalytics](../frontend/src/pages/projects/notification/NotificationAnalytics.tsx) | `notification.service`; route params | DEV-NOTIF · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/notifications/queue` | [NotificationQueue](../frontend/src/pages/projects/notification/NotificationQueue.tsx) | `api`; route params | DEV-NOTIF · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/notifications/schedules` | [NotificationSchedules](../frontend/src/pages/projects/notification/NotificationSchedules.tsx) | `notification.service`; route params | DEV-NOTIF · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/notifications/logs` | [NotificationLogs](../frontend/src/pages/projects/notification/NotificationLogs.tsx) | `notification.service`; route params | DEV-NOTIF · Medium. Compare fetch filters, status and timestamp display; verify available detail and empty/error states. |
| `/dashboard/projects/:id/notifications/inbox` | [NotificationInbox](../frontend/src/pages/projects/notification/NotificationInbox.tsx) | `notification.service`; route params | DEV-NOTIF · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/notifications/settings` | [NotificationSettings](../frontend/src/pages/projects/notification/NotificationSettings.tsx) | `notification.service`; route params | DEV-NOTIF · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
| `/dashboard/projects/:id/notifications/preferences` | [NotificationPreferences](../frontend/src/pages/projects/notification/NotificationPreferences.tsx) | `api`, `notification.service`; route params | DEV-NOTIF · Medium. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
## Project shell and summary

Developer in ProjectLayout. Source uses a fixed sidebar and inline styles. Keep identity, environment and status visible and improve content width and keyboard navigation.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/payment` | Redirect to `overview`; see route registrar. | Router redirects and inherited guards. | WORK · High. Preserve final URL, replace/history behavior and role guard. |
## Payments

Payment operator, within ProjectLayout and its module tabs. Inspect dense technical controls, wide data and tab overflow. Use provider forms and transaction table as appropriate. Preserve provider, currency precision, credentials and submit behavior. Ensure keyboard access and preserve scroll scope.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/payment/overview` | [PaymentOverview](../frontend/src/pages/projects/payment/PaymentOverview.tsx) | `payment.service`; route params | DEV-PAY · High. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/payment/gateways` | [PaymentGateways](../frontend/src/pages/projects/payment/PaymentGateways.tsx) | `payment.service`; route params | DEV-PAY · High. Exercise every existing action, plus row/detail navigation and filter or pagination where present. Compare outcomes with baseline. |
| `/dashboard/projects/:id/payment/transactions` | [PaymentTransactions](../frontend/src/pages/projects/payment/PaymentTransactions.tsx) | `payment.service`; route params | DEV-PAY · High. Retain existing date/status filters and currency precision; verify synthetic transaction detail. |
| `/dashboard/projects/:id/payment/logs` | [PaymentLogs](../frontend/src/pages/projects/payment/PaymentLogs.tsx) | `payment.service`; route params | DEV-PAY · High. Compare fetch filters, status and timestamp display; verify available detail and empty/error states. |
| `/dashboard/projects/:id/payment/analytics` | [PaymentAnalytics](../frontend/src/pages/projects/payment/PaymentAnalytics.tsx) | `payment.service`; route params | DEV-PAY · High. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
## Project shell and summary

Developer in ProjectLayout. Source uses a fixed sidebar and inline styles. Keep identity, environment and status visible and improve content width and keyboard navigation.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/ai` | Redirect to `overview`; see route registrar. | Router redirects and inherited guards. | WORK · High. Preserve final URL, replace/history behavior and role guard. |
## AI

AI operator, within ProjectLayout and its module tabs. Inspect dense technical controls, wide data and tab overflow. Use provider forms and usage tables as appropriate. Preserve masked credentials, model IDs, limits and usage units. Ensure keyboard access and preserve scroll scope.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `/dashboard/projects/:id/ai/overview` | [AIOverview](../frontend/src/pages/projects/ai/AIOverview.tsx) | `ai.service`; route params; calls `aiService.listProviders`, `aiService.getUsageSummary`, `aiService.getAnalytics` | DEV-AI · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/ai/providers` | [AIProviders](../frontend/src/pages/projects/ai/AIProviders.tsx) | `ai.service`; route params; calls `aiService.listProviders`, `aiService.saveProvider`, `aiService.updateProviderStatus`, `aiService.deleteProvider`, `aiService.testProvider` | DEV-AI · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
| `/dashboard/projects/:id/ai/models` | [AIModels](../frontend/src/pages/projects/ai/AIModels.tsx) | `ai.service`; route params; calls `aiService.listProviders`, `aiService.getProviderModels` | DEV-AI · Medium. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
| `/dashboard/projects/:id/ai/usage` | [AIUsage](../frontend/src/pages/projects/ai/AIUsage.tsx) | `ai.service`; route params; calls `aiService.getUsageSummary` | DEV-AI · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/ai/analytics` | [AIAnalytics](../frontend/src/pages/projects/ai/AIAnalytics.tsx) | `ai.service`; route params; calls `aiService.getAnalytics` | DEV-AI · Medium. Compare metric labels, ranges and numbers on existing data; preserve unavailable and empty states. |
| `/dashboard/projects/:id/ai/logs` | [AILogs](../frontend/src/pages/projects/ai/AILogs.tsx) | `ai.service`; route params; calls `aiService.listLogs` | DEV-AI · Medium. Compare fetch filters, status and timestamp display; verify available detail and empty/error states. |
| `/dashboard/projects/:id/ai/limits` | [AILimits](../frontend/src/pages/projects/ai/AILimits.tsx) | `ai.service`; route params; calls `aiService.getLimits`, `aiService.saveLimits` | DEV-AI · High. Retain units and exact input values; test invalid values and successful persistence. |
| `/dashboard/projects/:id/ai/settings` | [AISettings](../frontend/src/pages/projects/ai/AISettings.tsx) | `api`; route params | DEV-AI · High. Compare existing inputs, options and actions; verify saved values, validation and disabled state on reload. |
## Entry and fallback

Visitor or owner during setup, under AuthLayout where applicable. Keep branding, auth transitions, keyboard form access and deep-link fallback.

| Route | Page and source | Existing dependencies and layout evidence | Task, risk and acceptance |
|---|---|---|---|
| `*` | Redirect to `role-based home or /login`; see route registrar. | Router redirects and inherited guards. | ENTRY · High. Preserve final URL, replace/history behavior and role guard. |
