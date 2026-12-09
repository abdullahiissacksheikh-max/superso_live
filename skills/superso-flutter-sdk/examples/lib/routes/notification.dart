// Generated from shipped declarations. See scripts/render.py.
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// GET /notifications/devices
Future<ApiResponse<NotificationPage<NotificationDevice>>> devicesModuleList(
  DevicesModule receiver, {
  String? userId,
  int? limit,
  int? offset,
}) =>
    receiver.list(userId: userId, limit: limit, offset: offset);

/// POST /notifications/devices
Future<ApiResponse<NotificationDevice>> devicesModuleRegister(
  DevicesModule receiver, {
  String? userId,
  required String deviceToken,
  required DevicePlatform platform,
  DeviceProviderName? provider,
  String? appVersion,
  String? deviceModel,
}) =>
    receiver.register(
        userId: userId,
        deviceToken: deviceToken,
        platform: platform,
        provider: provider,
        appVersion: appVersion,
        deviceModel: deviceModel);

/// DELETE /notifications/devices/:deviceId
Future<ApiResponse<void>> devicesModuleUnregister(
        DevicesModule receiver, String deviceId) =>
    receiver.unregister(deviceId);

/// PATCH /notifications/devices/:deviceId
Future<ApiResponse<NotificationDevice>> devicesModuleUpdate(
  DevicesModule receiver,
  String deviceId, {
  String? deviceToken,
  String? appVersion,
  String? deviceModel,
}) =>
    receiver.update(deviceId,
        deviceToken: deviceToken,
        appVersion: appVersion,
        deviceModel: deviceModel);

/// POST /notifications/events
Future<ApiResponse<NotificationEvent>> eventsModuleCreate(
  EventsModule receiver, {
  required String eventKey,
  required String name,
  String? description,
  String? category,
  bool? isActive,
  List<EventTemplateMapping>? templates,
}) =>
    receiver.create(
        eventKey: eventKey,
        name: name,
        description: description,
        category: category,
        isActive: isActive,
        templates: templates);

/// DELETE /notifications/events/:id
Future<ApiResponse<void>> eventsModuleDelete(
        EventsModule receiver, String id) =>
    receiver.delete(id);

/// GET /notifications/events/:id
Future<ApiResponse<NotificationEvent>> eventsModuleGet(
        EventsModule receiver, String id) =>
    receiver.get(id);

/// GET /notifications/events/:id/history
Future<ApiResponse<EventHistoryResult>> eventsModuleGetHistory(
  EventsModule receiver,
  String id, {
  int? limit,
  int? offset,
}) =>
    receiver.getHistory(id, limit: limit, offset: offset);

/// GET /notifications/events
Future<ApiResponse<NotificationEventPage>> eventsModuleList(
  EventsModule receiver, {
  bool? isActive,
  String? category,
  int? limit,
  int? offset,
}) =>
    receiver.list(
        isActive: isActive, category: category, limit: limit, offset: offset);

/// PATCH /notifications/events/:id/templates
Future<ApiResponse<List<EventTemplateMapping>>> eventsModuleMapTemplates(
  EventsModule receiver,
  String id,
  List<EventTemplateMapping> templates,
) =>
    receiver.mapTemplates(id, templates);

/// GET /notifications/events/:id/templates
Future<ApiResponse<EventTemplateMappingList>> eventsModuleTemplates(
        EventsModule receiver, String id) =>
    receiver.templates(id);

/// POST /notifications/events/:id/test
Future<ApiResponse<NotificationSendResult>> eventsModuleTest(
  EventsModule receiver,
  String id, {
  required String recipientId,
  String? recipientRef,
  Map<String, dynamic>? context,
  List<NotificationChannel>? channels,
  bool? dryRun,
}) =>
    receiver.test(id,
        recipientId: recipientId,
        recipientRef: recipientRef,
        context: context,
        channels: channels,
        dryRun: dryRun);

/// PATCH /notifications/events/:id
Future<ApiResponse<NotificationEvent>> eventsModuleUpdate(
  EventsModule receiver,
  String id, {
  String? name,
  String? description,
  String? category,
  bool? isActive,
  List<EventTemplateMapping>? templates,
}) =>
    receiver.update(id,
        name: name,
        description: description,
        category: category,
        isActive: isActive,
        templates: templates);

