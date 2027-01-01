import { AuthError, request } from './auth';

export type ShareScope = 'child_observations' | 'observations_and_plans' | 'observations_timeline_review';
export type MemberStatus = 'pending' | 'active' | 'revoked' | 'frozen_custody_dispute' | 'cancelled';

export type FamilyMember = {
  id: string;
  nickname: string;
  role: 'guardian_admin' | 'invited_caregiver';
  shareScope: ShareScope;
  status: MemberStatus;
  expiresAt?: string;
  createdAt: string;
};

export type FamilyChild = {
  id: string;
  nickname: string;
  ageYears: number;
  background: string;
  isActive: boolean;
  createdAt: string;
};

export async function listMembers(
  token: string,
  signal: AbortSignal,
): Promise<{ isolationNotice: string; members: FamilyMember[] }> {
  const res = await request('/family/members', 'GET', signal, undefined, token);
  return (await res.json()) as { isolationNotice: string; members: FamilyMember[] };
}

export async function inviteMember(
  token: string,
  payload: { nickname: string; shareScope: ShareScope; expiresHours?: number },
  signal: AbortSignal,
): Promise<FamilyMember> {
  const res = await request('/family/members/invite', 'POST', signal, payload, token);
  return (await res.json()) as FamilyMember;
}

export async function updateMember(
  token: string,
  id: string,
  payload: { shareScope?: ShareScope; status?: MemberStatus },
  signal: AbortSignal,
): Promise<FamilyMember> {
  const res = await request(`/family/members/${encodeURIComponent(id)}`, 'PATCH', signal, payload, token);
  return (await res.json()) as FamilyMember;
}

export async function listChildren(token: string, signal: AbortSignal): Promise<FamilyChild[]> {
  const res = await request('/family/children', 'GET', signal, undefined, token);
  const data = (await res.json()) as { children: FamilyChild[] };
  return data.children || [];
}

export async function createChild(
  token: string,
  payload: {
    nickname: string;
    ageYears: number;
    background?: string;
    guardianConsentConfirmed: boolean;
    activate?: boolean;
  },
  signal: AbortSignal,
): Promise<FamilyChild> {
  const res = await request('/family/children', 'POST', signal, payload, token);
  return (await res.json()) as FamilyChild;
}

export async function activateChild(token: string, id: string, signal: AbortSignal): Promise<FamilyChild> {
  const res = await request(`/family/children/${encodeURIComponent(id)}/activate`, 'POST', signal, undefined, token);
  return (await res.json()) as FamilyChild;
}

export { AuthError };
