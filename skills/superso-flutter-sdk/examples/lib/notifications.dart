import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// Small notification workflows for an application-owned SDK instance.
class NotificationWorkflows {
  /// Uses the project's existing Superso configuration.
  const NotificationWorkflows(this.sdk);

  /// The application-owned SDK instance.
  final Superso sdk;

  /// Deliver one in-app notification.
  Future<ApiResponse<NotificationSendResult>> sendOrderReady(String userId) =>
      sdk.notification.send(
        channel: NotificationChannel.inapp,
        recipientId: userId,
        title: 'Order ready',
        body: 'Your order is ready for pickup.',
      );

  /// Broadcast only to the supplied set of recipients.
  Future<ApiResponse<NotificationSendResult>> sendPickupNotice(
    List<String> userIds,
  ) =>
      sdk.notification.broadcast(
        channel: NotificationChannel.inapp,
        targetMode: BroadcastTargetMode.selectedUsers,
        recipientIds: userIds,
        title: 'Pickup hours',
        body: 'Pickup is available until 6 PM.',
      );

  /// Replace an event's mappings with a single in-app template slug.
  Future<ApiResponse<List<EventTemplateMapping>>> mapOrderTemplate(
    String eventId,
    String slug,
  ) =>
      sdk.notification.mapTemplates(eventId, <EventTemplateMapping>[
        EventTemplateMapping(
          channel: NotificationChannel.inapp,
          templateSlug: slug,
          isTemplateActive: true,
        ),
      ]);

  /// Ask the gateway to render an existing event without delivery.
  Future<ApiResponse<NotificationSendResult>> renderOrderEvent({
    required String eventKey,
    required String userId,
    required String orderNumber,
  }) =>
      sdk.notification.triggerEvent(
        eventKey: eventKey,
        recipientId: userId,
        channels: <NotificationChannel>[NotificationChannel.inapp],
        dryRun: true,
        context: <String, dynamic>{'order_number': orderNumber},
      );

  /// Request a real template test send to a controlled recipient.
  Future<ApiResponse<NotificationSendResult>> sendTemplateTest({
    required String templateId,
    required String testRecipientId,
    Map<String, dynamic>? variables,
  }) async {
    final template = (await sdk.notification.templates.get(templateId)).data;
    return sdk.notification.send(
      channel: template.channel,
      recipientId: testRecipientId,
      templateId: templateId,
      variables: variables,
    );
  }

  /// List a user's unread inbox items, with a stable time order.
  Future<ApiResponse<InboxList>> unreadInbox(String userId) =>
      sdk.notification.inbox.list(
        userId: userId,
        unread: true,
        archived: false,
        limit: 20,
        offset: 0,
        sort: InboxSort.createdAtDesc,
      );

  /// Record a tap on an inbox item and decode the updated item.
  Future<ApiResponse<InboxItem>> recordInboxTap(String itemId) =>
      sdk.notification.inbox.click(itemId);

  /// Schedule one message for an ISO-8601 instant.
  Future<ApiResponse<NotificationSchedule>> scheduleReminder({
    required String userId,
    required String templateId,
    required DateTime runAt,
  }) =>
      sdk.notification.schedules.create(
        name: 'Pickup reminder',
        channel: NotificationChannel.inapp,
        recipientType: ScheduleRecipientType.user,
        scheduleType: ScheduleType.once,
        templateId: templateId,
        recipientRef: userId,
        runAt: runAt.toUtc().toIso8601String(),
      );

  /// Register a push token that the platform has already issued.
  Future<ApiResponse<NotificationDevice>> registerAndroidToken({
    required String userId,
    required String deviceToken,
  }) =>
      sdk.notification.devices.register(
        userId: userId,
        deviceToken: deviceToken,
        platform: DevicePlatform.android,
        provider: DeviceProviderName.fcm,
      );

  /// Disable push for one user while keeping other settings as-is.
  Future<ApiResponse<NotificationPreference>> disablePush(String userId) =>
      sdk.notification.preferences.update(userId: userId, pushEnabled: false);

  /// 0.7.0: register for the signed-in user. Omit `userId`; the backend takes
  /// the user from the access token (another user's id is 403 FORBIDDEN_USER).
  Future<ApiResponse<NotificationDevice>> registerOwnAndroidToken(
    String deviceToken,
  ) =>
      sdk.notification.devices.register(
        deviceToken: deviceToken,
        platform: DevicePlatform.android,
        provider: DeviceProviderName.fcm,
      );

  /// 0.7.0: disable push for the signed-in user (no `userId`).
  Future<ApiResponse<NotificationPreference>> disableOwnPush() =>
      sdk.notification.preferences.update(pushEnabled: false);

  /// 0.7.0: the signed-in user's categories and the effect of a push setting.
  Future<ApiResponse<NotificationPreferencePreview>> previewPush(
    String category,
  ) =>
      sdk.notification.preferences.preview(
        channel: NotificationChannel.push,
        category: category,
      );

  /// 0.7.0: categories of the signed-in user (`userId` only on a trusted server).
  Future<ApiResponse<List<NotificationPreferenceCategory>>> categories() =>
      sdk.notification.preferences.categories();

  /// 0.7.0: delivery channels and whether each is enabled for the project.
  Future<ApiResponse<List<NotificationChannelDetail>>> channelStates() =>
      sdk.notification.channels.list();

  /// 0.7.0: read an event's template mappings.
  Future<ApiResponse<EventTemplateMappingList>> eventTemplates(
    String eventId,
  ) =>
      sdk.notification.getEventTemplates(eventId);

  /// 0.7.0: test-fire an event. Without `dryRun: true` this REALLY delivers to
  /// the recipient, so keep `dryRun` true unless you mean it. Server-side
  /// (`notifications.send` policy or a trusted server key).
  Future<ApiResponse<NotificationSendResult>> testEventDryRun({
    required String eventId,
    required String testRecipientId,
  }) =>
      sdk.notification.testEvent(
        eventId,
        recipientId: testRecipientId,
        channels: <NotificationChannel>[NotificationChannel.inapp],
        dryRun: true,
      );

  /// 0.7.0: re-queue a failed queue item (policy or trusted server key).
  Future<ApiResponse<void>> retryQueueItem(String queueId) =>
      sdk.notification.queue.retry(queueId);
}