/// PATCH /notifications/events/:id/status
Future<ApiResponse<NotificationEvent>> eventsModuleUpdateStatus(
        EventsModule receiver, String id, bool active) =>
    receiver.updateStatus(id, active);

/// PATCH /notifications/inbox/:id/archive
Future<ApiResponse<InboxItem>> inboxModuleArchive(
        InboxModule receiver, String id) =>
    receiver.archive(id);

/// PATCH /notifications/inbox/archive-all
Future<ApiResponse<void>> inboxModuleArchiveAll(InboxModule receiver,
        [String? userId]) =>
    receiver.archiveAll(userId);

/// GET /notifications/inbox/categories
Future<ApiResponse<List<String>>> inboxModuleCategories(InboxModule receiver,
        {String? userId}) =>
    receiver.categories(userId: userId);

/// POST /notifications/inbox/:id/click
Future<ApiResponse<InboxItem>> inboxModuleClick(
        InboxModule receiver, String id) =>
    receiver.click(id);

/// GET /notifications/inbox/count
Future<ApiResponse<InboxCounts>> inboxModuleCount(InboxModule receiver,
        {String? userId}) =>
    receiver.count(userId: userId);

/// DELETE /notifications/inbox/:id
Future<ApiResponse<void>> inboxModuleDelete(InboxModule receiver, String id) =>
    receiver.delete(id);

/// DELETE /notifications/inbox/delete-all
Future<ApiResponse<void>> inboxModuleDeleteAll(InboxModule receiver,
        [String? userId]) =>
    receiver.deleteAll(userId);

/// DELETE /notifications/inbox/:id/permanent
Future<ApiResponse<void>> inboxModuleDeletePermanent(
        InboxModule receiver, String id) =>
    receiver.deletePermanent(id);

/// GET /notifications/inbox/:id
Future<ApiResponse<InboxItem>> inboxModuleGet(
        InboxModule receiver, String id) =>
    receiver.get(id);

/// GET /notifications/inbox/history
Future<ApiResponse<InboxList>> inboxModuleHistory(
  InboxModule receiver, {
  String? userId,
  int? limit,
  int? offset,
}) =>
    receiver.history(userId: userId, limit: limit, offset: offset);

/// GET /notifications/inbox
Future<ApiResponse<InboxList>> inboxModuleList(
  InboxModule receiver, {
  String? userId,
  int? limit,
  int? offset,
  bool? unread,
  bool? archived,
  bool? starred,
  String? category,
  String? search,
  InboxSort? sort,
  String? createdAfter,
  String? createdBefore,
}) =>
    receiver.list(
        userId: userId,
        limit: limit,
        offset: offset,
        unread: unread,
        archived: archived,
        starred: starred,
        category: category,
        search: search,
        sort: sort,
        createdAfter: createdAfter,
        createdBefore: createdBefore);

/// GET /notifications/inbox/all
Future<ApiResponse<InboxList>> inboxModuleListAll(
  InboxModule receiver, {
  int? limit,
  int? offset,
  bool? unread,
  bool? archived,
  bool? starred,
  String? category,
  String? search,
  InboxSort? sort,
}) =>
    receiver.listAll(
        limit: limit,
        offset: offset,
        unread: unread,
        archived: archived,
        starred: starred,
        category: category,
        search: search,
        sort: sort);

/// PATCH /notifications/inbox/:id/read
Future<ApiResponse<InboxItem>> inboxModuleRead(
        InboxModule receiver, String id) =>
    receiver.read(id);

/// PATCH /notifications/inbox/read-all
Future<ApiResponse<void>> inboxModuleReadAll(InboxModule receiver,
        [String? userId]) =>
    receiver.readAll(userId);

/// PATCH /notifications/inbox/:id/restore
Future<ApiResponse<InboxItem>> inboxModuleRestore(
        InboxModule receiver, String id) =>
    receiver.restore(id);

