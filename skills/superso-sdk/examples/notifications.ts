import { Superso, type SupersoConfigOptions } from "supersosdk";

export interface NotificationRecipeInputs {
  userId: string;
  inboxId: string;
  templateId: string;
  templateSlug: string;
  eventId: string;
  eventKey: string;
  queueId: string;
  scheduleId: string;
  runAt: string;
  deviceId: string;
  deviceToken: string;
}

// These recipes are independent calls. Invoke only the operation you intend.
// Send, broadcast, trigger, preview, schedule and delete recipes can mutate
// the target project. Importing this module makes no requests.
export function notificationRecipes(
  config: SupersoConfigOptions,
  input: NotificationRecipeInputs,
) {
  const n = new Superso(config).notification;
  const {
    userId, inboxId, templateId, templateSlug, eventId, eventKey,
    queueId, scheduleId, runAt, deviceId, deviceToken,
  } = input;
  const user = { user_id: userId };
  const page = { limit: 20, offset: 0 };
  return {
    delivery: {
      send: () => n.send({
        channel: "inapp",
        recipient_id: userId,
        subject: "Order update",
        body: "Your order is ready.",
      }),
      broadcast: () => n.broadcast({
        target_mode: "selected_users",
        channel: "inapp",
        recipient_ids: [userId],
        subject: "Order update",
        body: "Order pickup hours have changed.",
      }),
      trigger: () => n.trigger({
        event_key: eventKey,
        recipient_id: userId,
        context: { order_number: "123" },
        channels: ["inapp"],
        dry_run: true,
      }),
      triggerEvent: () => n.triggerEvent({
        event_key: eventKey,
        recipient_id: userId,
        dry_run: true,
      }),
      analytics: () => n.analytics({ days: 7, channel: "all" }),
    },
    events: {
      list: () => n.listEvents({ ...page, is_active: false }),
      get: () => n.getEvent(eventId),
      create: () => n.createEvent({ event_key: eventKey, name: "Order ready" }),
      update: () => n.updateEvent(eventId, { name: "Order ready for pickup" }),
      delete: () => n.deleteEvent(eventId),
      mapTemplates: () => n.mapTemplates(eventId, [{
        channel: "inapp",
        template_slug: templateSlug,
      }]),
      updateStatus: () => n.updateStatus(eventId, { active: false }),
      getHistory: () => n.getEventHistory(eventId, page),
      // 0.7.0: read an event's template mappings (alias: n.events.templates(eventId)).
      templates: () => n.getEventTemplates(eventId),
      // 0.7.0: REALLY delivers to recipient_id unless dry_run is true (the backend does not
      // default it). Needs the notifications.send policy or a trusted server key.
      test: () => n.testEvent(eventId, { recipient_id: userId, channels: ["inapp"], dry_run: true }),
    },
    inbox: {
      list: () => n.inbox.list({ ...user, ...page, unread: false, sort: "created_at_desc" }),
      listAll: () => n.inbox.listAll({ ...page, archived: false }),
      get: () => n.inbox.get(inboxId),
      read: () => n.inbox.read(inboxId),
      unread: () => n.inbox.unread(inboxId),
      // 0.6.0: a signed-in user omits userId (taken from the token); only a trusted server key passes one.
      readAll: () => n.inbox.readAll(),
      archive: () => n.inbox.archive(inboxId),
      restore: () => n.inbox.restore(inboxId),
      archiveAll: () => n.inbox.archiveAll(),
      star: () => n.inbox.star(inboxId),
      unstar: () => n.inbox.unstar(inboxId),
      click: () => n.inbox.click(inboxId),
      count: () => n.inbox.count(user),
      categories: () => n.inbox.categories(user),
      history: () => n.inbox.history({ ...user, ...page }),
      search: () => n.inbox.search({ ...user, ...page, q: "order ready" }),
      delete: () => n.inbox.delete(inboxId),
      deletePermanent: () => n.inbox.deletePermanent(inboxId),
      deleteAll: () => n.inbox.deleteAll(),
    },
    templates: {
      list: () => n.templates.list({ ...page, channel: "inapp" }),
      get: () => n.templates.get(templateId),
      create: () => n.templates.create({
        slug: templateSlug,
        name: "Order ready",
        channel: "inapp",
        body: "Your order is ready for pickup.",
      }),
      update: () => n.templates.update(templateId, { name: "Order pickup" }),
      delete: () => n.templates.delete(templateId),
      preview: () => n.templates.preview(templateId, userId, { order_number: "123" }),
    },
    schedules: {
      list: () => n.schedules.list({ ...page, status: "paused" }),
      get: () => n.schedules.get(scheduleId),
      create: () => n.schedules.create({
        name: "Pickup reminder",
        channel: "inapp",
        template_id: templateId,
        recipient_type: "user",
        recipient_ref: userId,
        schedule_type: "once",
        run_at: runAt,
      }),
      update: () => n.schedules.update(scheduleId, { status: "paused" }),
      delete: () => n.schedules.delete(scheduleId),
    },
    queue: {
      list: () => n.queue.list({ ...page, status: "pending", sort_by: "created_at", sort_dir: "desc" }),
      // queue.get/statistics/worker/history and notification.logs() were removed in
      // 0.6.0 (dashboard-only; they never had an SDK route). Use the dashboard.
      cancel: () => n.queue.cancel(queueId),
      // 0.7.0: re-queue an item (notifications.send policy or a trusted server key).
      retry: () => n.queue.retry(queueId),
    },
    devices: {
      // 0.7.0: with a signed-in user omit user_id (taken from the token); another user's
      // device is a 404, another user_id a 403 FORBIDDEN_USER.
      register: () => n.devices.register({
        device_token: deviceToken,
        platform: "android",
        provider: "fcm",
      }),
      list: () => n.devices.list(page),
      update: () => n.devices.update(deviceId, { app_version: "2.0.0" }),
      unregister: () => n.devices.unregister(deviceId),
    },
    preferences: {
      listAll: () => n.preferences.listAll({ ...page, channel: "push" }),
      list: () => n.preferences.list({ ...page, enabled: false }),
      // 0.7.0: user_id is optional; signed-in users omit it. Naming another user needs a
      // trusted server key (listAll is project-wide and needs one; list is scoped to the signed-in user).
      get: () => n.preferences.get(),
      update: () => n.preferences.update({
        push_enabled: false,
        delivery_frequency: "daily_digest",
      }),
      reset: () => n.preferences.reset(),
      categories: () => n.preferences.categories(),
      languages: () => n.preferences.languages(),
      preview: () => n.preferences.preview({ channel: "push", category: "orders" }),
      defaults: () => n.preferences.defaults(),
      timezones: () => n.preferences.timezones(),
      frequencies: () => n.preferences.frequencies(),
    },
    channels: {
      // 0.7.0: NotificationChannelsModule (delivery channels and their enabled state).
      list: () => n.channels.list(),
      get: () => n.channels.get("push"),
    },
    providers: {
      list: () => n.providers.list(),
      status: () => n.providers.status(),
    },
  };
}
