import { request } from './auth';

export type Conversation = { id: string; cursor: string; title: string };
export type ScienceCitation = { id: string; version: string; title?: string; source?: string; limitations?: string };

export type Reply = {
  state: 'pending' | 'generating' | 'failed' | 'completed' | 'cancelled' | 'invalidated';
  code?: string;
  reply?: string;
  notice?: string;
  scienceCitations?: ScienceCitation[];
  knowledgeVersion?: string;
  contextSources?: { id: string; revision: number }[];
};
export type Message = { id: string; cursor: string; text: string; result: Reply; feedbackFor?: string };

const advisorPath = '/advisor/conversations';

export async function listConversations(token: string, signal: AbortSignal, before?: string): Promise<Conversation[]> {
  const response = await request(advisorPath + (before ? '?before=' + before : ''), 'GET', signal, undefined, token);
  return response.json();
}

export async function createConversation(token: string, signal: AbortSignal, key: string, title: string): Promise<Conversation> {
  const response = await request(advisorPath, 'POST', signal, { title }, token, key);
  return response.json();
}

export async function listMessages(token: string, signal: AbortSignal, id: string, before?: string): Promise<Message[]> {
  const path = advisorPath + '/' + id + '/messages' + (before ? '?before=' + before : '');
  const response = await request(path, 'GET', signal, undefined, token);
  return response.json();
}

export async function saveMessage(token: string, signal: AbortSignal, id: string, text: string, key: string, feedbackFor?: string): Promise<Message> {
  const response = await request(advisorPath + '/' + id + '/messages', 'POST', signal, { text, feedbackFor }, token, key);
  return response.json();
}

export async function requestReply(token: string, signal: AbortSignal, id: string, key: string): Promise<Reply> {
  const response = await request('/advisor/messages/' + id + '/reply', 'POST', signal, undefined, token, key);
  return response.json();
}

export async function cancelReply(token: string, signal: AbortSignal, id: string, key: string): Promise<boolean> {
  const response = await request('/advisor/messages/' + id + '/reply/cancel', 'POST', signal, undefined, token, key);
  const result: { state: string } = await response.json();
  return result.state === 'cancelled';
}