/// GET /notifications/inbox/search
Future<ApiResponse<InboxList>> inboxModuleSearch(
  InboxModule receiver,
  String query, {
  String? userId,
  int? limit,
  int? offset,
}) =>
    receiver.search(query, userId: userId, limit: limit, offset: offset);

/// PATCH /notifications/inbox/:id/star
Future<ApiResponse<InboxItem>> inboxModuleStar(
        InboxModule receiver, String id) =>
    receiver.star(id);

/// PATCH /notifications/inbox/:id/unread
Future<ApiResponse<InboxItem>> inboxModuleUnread(
        InboxModule receiver, String id) =>
    receiver.unread(id);

/// PATCH /notifications/inbox/:id/unstar
Future<ApiResponse<InboxItem>> inboxModuleUnstar(
        InboxModule receiver, String id) =>
    receiver.unstar(id);

/// GET /notifications/channels/:channel
Future<ApiResponse<NotificationChannelDetail>> notificationChannelsModuleGet(
        NotificationChannelsModule receiver, NotificationChannel channel) =>
    receiver.get(channel);

/// GET /notifications/channels
Future<ApiResponse<List<NotificationChannelDetail>>>
    notificationChannelsModuleList(NotificationChannelsModule receiver) =>
        receiver.list();

/// GET /notifications/analytics
Future<ApiResponse<NotificationAnalytics>> notificationModuleAnalytics(
  NotificationModule receiver, {
  int? days,
  NotificationChannel? channel,
}) =>
    receiver.analytics(days: days, channel: channel);

/// POST /notifications/broadcast
Future<ApiResponse<NotificationSendResult>> notificationModuleBroadcast(
  NotificationModule receiver, {
  required NotificationChannel channel,
  BroadcastTargetMode? targetMode,
  List<String>? recipientIds,
  String? templateId,
  String? title,
  String? body,
  Map<String, dynamic>? variables,
  Map<String, dynamic>? metadata,
}) =>
    receiver.broadcast(
        channel: channel,
        targetMode: targetMode,
        recipientIds: recipientIds,
        templateId: templateId,
        title: title,
        body: body,
        variables: variables,
        metadata: metadata);

/// POST /notifications/send
Future<ApiResponse<NotificationSendResult>> notificationModuleSend(
  NotificationModule receiver, {
  required NotificationChannel channel,
  required String recipientId,
  String? recipientRef,
  String? templateId,
  String? title,
  String? body,
  Map<String, dynamic>? variables,
  Map<String, dynamic>? context,
  String? actionUrl,
  String? imageUrl,
  String? icon,
  String? category,
  String? scheduledFor,
  Map<String, dynamic>? metadata,
}) =>
    receiver.send(
        channel: channel,
        recipientId: recipientId,
        recipientRef: recipientRef,
        templateId: templateId,
        title: title,
        body: body,
        variables: variables,
        context: context,
        actionUrl: actionUrl,
        imageUrl: imageUrl,
        icon: icon,
        category: category,
        scheduledFor: scheduledFor,
        metadata: metadata);

/// POST /notifications/trigger
Future<ApiResponse<NotificationSendResult>> notificationModuleTrigger(
  NotificationModule receiver, {
  required String eventKey,
  required String recipientId,
  String? recipientRef,
  Map<String, dynamic>? context,
  bool? dryRun,
  List<NotificationChannel>? channels,
}) =>
    receiver.trigger(
        eventKey: eventKey,
        recipientId: recipientId,
        recipientRef: recipientRef,
        context: context,
        dryRun: dryRun,
        channels: channels);

/// GET /notifications/preferences/categories
Future<ApiResponse<List<NotificationPreferenceCategory>>>
    preferencesModuleCategories(
  PreferencesModule receiver, {
  String? userId,
}) =>
        receiver.categories(userId: userId);

/// GET /notifications/preferences/defaults
Future<ApiResponse<Map<String, dynamic>>> preferencesModuleDefaults(
        PreferencesModule receiver) =>
    receiver.defaults();

/// GET /notifications/preferences/frequencies
Future<ApiResponse<List<String>>> preferencesModuleFrequencies(
        PreferencesModule receiver) =>
    receiver.frequencies();

