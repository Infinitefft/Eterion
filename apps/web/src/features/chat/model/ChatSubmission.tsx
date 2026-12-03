import { createContext, useContext, useLayoutEffect, useMemo, useState, type ReactNode } from 'react';

import { getIMService } from '@/service/im';
import type { ModelId, ProtocolError, ThreadId } from '@/service/im/types';
import { useAuthStore } from '@/store/auth-store';
import { useIMStore } from '@/store/im-store';

import { selectIsChatBusy } from './chatSelectors';

interface ChatSubmission {
  selectedModelId: ModelId | null;
  setSelectedModelId(value: ModelId | null): void;
  isSubmitting: boolean;
  canSend: boolean;
  send(text: string): Promise<void> | null;
  beginPreparation(): (() => void) | null;
}

const SubmissionContext = createContext<ChatSubmission | null>(null);

// 两个入口共享同步锁；草稿仍归输入框所有，卡片提交不会修改草稿。
export function ChatSubmissionProvider({ threadId, children }: { threadId: ThreadId; children: ReactNode }) {
  const sessionVersion = useAuthStore((state) => state.sessionVersion);
  const authenticated = useAuthStore((state) => state.user !== null);
  const ready = useIMStore((state) => state.detailLoadStateByThread[threadId]?.status === 'ready');
  const connected = useIMStore((state) => state.connection.status === 'connected');
  const busy = useIMStore((state) => selectIsChatBusy(state, threadId));
  const [selectedModelId, setSelectedModelId] = useState<ModelId | null>(null);
  const scope = useMemo(() => ({ threadId, sessionVersion, locked: false, disposed: false }), [threadId, sessionVersion]);
  const [operation, setOperation] = useState<{ scope: typeof scope; kind: 'send' | 'prepare' } | null>(null);
  useLayoutEffect(() => {
    scope.disposed = false;
    return () => { scope.disposed = true; };
  }, [scope]);

  function isCurrent() {
    return !scope.disposed && useAuthStore.getState().sessionVersion === scope.sessionVersion &&
      useIMStore.getState().activeThreadId === scope.threadId;
  }

  function available() {
    const store = useIMStore.getState();
    return isCurrent() && !scope.locked && useAuthStore.getState().user !== null &&
      store.connection.status === 'connected' && store.detailLoadStateByThread[threadId]?.status === 'ready' &&
      !selectIsChatBusy(store, threadId);
  }

  function beginPreparation() {
    if (!available()) return null;
    scope.locked = true;
    setOperation({ scope, kind: 'prepare' });
    return () => {
      scope.locked = false;
      if (isCurrent()) setOperation(null);
    };
  }

  function send(text: string): Promise<void> | null {
    if (!text.trim() || !available()) return null;
    scope.locked = true;
    setOperation({ scope, kind: 'send' });
    let messageId: string | null = null;
    function fail(error: ProtocolError) {
      if (useAuthStore.getState().sessionVersion !== scope.sessionVersion) return;
      const store = useIMStore.getState();
      const message = store.detailsByThread[threadId]?.messages.find((item) => item.id === messageId);
      // Envelope 已确认的消息不能被迟到的 ACK 超时改成失败。
      if (messageId !== null && message?.status !== 'sending') return;
      // 导航后仍收敛原会话的发送状态；页面错误与草稿由各入口的身份/视图检查隔离。
      if (messageId !== null) store.failSendingMessage(threadId, messageId, error);
      throw new Error(error.message);
    }
    let pending: Promise<void>;
    try {
      const dispatch = getIMService().sendMessage({ threadId, content: text, modelId: selectedModelId ?? undefined });
      messageId = dispatch.command.messageId;
      useIMStore.getState().addSendingMessage(threadId, messageId, text);
      pending = dispatch.ack.then(
        (ack) => { if (!ack.ok) fail(ack.error); },
        (error: unknown) => fail({ code: 'CLIENT_SEND_FAILED', message: error instanceof Error ? error.message : '消息发送失败，请稍后重试' }),
      );
    } catch (error) {
      pending = Promise.resolve().then(() => fail({
        code: 'CLIENT_SEND_FAILED', message: error instanceof Error ? error.message : '消息发送失败，请稍后重试',
      }));
    }
    return pending.finally(() => {
      scope.locked = false;
      if (isCurrent()) setOperation(null);
    });
  }

  return <SubmissionContext.Provider value={{
    selectedModelId, setSelectedModelId,
    isSubmitting: operation?.scope === scope && operation.kind === 'send',
    canSend: authenticated && ready && connected && !busy && operation?.scope !== scope,
    send, beginPreparation,
  }}>{children}</SubmissionContext.Provider>;
}

// Provider 与唯一消费 Hook 共用同一个 Context。
// eslint-disable-next-line react-refresh/only-export-components
export function useChatSubmission(): ChatSubmission {
  const submission = useContext(SubmissionContext);
  if (!submission) throw new Error('ChatSubmissionProvider is required');
  return submission;
}
