import { request } from './auth';
import type { Reply } from './advisor';

export type DiaryEntry = {
  id: string;
  revision: number;
  text: string;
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
  date: string,
  existing: DiaryEntry | null,
  key: string,
): Promise<DiaryEntry> {
  const body = { text, occurredFrom: date, occurredTo: existing?.occurredFrom === date ? existing.occurredTo ?? date : date };
  const response = existing
    ? await request('/sources/' + existing.id, 'PATCH', signal, { ...body, expectedRevision: existing.revision }, token)
    : await request('/sources', 'POST', signal, { ...body, entry: 'diary' }, token, key);
  return response.json();
}

export async function checkDiary(token: string, signal: AbortSignal, id: string): Promise<Reply> {
  const response = await request('/sources/' + id + '/safety', 'POST', signal, undefined, token);
  return response.json();
}