/// GET /notifications/preferences
Future<ApiResponse<NotificationPreference>> preferencesModuleGet(
        PreferencesModule receiver,
        [String? userId]) =>
    receiver.get(userId);

/// GET /notifications/preferences/languages
Future<ApiResponse<List<NotificationLanguageOption>>>
    preferencesModuleLanguages(PreferencesModule receiver) =>
        receiver.languages();

/// GET /notifications/preferences
Future<ApiResponse<NotificationPage<NotificationPreference>>>
    preferencesModuleList(
  PreferencesModule receiver, {
  String? search,
  NotificationChannel? channel,
  bool? enabled,
  int? limit,
  int? offset,
}) =>
        receiver.list(
            search: search,
            channel: channel,
            enabled: enabled,
            limit: limit,
            offset: offset);

/// GET /notifications/preferences/all
Future<ApiResponse<NotificationPage<NotificationPreference>>>
    preferencesModuleListAll(
  PreferencesModule receiver, {
  String? search,
  NotificationChannel? channel,
  bool? enabled,
  int? limit,
  int? offset,
}) =>
        receiver.listAll(
            search: search,
            channel: channel,
            enabled: enabled,
            limit: limit,
            offset: offset);

/// POST /notifications/preferences/preview
Future<ApiResponse<NotificationPreferencePreview>> preferencesModulePreview(
  PreferencesModule receiver, {
  String? userId,
  NotificationChannel? channel,
  String? category,
}) =>
    receiver.preview(userId: userId, channel: channel, category: category);

/// POST /notifications/preferences/reset
Future<ApiResponse<NotificationPreference>> preferencesModuleReset(
        PreferencesModule receiver,
        [String? userId]) =>
    receiver.reset(userId);

/// GET /notifications/preferences/timezones
Future<ApiResponse<List<String>>> preferencesModuleTimezones(
        PreferencesModule receiver) =>
    receiver.timezones();

/// PATCH /notifications/preferences
Future<ApiResponse<NotificationPreference>> preferencesModuleUpdate(
  PreferencesModule receiver, {
  String? userId,
  bool? receiveNotifications,
  bool? inappEnabled,
  bool? pushEnabled,
  bool? emailEnabled,
  bool? smsEnabled,
  bool? quietHoursEnabled,
  String? quietHoursStart,
  String? quietHoursEnd,
  String? timezone,
  DeliveryFrequency? deliveryFrequency,
  SoundSetting? soundSettings,
  bool? badgeEnabled,
}) =>
    receiver.update(
        userId: userId,
        receiveNotifications: receiveNotifications,
        inappEnabled: inappEnabled,
        pushEnabled: pushEnabled,
        emailEnabled: emailEnabled,
        smsEnabled: smsEnabled,
        quietHoursEnabled: quietHoursEnabled,
        quietHoursStart: quietHoursStart,
        quietHoursEnd: quietHoursEnd,
        timezone: timezone,
        deliveryFrequency: deliveryFrequency,
        soundSettings: soundSettings,
        badgeEnabled: badgeEnabled);

/// GET /notifications/providers
Future<ApiResponse<List<NotificationProvider>>> providersModuleList(
        ProvidersModule receiver) =>
    receiver.list();

/// GET /notifications/providers/status
Future<ApiResponse<Map<String, dynamic>>> providersModuleStatus(
        ProvidersModule receiver) =>
    receiver.status();

/// DELETE /notifications/queue/:id
Future<ApiResponse<void>> queueModuleCancel(QueueModule receiver, String id) =>
    receiver.cancel(id);

/// GET /notifications/queue
Future<ApiResponse<NotificationPage<QueueItem>>> queueModuleList(
  QueueModule receiver, {
  QueueStatus? status,
  NotificationChannel? channel,
  NotificationSource? source,
  NotificationProviderName? provider,
  String? templateId,
  String? search,
  String? dateFrom,
  String? dateTo,
  QueueSortBy? sortBy,
  SortDirection? sortDir,
  int? limit,
  int? offset,
}) =>
    receiver.list(
        status: status,
        channel: channel,
        source: source,
        provider: provider,
        templateId: templateId,
        search: search,
        dateFrom: dateFrom,
        dateTo: dateTo,
        sortBy: sortBy,
        sortDir: sortDir,
        limit: limit,
        offset: offset);

