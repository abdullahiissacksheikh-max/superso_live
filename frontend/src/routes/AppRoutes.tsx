import { storageEnabled } from '../storageAvailability';
import FunctionsProjectSettings from '../pages/projects/functions/FunctionsProjectSettings';
import { FunctionsProjectPanel } from '../pages/projects/functions/FunctionsWorkspace';
import FunctionsOverview from '../pages/projects/functions/FunctionsOverview';
import FunctionDetails from '../pages/projects/functions/FunctionDetails';
import { Routes, Route, Navigate } from 'react-router-dom';
import { useAuth } from '../store/authStore';
import ProtectedRoute from './ProtectedRoute';
import AuthLayout from '../layouts/AuthLayout';
import Login from '../pages/auth/Login';
import OwnerSetup from '../pages/auth/OwnerSetup';
import AdminArea, { AdminOverview, DeveloperList, DeveloperCreate, DeveloperDetail } from '../pages/admin/AdminArea';
import SuperAdminRoute from './SuperAdminRoute';
import WebsiteSettingsPage from '../pages/admin/WebsiteSettingsPage';
import Dashboard from '../pages/dashboard/Dashboard';
import Profile from '../pages/dashboard/Profile';
import ChangePassword from '../pages/dashboard/ChangePassword';
import DeleteAccount from '../pages/dashboard/DeleteAccount';
import ProjectLayout from '../pages/projects/ProjectLayout';
import ProjectOverview from '../pages/projects/ProjectOverview';
import ProjectAnalytics from '../pages/projects/analytics/ProjectAnalytics';
import ProjectApiKeys from '../pages/projects/ProjectApiKeys';
import ProjectSettings from '../pages/projects/ProjectSettings';
import AuthModuleLayout from '../pages/projects/auth/AuthLayout';
import AuthProviders from '../pages/projects/auth/AuthProviders';
import AuthUsers from '../pages/projects/auth/AuthUsers';
import AuthUserDetail from '../pages/projects/auth/AuthUserDetail';
import AuthIntegrations from '../pages/projects/auth/AuthIntegrations';
import AuthTemplates from '../pages/projects/auth/AuthTemplates';
import AuthUsage from '../pages/projects/auth/AuthUsage';
import AuthSettingsPage from '../pages/projects/auth/AuthSettings';
import DatabaseLayout from '../pages/projects/database/DatabaseLayout';
import DatabaseOverview from '../pages/projects/database/DatabaseOverview';
import DatabaseData from '../pages/projects/database/DatabaseData';
import DatabaseQuery from '../pages/projects/database/DatabaseQuery';
import DatabaseIndexes from '../pages/projects/database/DatabaseIndexes';
import DatabaseRules from '../pages/projects/database/DatabaseRules';
import DatabaseUsage from '../pages/projects/database/DatabaseUsage';
import DatabaseLogs from '../pages/projects/database/DatabaseLogs';
import DatabaseSettings from '../pages/projects/database/DatabaseSettings';
import RealtimeLayout from '../pages/projects/realtime/RealtimeLayout';
import RealtimeOverview from '../pages/projects/realtime/RealtimeOverview';
import RealtimeConnections from '../pages/projects/realtime/RealtimeConnections';
import RealtimeChannels from '../pages/projects/realtime/RealtimeChannels';
import RealtimeChannelInspector from '../pages/projects/realtime/RealtimeChannelInspector';
import RealtimePresence from '../pages/projects/realtime/RealtimePresence';
import RealtimeUsage from '../pages/projects/realtime/RealtimeUsage';
import RealtimeAudit from '../pages/projects/realtime/RealtimeAudit';
import RealtimeSettings from '../pages/projects/realtime/RealtimeSettings';
import MediaLayout from '../pages/projects/media/MediaLayout';
import StorageLayout from '../pages/projects/storage/StorageLayout';
import StorageOverview from '../pages/projects/storage/StorageOverview';
import StorageBuckets from '../pages/projects/storage/StorageBuckets';
import StorageFiles from '../pages/projects/storage/StorageFiles';
import StorageUploads from '../pages/projects/storage/StorageUploads';
import StorageUsage from '../pages/projects/storage/StorageUsage';
import StorageAnalytics from '../pages/projects/storage/StorageAnalytics';
import StorageProviders from '../pages/projects/storage/StorageProviders';
import StorageActivity from '../pages/projects/storage/StorageActivity';
import StorageLogs from '../pages/projects/storage/StorageLogs';
import StorageSettings from '../pages/projects/storage/StorageSettings';
import NotificationLayout from '../pages/projects/notification/NotificationLayout';
import NotificationOverview from '../pages/projects/notification/NotificationOverview';
import NotificationChannels from '../pages/projects/notification/NotificationChannels';
import NotificationSend from '../pages/projects/notification/NotificationSend';
import NotificationBroadcast from '../pages/projects/notification/NotificationBroadcast';
import NotificationTemplates from '../pages/projects/notification/NotificationTemplates';
import NotificationEvents from '../pages/projects/notification/NotificationEvents';
import NotificationAnalytics from '../pages/projects/notification/NotificationAnalytics';
import NotificationQueue from '../pages/projects/notification/NotificationQueue';
import NotificationSchedules from '../pages/projects/notification/NotificationSchedules';
import NotificationLogs from '../pages/projects/notification/NotificationLogs';
import NotificationSettings from '../pages/projects/notification/NotificationSettings';
import NotificationPreferences from '../pages/projects/notification/NotificationPreferences';
import NotificationInbox from '../pages/projects/notification/NotificationInbox';
import MediaOverview from '../pages/projects/media/MediaOverview';
import MediaSessions from '../pages/projects/media/MediaSessions';
import MediaParticipants from '../pages/projects/media/MediaParticipants';
import MediaPublishers from '../pages/projects/media/MediaPublishers';
import MediaSubscribers from '../pages/projects/media/MediaSubscribers';
import MediaVoiceRooms from '../pages/projects/media/MediaVoiceRooms';
import MediaVoiceRoomDetail from '../pages/projects/media/MediaVoiceRoomDetail';
import MediaBreakoutRooms from '../pages/projects/media/MediaBreakoutRooms';
import MediaWaitingQueue from '../pages/projects/media/MediaWaitingQueue';
import MediaTracks from '../pages/projects/media/MediaTracks';
import MediaDevices from '../pages/projects/media/MediaDevices';
import MediaUsage from '../pages/projects/media/MediaUsage';
import MediaAnalytics from '../pages/projects/media/MediaAnalytics';
import MediaAudit from '../pages/projects/media/MediaAudit';
import MediaSettings from '../pages/projects/media/MediaSettings';
import MediaSessionDetail from '../pages/projects/media/MediaSessionDetail';
import PaymentLayout from '../pages/projects/payment/PaymentLayout';
import PaymentOverview from '../pages/projects/payment/PaymentOverview';
import PaymentGateways from '../pages/projects/payment/PaymentGateways';
import PaymentTransactions from '../pages/projects/payment/PaymentTransactions';
import PaymentLogs from '../pages/projects/payment/PaymentLogs';
import PaymentAnalytics from '../pages/projects/payment/PaymentAnalytics';
import ManagementApproval from '../pages/management/ManagementApproval';
import AILayout from '../pages/projects/ai/AILayout';
import AIOverview from '../pages/projects/ai/AIOverview';
import AIProviders from '../pages/projects/ai/AIProviders';
import AIModels from '../pages/projects/ai/AIModels';
import AIUsage from '../pages/projects/ai/AIUsage';
import AIAnalytics from '../pages/projects/ai/AIAnalytics';
import AILogs from '../pages/projects/ai/AILogs';
import AILimits from '../pages/projects/ai/AILimits';
import AISettings from '../pages/projects/ai/AISettings';

