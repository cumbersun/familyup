import { PermissionsAndroid, Platform } from 'react-native';
import { request } from './auth';

export type TranscribeResult = {
  text: string;
  provider: string;
  simulated: boolean;
  notice?: string;
};

// Minimal base64-encoded fictional audio payload used for prototype STT fallback when native recording is unavailable.
const PROTOTYPE_AUDIO_BASE64 = 'ZmljdGlvbmFsLWF1ZGlvLXNhbXBsZQ==';

export async function requestMicrophoneAccess(): Promise<'granted' | 'denied'> {
  if (Platform.OS === 'android') {
    const result = await PermissionsAndroid.request(PermissionsAndroid.PERMISSIONS.RECORD_AUDIO, {
      title: '麦克风权限',
      message: '用于将语音转为可编辑的日记文字，录音仅临时处理，不会长期保存。',
      buttonPositive: '允许',
      buttonNegative: '暂不授权',
    });
    return result === PermissionsAndroid.RESULTS.GRANTED ? 'granted' : 'denied';
  }
  return 'granted';
}

export async function transcribeDiaryAudio(
  token: string,
  signal: AbortSignal,
  audioBase64 = PROTOTYPE_AUDIO_BASE64,
  mimeType = 'audio/m4a',
): Promise<TranscribeResult> {
  const response = await request('/diary/transcribe', 'POST', signal, {
    audioBase64,
    mimeType,
    language: 'zh',
  }, token);
  return response.json();
}
