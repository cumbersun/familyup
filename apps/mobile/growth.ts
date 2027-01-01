import { AuthError, request } from './auth';

export type CognitionBlockSummary = {
  id: string;
  eventId: string;
  kind: string;
  text: string;
  domains: string[];
  sources: { id: string; revision: number }[];
};

export type GrowthOverview = {
  cognitionVersion: number;
  recentBlocks: CognitionBlockSummary[];
  portraitBlocks: CognitionBlockSummary[];
  eventCount: number;
  unknownTimeCount: number;
};

export type GrowthEventSource = {
  id: string;
  revision: number;
  entry: string;
  title?: string;
};

export type GrowthEventItem = {
  id: string;
  subject: string;
  kind: string;
  domains: string[];
  description: string;
  occurredFrom?: string;
  occurredTo?: string;
  timePrecision: 'exact' | 'approx' | 'unknown';
  possibleDuplicateOf?: string;
  createdAt: string;
  sources: GrowthEventSource[];
};

export type GrowthTimeline = {
  domains: string[];
  knownEvents: GrowthEventItem[];
  unknownEvents: GrowthEventItem[];
};

export async function fetchGrowthOverview(token: string, signal: AbortSignal): Promise<GrowthOverview> {
  const response = await request('/growth/overview', 'GET', signal, undefined, token);
  return (await response.json()) as GrowthOverview;
}

export async function fetchGrowthTimeline(
  token: string,
  params: { domain?: string; timePrecision?: 'all' | 'known' | 'unknown' },
  signal: AbortSignal,
): Promise<GrowthTimeline> {
  const qs = new URLSearchParams();
  if (params.domain && params.domain !== 'all') qs.set('domain', params.domain);
  if (params.timePrecision && params.timePrecision !== 'all') qs.set('timePrecision', params.timePrecision);
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  const response = await request(`/growth/timeline${suffix}`, 'GET', signal, undefined, token);
  return (await response.json()) as GrowthTimeline;
}

export async function fetchGrowthEventDetail(token: string, id: string, signal: AbortSignal): Promise<GrowthEventItem> {
  const response = await request(`/growth/events/${encodeURIComponent(id)}`, 'GET', signal, undefined, token);
  return (await response.json()) as GrowthEventItem;
}

export async function appendGrowthObservation(
  token: string,
  eventId: string,
  payload: { subject: 'child' | 'parent' | 'family'; text: string; occurredFrom?: string; occurredTo?: string },
  requestKey: string,
  signal: AbortSignal,
): Promise<{ id: string }> {
  const response = await request(
    `/growth/events/${encodeURIComponent(eventId)}/observations`,
    'POST',
    signal,
    payload,
    token,
    requestKey,
  );
  return (await response.json()) as { id: string };
}

export { AuthError };
