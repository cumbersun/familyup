const apiUrl = process.env.EXPO_PUBLIC_API_URL;

export type Session = { username: string; token: string };

export class AuthError extends Error {
  constructor(readonly status: number) {
    super('Authentication request failed');
  }
}

async function request(
  path: string,
  method: 'GET' | 'POST',
  signal: AbortSignal,
  credentials?: { username: string; password: string },
  token?: string,
) {
  if (!apiUrl) {
    throw new AuthError(503);
  }
  const url = new URL(path, apiUrl);
  if (url.protocol !== 'https:' && (!__DEV__ || url.protocol !== 'http:')) {
    throw new AuthError(503);
  }

  const headers = new Headers();
  if (credentials) headers.set('Content-Type', 'application/json');
  if (token) headers.set('Authorization', 'Bearer ' + token);
  const response = await fetch(url.toString(), {
    method,
    headers,
    body: credentials ? JSON.stringify(credentials) : undefined,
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

export async function checkSession(token: string, signal: AbortSignal) {
  await request('/auth/session', 'GET', signal, undefined, token);
}
