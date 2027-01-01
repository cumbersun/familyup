import { AuthError, request } from './auth';

export type InboxMessage = {
  id: string;
  category: string;
  summary: string;
  status: 'unread' | 'read' | 'invalidated';
  targetRef?: string;
  createdAt: string;
};

export type ReminderSettings = {
  planFollowupEnabled: boolean;
  weeklyReviewEnabled: boolean;
  remindTime: string;
  timezone: string;
  quietRange: string;
};

export type SubscriptionInfo = {
  planCode: string;
  planName: string;
  status: 'free' | 'active' | 'expired' | 'revoked';
  autoRenew: boolean;
  channel?: string;
  expiresAt?: string;
  basicRightsAlwaysFree: boolean;
};

export type OrderRecord = {
  id: string;
  planCode: string;
  planName: string;
  amountLabel: string;
  channel: string;
  status: 'confirmed' | 'pending' | 'refunded' | 'failed';
  createdAt: string;
};

export type UserPreferences = {
  language: string;
  fontScale: 'standard' | 'large';
  reduceMotion: boolean;
};

export async function listInbox(token: string, signal: AbortSignal): Promise<InboxMessage[]> {
  const res = await request('/inbox/messages', 'GET', signal, undefined, token);
  const data = (await res.json()) as { messages: InboxMessage[] };
  return data.messages || [];
}

export async function readInboxMessage(token: string, id: string, signal: AbortSignal): Promise<void> {
  await request(`/inbox/messages/${encodeURIComponent(id)}/read`, 'POST', signal, undefined, token);
}

export async function getReminders(token: string, signal: AbortSignal): Promise<ReminderSettings> {
  const res = await request('/reminders/settings', 'GET', signal, undefined, token);
  return (await res.json()) as ReminderSettings;
}

export async function saveReminders(
  token: string,
  payload: ReminderSettings,
  signal: AbortSignal,
): Promise<ReminderSettings> {
  const res = await request('/reminders/settings', 'PUT', signal, payload, token);
  return (await res.json()) as ReminderSettings;
}

export async function getCommerceState(
  token: string,
  signal: AbortSignal,
): Promise<{ subscription: SubscriptionInfo; orders: OrderRecord[]; notice: string }> {
  const res = await request('/commerce/subscription', 'GET', signal, undefined, token);
  return (await res.json()) as { subscription: SubscriptionInfo; orders: OrderRecord[]; notice: string };
}

export async function createOrder(
  token: string,
  payload: { planCode: 'family_plus_monthly' | 'family_plus_yearly'; simulateOutcome: 'confirmed' | 'failed' },
  requestKey: string,
  signal: AbortSignal,
): Promise<OrderRecord> {
  const res = await request('/commerce/orders', 'POST', signal, payload, token, requestKey);
  return (await res.json()) as OrderRecord;
}

export async function cancelAutoRenew(token: string, signal: AbortSignal): Promise<SubscriptionInfo> {
  const res = await request('/commerce/subscription/cancel-renew', 'POST', signal, undefined, token);
  return (await res.json()) as SubscriptionInfo;
}

export async function getPreferences(token: string, signal: AbortSignal): Promise<UserPreferences> {
  const res = await request('/preferences', 'GET', signal, undefined, token);
  return (await res.json()) as UserPreferences;
}

export async function savePreferences(
  token: string,
  payload: UserPreferences,
  signal: AbortSignal,
): Promise<UserPreferences> {
  const res = await request('/preferences', 'PUT', signal, payload, token);
  return (await res.json()) as UserPreferences;
}

export { AuthError };