export default function AppRoutes() {
  const { admin, isAuthenticated, isLoading } = useAuth();
  const home = admin?.must_change_password ? '/dashboard/change-password' : admin?.role === 'super_admin' ? '/admin' : '/dashboard';

  if (isLoading) return null;

  return (
    <Routes>
      {/* Auth pages */}
      <Route element={<AuthLayout />}>
        <Route path="/admin/setup" element={<OwnerSetup />} />
        <Route
          path="/login"
          element={isAuthenticated ? <Navigate to={home} replace /> : <Login />}
        />
        <Route
          path="/register"
          element={<Navigate to="/login" replace />}
        />
      </Route>

      <Route element={<SuperAdminRoute />}>
        <Route path="/admin" element={<AdminArea />}>
          <Route index element={<AdminOverview />} />
          <Route path="website-settings" element={<WebsiteSettingsPage />} />
          <Route path="developers" element={<DeveloperList />} />
          <Route path="developers/new" element={<DeveloperCreate />} />
          <Route path="developers/:developerId" element={<DeveloperDetail />} />
        </Route>
      </Route>

      {/* Protected pages */}
      <Route element={<ProtectedRoute />}>
        {/* Dashboard */}
        <Route path="/dashboard" element={<Dashboard />} />

        <Route path="/dashboard/management/authorize" element={<ManagementApproval kind="authorization" />} />
        <Route path="/dashboard/management/approve" element={<ManagementApproval kind="plan" />} />
        <Route path="/dashboard/projects/:id/management/plans/:planId" element={<ManagementApproval kind="plan" />} />

        {/* Account management */}
        <Route path="/dashboard/profile" element={<Profile />} />
        <Route path="/dashboard/change-password" element={<ChangePassword />} />
        <Route path="/dashboard/delete-account" element={<DeleteAccount />} />

        {/* Project pages — nested under ProjectLayout */}
        <Route path="/dashboard/projects/:id" element={<ProjectLayout />}>
          {/* Default: redirect to overview */}
          <Route index element={<Navigate to="overview" replace />} />
          <Route path="overview" element={<ProjectOverview />} />
          {import.meta.env.VITE_FUNCTIONS_ENABLED === "true" && <><Route path="functions" element={<FunctionsOverview />} /><Route path="functions/new" element={<FunctionsOverview createInitially />} /><Route path="functions/settings" element={<FunctionsProjectSettings />} /><Route path="functions/audit" element={<FunctionsProjectPanel panel="audit" />} /><Route path="functions/secrets" element={<FunctionsProjectPanel panel="secrets" />} /><Route path="functions/metrics" element={<FunctionsProjectPanel panel="metrics" />} /><Route path="functions/:functionId/*" element={<FunctionDetails />} /></>}
          <Route path="analytics" element={<ProjectAnalytics />} />
          <Route path="api-keys" element={<ProjectApiKeys />} />
          <Route path="settings" element={<ProjectSettings />} />

          {/* Authentication module — nested under AuthModuleLayout */}
          <Route path="auth" element={<AuthModuleLayout />}>
            <Route index element={<Navigate to="users" replace />} />
            <Route path="users" element={<AuthUsers />} />
            <Route path="users/:userId" element={<AuthUserDetail />} />
            <Route path="providers" element={<AuthProviders />} />
            <Route path="integrations" element={<AuthIntegrations />} />
            <Route path="templates" element={<AuthTemplates />} />
            <Route path="usage" element={<AuthUsage />} />
            <Route path="settings" element={<AuthSettingsPage />} />
          </Route>

          {/* Database module — nested under DatabaseLayout */}
          <Route path="database" element={<DatabaseLayout />}>
            <Route index element={<Navigate to="overview" replace />} />
            <Route path="overview" element={<DatabaseOverview />} />
            <Route path="data" element={<DatabaseData />} />
            <Route path="query" element={<DatabaseQuery />} />
            <Route path="indexes" element={<DatabaseIndexes />} />
            <Route path="rules" element={<DatabaseRules />} />
            <Route path="usage" element={<DatabaseUsage />} />
            <Route path="logs" element={<DatabaseLogs />} />
            <Route path="settings" element={<DatabaseSettings />} />
          </Route>

          {/* Realtime module — nested under RealtimeLayout */}
          <Route path="realtime" element={<RealtimeLayout />}>
            <Route index element={<Navigate to="overview" replace />} />
            <Route path="overview" element={<RealtimeOverview />} />
            <Route path="connections" element={<RealtimeConnections />} />
            <Route path="channels" element={<RealtimeChannels />} />
            <Route path="channels/:channelParam" element={<RealtimeChannelInspector />} />
            <Route path="presence" element={<RealtimePresence />} />
            <Route path="usage" element={<RealtimeUsage />} />
            <Route path="audit" element={<RealtimeAudit />} />
            <Route path="settings" element={<RealtimeSettings />} />
          </Route>

          {/* Media Engine V2 (SDK-first) — nested under MediaLayout */}
          <Route path="media" element={<MediaLayout />}>
            <Route index element={<Navigate to="overview" replace />} />
            <Route path="overview" element={<MediaOverview />} />
            <Route path="sessions" element={<MediaSessions />} />
            <Route path="sessions/:sessionId" element={<MediaSessionDetail />} />
            <Route path="participants" element={<MediaParticipants />} />
            <Route path="publishers" element={<MediaPublishers />} />
            <Route path="subscribers" element={<MediaSubscribers />} />
            <Route path="voice-rooms" element={<MediaVoiceRooms />} />
            <Route path="voice-rooms/:roomId" element={<MediaVoiceRoomDetail />} />
            <Route path="breakout-rooms" element={<MediaBreakoutRooms />} />
            <Route path="waiting-queue" element={<MediaWaitingQueue />} />
            <Route path="tracks" element={<MediaTracks />} />
            <Route path="devices" element={<MediaDevices />} />
            <Route path="analytics" element={<MediaAnalytics />} />
            <Route path="usage" element={<MediaUsage />} />
            <Route path="audit" element={<MediaAudit />} />
            <Route path="settings" element={<MediaSettings />} />
          </Route>

          {/* Storage Engine — nested under StorageLayout */}
          {storageEnabled && <Route path="storage" element={<StorageLayout />}>
            <Route index element={<Navigate to="overview" replace />} />
            <Route path="overview" element={<StorageOverview />} />
            <Route path="buckets" element={<StorageBuckets />} />
            <Route path="files" element={<StorageFiles />} />
            <Route path="uploads" element={<StorageUploads />} />
            <Route path="usage" element={<StorageUsage />} />
            <Route path="analytics" element={<StorageAnalytics />} />
            <Route path="providers" element={<StorageProviders />} />
            <Route path="activity" element={<StorageActivity />} />
            <Route path="logs" element={<StorageLogs />} />
            <Route path="settings" element={<StorageSettings />} />
          </Route>}

          {/* Notification Engine — nested under NotificationLayout */}
          <Route path="notifications" element={<NotificationLayout />}>
            <Route index element={<Navigate to="overview" replace />} />
            <Route path="overview" element={<NotificationOverview />} />
            <Route path="channels" element={<NotificationChannels />} />
            <Route path="send" element={<NotificationSend />} />
            <Route path="broadcast" element={<NotificationBroadcast />} />
            <Route path="templates" element={<NotificationTemplates />} />
            <Route path="events" element={<NotificationEvents />} />
            <Route path="analytics" element={<NotificationAnalytics />} />
            <Route path="queue" element={<NotificationQueue />} />
            <Route path="schedules" element={<NotificationSchedules />} />
            <Route path="logs" element={<NotificationLogs />} />
            <Route path="inbox" element={<NotificationInbox />} />
            <Route path="settings" element={<NotificationSettings />} />
            <Route path="preferences" element={<NotificationPreferences />} />
          </Route>

          {/* Payment Gateways — nested under PaymentLayout */}
          <Route path="payment" element={<PaymentLayout />}>
            <Route index element={<Navigate to="overview" replace />} />
            <Route path="overview" element={<PaymentOverview />} />
            <Route path="gateways" element={<PaymentGateways />} />
            <Route path="transactions" element={<PaymentTransactions />} />
            <Route path="logs" element={<PaymentLogs />} />
            <Route path="analytics" element={<PaymentAnalytics />} />
          </Route>

          {/* AI Gateway — nested under AILayout */}
          <Route path="ai" element={<AILayout />}>
            <Route index element={<Navigate to="overview" replace />} />
            <Route path="overview" element={<AIOverview />} />
            <Route path="providers" element={<AIProviders />} />
            <Route path="models" element={<AIModels />} />
            <Route path="usage" element={<AIUsage />} />
            <Route path="analytics" element={<AIAnalytics />} />
            <Route path="logs" element={<AILogs />} />
            <Route path="limits" element={<AILimits />} />
            <Route path="settings" element={<AISettings />} />
          </Route>
        </Route>
      </Route>

      {/* Default redirect */}
      <Route
        path="*"
        element={<Navigate to={isAuthenticated ? home : '/login'} replace />}
      />
    </Routes>
  );
}
