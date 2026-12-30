import { useEffect, useRef, useState } from 'react';
import { Button, Text, TextInput } from './appearance';
import { AuthError, request } from './auth';

export function DeletionStatus({ initialReceipt, onExit }: { initialReceipt?: string; onExit: () => void }) {
  const [receipt, setReceipt] = useState(initialReceipt ?? '');
  const [feedback, setFeedback] = useState('');
  const [busy, setBusy] = useState(false);
  const pending = useRef<AbortController | null>(null);
  useEffect(() => () => pending.current?.abort(), []);

  async function lookup() {
    if (pending.current || !/^[a-f0-9]{64}$/i.test(receipt.trim())) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setFeedback('');
    try {
      const response = await request('/family/account-deletion-status', 'GET', controller.signal, undefined, receipt.trim());
      const result: { status: string; thirdPartyStatus: string } = await response.json();
      if (controller.signal.aborted) return;
      if (result.status === 'pending') {
        setFeedback('删除处理中。账号的普通业务已停用。');
      } else if (result.status === 'completed') {
        setFeedback(result.thirdPartyStatus === 'cleaned' || result.thirdPartyStatus === 'not_applicable'
          ? '服务端清理已完成。备份按保留安排到期清理。'
          : '服务端清理已完成。第三方副本仍需核验，备份按保留安排到期清理。');
      } else {
        setFeedback('清理暂未完成。请在测试环境联系项目维护者。');
      }
    } catch (error) {
      if (!controller.signal.aborted) {
        setFeedback(error instanceof AuthError && error.status === 401
          ? '查询凭证无效或已过期。'
          : '暂时无法读取删除状态，请重试。');
      }
    } finally {
      if (!controller.signal.aborted) {
        pending.current = null;
        setBusy(false);
      }
    }
  }

  return (
    <>
      <Text accessibilityRole="header">查询删除状态</Text>
      <Text>请妥善保存查询凭证。提交删除后 30 天内可用。</Text>
      <TextInput accessibilityLabel="删除查询凭证" autoCapitalize="none" autoCorrect={false}
        editable={!busy} maxLength={64} value={receipt} onChangeText={setReceipt} />
      {feedback ? <Text accessibilityLiveRegion="polite">{feedback}</Text> : null}
      <Button title="查询" disabled={busy || !/^[a-f0-9]{64}$/i.test(receipt.trim())} onPress={() => void lookup()} />
      <Button title="返回登录" onPress={onExit} />
    </>
  );
}
