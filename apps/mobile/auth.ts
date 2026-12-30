const apiUrl = process.env.EXPO_PUBLIC_API_URL;

export type Session = { username: string; token: string };

export class AuthError extends Error {
  constructor(readonly status: number) {
    super('Authentication request failed');
  }
}

export async function request(
  path: string,
  method: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE',
  signal: AbortSignal,
  body?: object,
  token?: string,
  requestKey?: string,
) {
  if (!apiUrl) {
    throw new AuthError(503);
  }
  const url = new URL(path, apiUrl);
  if (url.protocol !== 'https:' && (!__DEV__ || url.protocol !== 'http:')) {
    throw new AuthError(503);
  }

  const headers = new Headers();
  if (body) headers.set('Content-Type', 'application/json');
  if (requestKey) headers.set('Idempotency-Key', requestKey);
  if (token) headers.set('Authorization', 'Bearer ' + token);
  const response = await fetch(url.toString(), {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
    signal,
  });
  if (!response.ok) throw new AuthError(response.status);
  return response;
}

export async function register(username: string, password: string, signal: AbortSignal) {
  await request('/auth/register', 'POST', signal, { username, password });
}

export async function login(username: string, password: string, signal: AbortSignal): Promise<Session> {
  const response = await request('/auth/login', 'POST', signal, { username, password });
  const result: unknown = await response.json();
  if (typeof result === 'object' && result !== null &&
    'username' in result && typeof result.username === 'string' &&
    'token' in result && typeof result.token === 'string' && /^[a-f0-9]{64}$/.test(result.token)) {
    return { username: result.username, token: result.token };
  }
  throw new AuthError(503);
}

export async function logout(token: string, signal: AbortSignal) {
  await request('/auth/logout', 'POST', signal, undefined, token);
}

export type AgeKind = 'completed_years' | 'estimated_years' | 'birth_month';

export type FamilyProfile = {
  ageKind?: AgeKind;
  ageAsOf?: string;
  reportedAgeYears?: number;
  birthMonth?: string;
  ageMinYears?: number;
  ageMaxYears?: number;
  ageYears: number;
  childNickname?: string;
  parentName?: string;
  parentRelation?: string;
  background: string;
  personalizedGuidanceAllowed: boolean;
};

export type ProfileState = {
  invalidationEpoch?: number;
  policyVersion: string;
  consentGranted: boolean;
  consentGrantedAt?: string;
  profile: FamilyProfile | null;
};

export type ProfileInput = {
  ageKind?: AgeKind;
  ageYears?: number;
  birthMonth?: string;
  childNickname?: string;
  parentName?: string;
  parentRelation?: string;
  background: string;
  consentVersion?: string;
};

export async function requestProfile(token: string, signal: AbortSignal, input?: ProfileInput): Promise<ProfileState> {
  const response = await request('/family/profile', input ? 'PUT' : 'GET', signal, input, token);
  const state = await response.json() as ProfileState;
  if (!state || typeof state.policyVersion !== 'string' || typeof state.consentGranted !== 'boolean' ||
    (state.consentGrantedAt !== undefined && typeof state.consentGrantedAt !== 'string') ||
    (state.profile !== null && (!state.profile || !Number.isInteger(state.profile.ageYears) ||
      typeof state.profile.background !== 'string' ||
      (state.profile.childNickname !== undefined && typeof state.profile.childNickname !== 'string') ||
      (state.profile.parentName !== undefined && typeof state.profile.parentName !== 'string') ||
      (state.profile.parentRelation !== undefined && typeof state.profile.parentRelation !== 'string') ||
      typeof state.profile.personalizedGuidanceAllowed !== 'boolean'))) {
    throw new AuthError(503);
  }
  return state;
}