/// POST /notifications/queue/:id/retry
Future<ApiResponse<void>> queueModuleRetry(QueueModule receiver, String id) =>
    receiver.retry(id);

/// POST /notifications/schedules
Future<ApiResponse<NotificationSchedule>> schedulesModuleCreate(
  SchedulesModule receiver, {
  required String name,
  required NotificationChannel channel,
  required ScheduleRecipientType recipientType,
  required ScheduleType scheduleType,
  String? templateId,
  String? recipientRef,
  String? cronExpression,
  String? runAt,
  String? timezone,
  int? maxRuns,
  Map<String, dynamic>? variables,
  Map<String, dynamic>? context,
}) =>
    receiver.create(
        name: name,
        channel: channel,
        recipientType: recipientType,
        scheduleType: scheduleType,
        templateId: templateId,
        recipientRef: recipientRef,
        cronExpression: cronExpression,
        runAt: runAt,
        timezone: timezone,
        maxRuns: maxRuns,
        variables: variables,
        context: context);

/// DELETE /notifications/schedules/:id
Future<ApiResponse<void>> schedulesModuleDelete(
        SchedulesModule receiver, String id) =>
    receiver.delete(id);

/// GET /notifications/schedules/:id
Future<ApiResponse<NotificationSchedule>> schedulesModuleGet(
        SchedulesModule receiver, String id) =>
    receiver.get(id);

/// GET /notifications/schedules
Future<ApiResponse<NotificationPage<NotificationSchedule>>> schedulesModuleList(
  SchedulesModule receiver, {
  ScheduleStatus? status,
  int? limit,
  int? offset,
}) =>
    receiver.list(status: status, limit: limit, offset: offset);

/// PATCH /notifications/schedules/:id
Future<ApiResponse<NotificationSchedule>> schedulesModuleUpdate(
  SchedulesModule receiver,
  String id, {
  String? name,
  String? cronExpression,
  ScheduleStatus? status,
  int? maxRuns,
  Map<String, dynamic>? variables,
}) =>
    receiver.update(id,
        name: name,
        cronExpression: cronExpression,
        status: status,
        maxRuns: maxRuns,
        variables: variables);

/// POST /notifications/templates
Future<ApiResponse<NotificationTemplate>> templatesModuleCreate(
  TemplatesModule receiver, {
  required String name,
  required String slug,
  required NotificationChannel channel,
  required String body,
  String? subject,
  List<TemplateVariable>? variables,
  bool? isActive,
}) =>
    receiver.create(
        name: name,
        slug: slug,
        channel: channel,
        body: body,
        subject: subject,
        variables: variables,
        isActive: isActive);

/// DELETE /notifications/templates/:id
Future<ApiResponse<void>> templatesModuleDelete(
        TemplatesModule receiver, String id) =>
    receiver.delete(id);

/// GET /notifications/templates/:id
Future<ApiResponse<NotificationTemplate>> templatesModuleGet(
        TemplatesModule receiver, String id) =>
    receiver.get(id);

/// GET /notifications/templates
Future<ApiResponse<NotificationPage<NotificationTemplate>>> templatesModuleList(
  TemplatesModule receiver, {
  NotificationChannel? channel,
  int? limit,
  int? offset,
}) =>
    receiver.list(channel: channel, limit: limit, offset: offset);

/// PUT /notifications/templates/:id
Future<ApiResponse<NotificationTemplate>> templatesModuleUpdate(
  TemplatesModule receiver,
  String id, {
  String? name,
  String? slug,
  NotificationChannel? channel,
  String? subject,
  String? body,
  List<TemplateVariable>? variables,
  bool? isActive,
}) =>
    receiver.update(id,
        name: name,
        slug: slug,
        channel: channel,
        subject: subject,
        body: body,
        variables: variables,
        isActive: isActive);
