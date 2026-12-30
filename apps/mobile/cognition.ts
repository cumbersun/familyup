import { request } from './auth';
import type { DiaryEntry } from './diary';

export type CognitionSource = { id: string; revision: number };
export type CognitionBlock = {
  id: string;
  kind: 'observation' | 'practice' | 'feedback' | 'correction_fact' | 'correction_interpretation';
  text: string;
  sources: CognitionSource[];
};
export type Cognition = { version: number; manifest: CognitionBlock[] };
export type CorrectionKind = 'interpretation' | 'fact';

export async function readCognition(token: string, signal: AbortSignal): Promise<Cognition> {
  const response = await request('/family/cognition', 'GET', signal, undefined, token);
  return response.json();
}

export async function readCognitionSource(token: string, signal: AbortSignal, id: string): Promise<DiaryEntry> {
  const response = await request('/sources/' + id, 'GET', signal, undefined, token);
  return response.json();
}

export async function correctCognition(
  token: string,
  signal: AbortSignal,
  blockId: string,
  kind: CorrectionKind,
  text: string,
  key: string,
) {
  await request('/family/cognition/corrections', 'POST', signal, { blockId, kind, text }, token, key);
}

export async function addCognitionObservation(
  token: string,
  signal: AbortSignal,
  blockId: string,
  text: string,
  key: string,
  date: string,
) {
  const occurrence = date ? { occurredFrom: date, occurredTo: date } : {};
  await request('/family/cognition/observations', 'POST', signal, { blockId, text, ...occurrence }, token, key);
}
