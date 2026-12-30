import { useEffect, useRef, useState } from 'react';
import { View } from 'react-native';
import { Button, Text, TextInput } from './appearance';
import { AuthError, request, type Session } from './auth';

const labels = {
  data_copy: '数据副本',
  support: '支持',
  report: '举报',
};

const statusLabels = {
  submitted: '已提交',
  processing: '处理中',
  completed: '已完成',
  failed: '失败',
};

type RightsRequest = {
  id: string;
  kind: keyof typeof labels;
  status: keyof typeof statusLabels;
};

export function RightsRequests({ session }: { session: Session }) {
  const [items, setItems] = useState<RightsRequest[]>([]);
  const [form, setForm] = useState<keyof typeof labels>();
  const [value, setValue] = useState('');
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [loadError, setLoadError] = useState(false);
  const [error, setError] = useState('');
  const [attempt, setAttempt] = useState(0);
  const submission = useRef<AbortController | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      try {
        const response = await request('/family/rights-requests', 'GET', controller.signal, undefined, session.token);
        const result: RightsRequest[] = await response.json();
        if (!controller.signal.aborted) setItems(result);
      } catch {
        if (!controller.signal.aborted) setLoadError(true);
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }
    void load();
    return () => controller.abort();
  }, [attempt, session.token]);

  useEffect(() => () => submission.current?.abort(), []);

  function select(next?: keyof typeof labels) {
    setValue('');
    setError('');
    setForm(next);
  }

  async function submit() {
    if (!form || !value.trim() || loading || submission.current) return;
    const controller = new AbortController();
    submission.current = controller;
    setBusy(true);
    setError('');
    try {
      const copy = form === 'data_copy';
      const response = await request(
        copy ? '/family/rights-requests/data-copy' : '/family/rights-requests/support',
        'POST',
        controller.signal,
        copy ? { username: session.username, password: value } : { kind: form, detail: value },
        session.token,
      );
      const item: RightsRequest = await response.json();
      if (!controller.signal.aborted) {
        setItems(current => [item, ...current]);
        select();
      }
    } catch (cause) {
      if (!controller.signal.aborted) {
        setError(form === 'data_copy' && cause instanceof AuthError && cause.status === 401
          ? '身份核验失败，请检查密码或重新登录。'
          : '未收到提交确认，请先刷新申请状态。');
      }
    } finally {
      if (!controller.signal.aborted) {
        submission.current = null;
        setBusy(false);
      }
    }
  }

  return (
    <View style={{ gap: 10 }}>
      <Text accessibilityRole="header">数据申请与支持</Text>
      <Text>测试申请由项目维护者受理。请仅填写虚构信息。</Text>
      {form ? (
        <>
          <Text>{form === 'data_copy' ? '申请范围为本家庭的数据。请输入登录密码核验身份。' : '请说明问题。系统仅提交你在此输入的内容。'}</Text>
          <TextInput
            accessibilityLabel={form === 'data_copy' ? '登录密码' : '问题说明'}
            placeholder={form === 'data_copy' ? '登录密码' : '问题说明'}
            secureTextEntry={form === 'data_copy'}
            multiline={form !== 'data_copy'}
            autoCapitalize="none"
            autoCorrect={false}
            editable={!busy}
            value={value}
            onChangeText={setValue}
            maxLength={form === 'data_copy' ? 512 : 1000}
          />
          {error ? <Text accessibilityLiveRegion="polite">{error}</Text> : null}
          <Button title={busy ? '正在提交…' : '提交'} disabled={busy || loading || !value.trim()} onPress={() => void submit()} />
          <Button title="取消" disabled={busy} onPress={() => select()} />
        </>
      ) : (
        <>
          <Button title="申请数据副本" onPress={() => select('data_copy')} />
          <Button title="联系支持" onPress={() => select('support')} />
          <Button title="举报有害回复" onPress={() => select('report')} />
        </>
      )}
      <Text accessibilityRole="header">申请状态</Text>
      {loading ? <Text>正在读取…</Text> : null}
      {loadError ? <Text accessibilityLiveRegion="polite">申请状态读取失败，请检查网络后刷新。</Text> : null}
      {!loading && !loadError && items.length === 0 ? <Text>暂无申请。</Text> : null}
      {items.map(item => <Text key={item.id}>{labels[item.kind]} · {statusLabels[item.status]}</Text>)}
      <Button title="刷新申请状态" disabled={loading || busy} onPress={() => {
        setLoadError(false);
        setLoading(true);
        setAttempt(current => current + 1);
      }} />
    </View>
  );
}
