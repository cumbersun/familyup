import { request } from './auth';

export async function deleteDiary(token: string, signal: AbortSignal, id: string): Promise<void> {
  await request('/sources/' + id, 'DELETE', signal, undefined, token);
}

export async function deleteConversation(token: string, signal: AbortSignal, id: string): Promise<void> {
  await request('/advisor/conversations/' + id, 'DELETE', signal, undefined, token);
}

export async function revokeConsent(token: string, signal: AbortSignal): Promise<{ revoked: boolean }> {
  const response = await request('/family/consent/revoke', 'POST', signal, undefined, token);
  return response.json();
}

export async function deleteAccount(token: string, signal: AbortSignal): Promise<{ deleted: boolean; ledgerId: string; receipt?: string }> {
  const response = await request('/family/account', 'DELETE', signal, undefined, token);
  return response.json();
}
