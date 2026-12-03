import { renderToStaticMarkup } from 'react-dom/server';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import type { AckFrame } from '@/service/im/protocol';
import { useAuthStore } from '@/store/auth-store';
import { useIMStore } from '@/store/im-store';

import { ChatSubmissionProvider, useChatSubmission } from './ChatSubmission';

const { sendMessage } = vi.hoisted(() => ({ sendMessage: vi.fn() }));
vi.mock('@/service/im', () => ({ getIMService: () => ({ sendMessage }) }));
// SSR 不订阅 Store；显式读取当前快照以验证事件回调，保留真实的 Store 操作。
vi.mock('@/store/auth-store', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/store/auth-store')>();
  return { useAuthStore: Object.assign(
    (selector: (state: ReturnType<typeof actual.useAuthStore.getState>) => unknown) => selector(actual.useAuthStore.getState()),
    actual.useAuthStore,
  ) };
});
vi.mock('@/store/im-store', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/store/im-store')>();
  return { useIMStore: Object.assign(
    (selector: (state: ReturnType<typeof actual.useIMStore.getState>) => unknown) => selector(actual.useIMStore.getState()),
    actual.useIMStore,
  ) };
});

let submission: ReturnType<typeof useChatSubmission>;
// SSR 捕获事件接口以测试发送；不参与产品组件渲染。
// eslint-disable-next-line react-hooks/globals
function Capture() { submission = useChatSubmission(); return null; }
function render() { renderToStaticMarkup(<ChatSubmissionProvider threadId='thread'><Capture /></ChatSubmissionProvider>); }
function deferred() {
  let resolve!: (ack: AckFrame) => void;
  let reject!: (error: Error) => void;
  const ack = new Promise<AckFrame>((done, fail) => { resolve = done; reject = fail; });
  sendMessage.mockReturnValue({ command: { messageId: 'question' }, ack });
  return { resolve, reject };
}
const accepted: AckFrame = { type: 'ack', ok: true, requestId: 'request', timestamp: 1,
  commandType: 'message.send', threadId: 'thread', runId: 'run' };

beforeEach(() => {
  vi.clearAllMocks();
  useIMStore.getState().reset();
  useAuthStore.getState().setSession({ access_token: 'test', token_type: 'Bearer', expires_in: 900,
    user: { id: 'alice', nickname: 'Alice', phone: '13800000000' } });
  useIMStore.getState().setActiveThread('thread');
  useIMStore.getState().setThreadDetailLoadState('thread', { status: 'ready' });
  useIMStore.getState().setConnectionState({ status: 'connected', reconnectAttempts: 0,
    connectedAt: 1, disconnectedAt: null, lastError: null });
  render();
});

describe('shared chat submission', () => {
  it('synchronously locks both entrypoints and preserves the generated form text', async () => {
    const pending = deferred();
    const first = submission.send('姓名： Alice \n订阅：是');
    expect(submission.send('duplicate')).toBeNull();
    expect(submission.beginPreparation()).toBeNull();
    expect(sendMessage).toHaveBeenCalledTimes(1);
    expect(sendMessage).toHaveBeenCalledWith({ threadId: 'thread', content: '姓名： Alice \n订阅：是', modelId: undefined });
    expect(useIMStore.getState().detailsByThread.thread?.messages[0]).toMatchObject({
      id: 'question', status: 'sending', parts: null, content: '姓名： Alice \n订阅：是',
    });
    pending.resolve(accepted);
    await first;
    expect(submission.send('wait for run events')).toBeNull();
  });

  it('excludes sends during prompt preparation and releases the lock on completion', async () => {
    const pending = deferred();
    const release = submission.beginPreparation();
    expect(release).not.toBeNull();
    expect(submission.send('blocked')).toBeNull();
    expect(submission.beginPreparation()).toBeNull();
    release?.();
    const sent = submission.send('allowed');
    expect(sendMessage).toHaveBeenCalledOnce();
    pending.resolve(accepted);
    await sent;
  });

  it('marks rejected optimistic messages failed and reports the error to the originating entrypoint', async () => {
    const pending = deferred();
    const sent = submission.send('hello');
    pending.resolve({ ...accepted, ok: false, error: { code: 'DENIED', message: '拒绝发送' } });
    await expect(sent).rejects.toThrow('拒绝发送');
    expect(useIMStore.getState().detailsByThread.thread?.messages[0]).toMatchObject({
      status: 'failed', error: { code: 'DENIED' },
    });
  });

  it('does not overwrite an Envelope-confirmed message after an ACK timeout', async () => {
    const pending = deferred();
    const sent = submission.send('hello');
    useIMStore.getState().applyEnvelope({ type: 'message.completed', threadId: 'thread', messageId: 'question',
      seqId: 1, timestamp: 1, payload: { role: 'user', parts: null, content: 'hello', format: 'plain_text',
        status: 'completed', createdAt: 1, completedAt: 1, error: null } });
    pending.reject(new Error('timeout'));
    await expect(sent).resolves.toBeUndefined();
    expect(useIMStore.getState().detailsByThread.thread?.messages[0].status).toBe('completed');
  });

  it.each(['identity', 'deletion'] as const)('ignores late errors after %s', async (reason) => {
    const pending = deferred();
    const sent = submission.send('hello');
    if (reason === 'identity') { useAuthStore.getState().clearSession(); useIMStore.getState().reset(); }
    else useIMStore.setState({ detailsByThread: {} });
    const before = useIMStore.getState();
    pending.reject(new Error('late failure'));
    await expect(sent).resolves.toBeUndefined();
    expect(useIMStore.getState()).toBe(before);
  });

  it('settles the old cached message after navigation without changing the new thread', async () => {
    const pending = deferred();
    const sent = submission.send('hello');
    useIMStore.getState().setActiveThread('other');
    useIMStore.getState().addSendingMessage('other', 'new-question', 'new draft');
    const other = useIMStore.getState().detailsByThread.other;
    pending.reject(new Error('old send failed'));
    await expect(sent).rejects.toThrow('old send failed');
    expect(useIMStore.getState().detailsByThread.thread?.messages[0].status).toBe('failed');
    expect(useIMStore.getState().detailsByThread.other).toBe(other);
  });

  it.each(['disconnected', 'unready', 'signed-out', 'busy'] as const)('blocks sending while %s', (reason) => {
    if (reason === 'disconnected') useIMStore.getState().setConnectionState({
      ...useIMStore.getState().connection, status: 'disconnected',
    });
    if (reason === 'unready') useIMStore.getState().setThreadDetailLoadState('thread', { status: 'loading' });
    if (reason === 'signed-out') useAuthStore.getState().clearSession();
    if (reason === 'busy') useIMStore.getState().addSendingMessage('thread', 'existing', 'in flight');
    expect(submission.send('hello')).toBeNull();
    expect(sendMessage).not.toHaveBeenCalled();
  });
});
