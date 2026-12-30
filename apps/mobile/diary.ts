import { request } from './auth';
import type { Conversation, Reply, ScienceCitation } from './advisor';

export type DiaryEntry = {
  id: string;
  revision: number;
  text: string;
  title?: string;
  occurredFrom?: string;
  occurredTo?: string;
  savedAt: string;
  recordedAt?: string;
};

export async function listDiary(token: string, signal: AbortSignal, before?: string): Promise<DiaryEntry[]> {
  const response = await request('/diary' + (before ? '?before=' + before : ''), 'GET', signal, undefined, token);
  return response.json();
}

export async function readDiary(token: string, signal: AbortSignal, id: string): Promise<DiaryEntry> {
  const response = await request('/sources/' + id, 'GET', signal, undefined, token);
  return response.json();
}

export async function saveDiary(
  token: string,
  signal: AbortSignal,
  text: string,
  title: string,
  date: string,
  existing: DiaryEntry | null,
  key: string,
): Promise<DiaryEntry> {
  const body = { text, title, occurredFrom: date, occurredTo: existing?.occurredFrom === date ? existing.occurredTo ?? date : date };
  const response = existing
    ? await request('/sources/' + existing.id, 'PATCH', signal, { ...body, expectedRevision: existing.revision }, token)
    : await request('/sources', 'POST', signal, { ...body, entry: 'diary' }, token, key);
  return response.json();
}

export type DiarySafety = Reply & {
  risk?: 'allowed' | 'response_required' | 'unknown';
  revision?: number;
  invalidationEpoch?: number;
};

export async function checkDiary(token: string, signal: AbortSignal, id: string): Promise<DiarySafety> {
  const response = await request('/sources/' + id + '/safety', 'POST', signal, undefined, token);
  return response.json();
}

export type DiaryAnalysis = {
  state: 'idle' | 'pending' | 'running' | 'completed' | 'failed';
  code?: string;
  revision: number;
  safetyState: "unchecked" | "completed" | "failed";
  risk: "allowed" | "response_required" | "unknown";
  delivery: "withheld" | "available";
  invalidationEpoch: number;
  observation?: string;
  scienceCitations?: ScienceCitation[];
  knowledgeVersion?: string;
  notice?: string;
};

export async function readDiaryAnalysis(token: string, signal: AbortSignal, id: string): Promise<DiaryAnalysis> {
  const response = await request('/diary/' + id + '/analysis', 'GET', signal, undefined, token);
  return response.json();
}

export async function startDiaryAnalysis(token: string, signal: AbortSignal, id: string, key: string): Promise<DiaryAnalysis> {
  const response = await request('/diary/' + id + '/analysis', 'POST', signal, undefined, token, key);
  return response.json();
}

export async function openDiaryConversation(token: string, signal: AbortSignal, id: string): Promise<Conversation> {
  const response = await request('/diary/' + id + '/conversation', 'POST', signal, undefined, token);
  return response.json();
}
