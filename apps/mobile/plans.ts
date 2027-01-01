import { AuthError, request } from './auth';
import type { CognitionBlockSummary } from './growth';

export type PlanStatus = 'draft' | 'active' | 'paused' | 'completed' | 'terminated';

export type PlanVersion = {
  version: number;
  goal: string;
  scenario: string;
  strategy: string;
  observePoint: string;
  stopCondition: string;
  reason?: string;
  startedAt: string;
  endedAt?: string;
};

export type PlanFeedback = {
  id: string;
  planVersion?: number;
  sourceId?: string;
  sourceKind: 'independent' | 'diary' | 'advisor';
  isExecuted: boolean;
  actionOrReason: string;
  occurredAtText?: string;
  childReaction?: string;
  parentFeeling?: string;
  adverseEffect?: string;
  duringPause: boolean;
  createdAt: string;
};

export type PracticePlan = {
  id: string;
  title: string;
  subject: 'child' | 'parent' | 'family';
  cycle?: string;
  status: PlanStatus;
  currentVersion: number;
  hasAdverse: boolean;
  updatedAt: string;
  versions?: PlanVersion[];
  feedbacks?: PlanFeedback[];
};

export type PlanWritePayload = {
  title: string;
  subject: 'child' | 'parent' | 'family';
  cycle: string;
  confirmStart: boolean;
  goal: string;
  scenario: string;
  strategy: string;
  observePoint: string;
  stopCondition: string;
  reason: string;
};

export type GrowthReview = {
  disclaimer: string;
  observations: CognitionBlockSummary[];
  practices: {
    planId: string;
    planTitle: string;
    planVersion?: number;
    isExecuted: boolean;
    actionOrReason: string;
    adverseEffect?: string;
    duringPause: boolean;
    createdAt: string;
  }[];
  adverseItems: {
    planId: string;
    planTitle: string;
    adverseEffect?: string;
  }[];
};

export async function listPlans(token: string, status: string, signal: AbortSignal): Promise<PracticePlan[]> {
  const qs = status && status !== 'all' ? `?status=${encodeURIComponent(status)}` : '';
  const res = await request(`/growth/plans${qs}`, 'GET', signal, undefined, token);
  const data = (await res.json()) as { plans: PracticePlan[] };
  return data.plans || [];
}

export async function getPlan(token: string, id: string, signal: AbortSignal): Promise<PracticePlan> {
  const res = await request(`/growth/plans/${encodeURIComponent(id)}`, 'GET', signal, undefined, token);
  return (await res.json()) as PracticePlan;
}

export async function createPlan(token: string, payload: PlanWritePayload, signal: AbortSignal): Promise<PracticePlan> {
  const res = await request('/growth/plans', 'POST', signal, payload, token);
  return (await res.json()) as PracticePlan;
}

export async function updatePlan(
  token: string,
  id: string,
  payload: PlanWritePayload,
  signal: AbortSignal,
): Promise<PracticePlan> {
  const res = await request(`/growth/plans/${encodeURIComponent(id)}`, 'PATCH', signal, payload, token);
  return (await res.json()) as PracticePlan;
}

export async function changePlanStatus(
  token: string,
  id: string,
  status: PlanStatus,
  signal: AbortSignal,
): Promise<PracticePlan> {
  const res = await request(`/growth/plans/${encodeURIComponent(id)}/status`, 'POST', signal, { status }, token);
  return (await res.json()) as PracticePlan;
}

export async function addPlanFeedback(
  token: string,
  planId: string,
  payload: {
    planVersion?: number;
    sourceKind: 'independent' | 'diary' | 'advisor';
    isExecuted: boolean;
    actionOrReason: string;
    occurredAtText?: string;
    childReaction?: string;
    parentFeeling?: string;
    adverseEffect?: string;
  },
  requestKey: string,
  signal: AbortSignal,
): Promise<PlanFeedback> {
  const res = await request(
    `/growth/plans/${encodeURIComponent(planId)}/feedbacks`,
    'POST',
    signal,
    payload,
    token,
    requestKey,
  );
  return (await res.json()) as PlanFeedback;
}

export async function fetchGrowthReview(token: string, signal: AbortSignal): Promise<GrowthReview> {
  const res = await request('/growth/review', 'GET', signal, undefined, token);
  return (await res.json()) as GrowthReview;
}

export { AuthError };
