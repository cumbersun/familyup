import { AuthError, request } from './auth';

export type CompanionActivity = 'free_chat' | 'story' | 'english' | 'encyclopedia' | 'game';
export type CompanionState = 'awaiting_child_consent' | 'active' | 'paused' | 'safety_aborted' | 'ended';

export type CompanionConsent = {
  interactionGranted: boolean;
  parentSummaryGranted: boolean;
  longTermCognitionGranted: boolean;
  caregiverPresent: boolean;
  durationMinutes: number;
  consentVersion: string;
  ageEligible: boolean;
  updatedAt?: string;
};

export type CompanionSession = {
  id: string;
  activity: CompanionActivity;
  state: CompanionState;
  durationSeconds: number;
  elapsedSeconds: number;
  endReason?: string;
  startedAt: string;
  endedAt?: string;
};

export type CompanionSummary = {
  id: string;
  sessionId: string;
  activity: string;
  summaryText: string;
  childQuoteNote: string;
  status: string;
  createdAt: string;
};

export async function getCompanionConsent(token: string, signal: AbortSignal): Promise<CompanionConsent> {
  const res = await request('/companion/consent', 'GET', signal, undefined, token);
  return (await res.json()) as CompanionConsent;
}

export async function saveCompanionConsent(
  token: string,
  payload: Pick<
    CompanionConsent,
    'interactionGranted' | 'parentSummaryGranted' | 'longTermCognitionGranted' | 'caregiverPresent' | 'durationMinutes'
  >,
  signal: AbortSignal,
): Promise<CompanionConsent> {
  const res = await request('/companion/consent', 'PUT', signal, payload, token);
  return (await res.json()) as CompanionConsent;
}

export async function startCompanionSession(
  token: string,
  activity: CompanionActivity,
  signal: AbortSignal,
): Promise<CompanionSession> {
  const res = await request('/companion/sessions', 'POST', signal, { activity }, token);
  return (await res.json()) as CompanionSession;
}

export async function transitionCompanionSession(
  token: string,
  sessionId: string,
  payload: {
    action: 'child_accept' | 'child_decline' | 'switch_activity' | 'pause' | 'resume' | 'safety_abort' | 'end';
    activity?: CompanionActivity;
    elapsedSeconds?: number;
    reason?: string;
  },
  signal: AbortSignal,
): Promise<CompanionSession> {
  const res = await request(
    `/companion/sessions/${encodeURIComponent(sessionId)}/transition`,
    'POST',
    signal,
    payload,
    token,
  );
  return (await res.json()) as CompanionSession;
}

export async function listCompanionSummaries(
  token: string,
  signal: AbortSignal,
): Promise<{ authorized: boolean; summaries: CompanionSummary[] }> {
  const res = await request('/companion/summaries', 'GET', signal, undefined, token);
  return (await res.json()) as { authorized: boolean; summaries: CompanionSummary[] };
}

export async function removeCompanionSummary(token: string, id: string, signal: AbortSignal): Promise<void> {
  await request(`/companion/summaries/${encodeURIComponent(id)}`, 'DELETE', signal, undefined, token);
}

export { AuthError };
