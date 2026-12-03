import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { fetchThreadSnapshot } from '@/api/im';
import { useAuthStore } from '@/store/auth-store';
import { useIMStore } from '@/store/im-store';

import { destroyIMService, getIMService, synchronizeThread } from './index';

import type { IMServiceListener } from './imService';
import type { ServerThreadEvent } from './protocol';
import type { IMConnectionState, IMTransportListener } from './transport';
import type { ThreadSnapshot } from './types';

const transport = vi.hoisted<{
  listener: IMTransportListener | null;
  state: IMConnectionState;
}>(() => ({
  listener: null,
  state: {
    status: 'connected',
    reconnectAttempts: 0,
    connectedAt: 1,
    disconnectedAt: null,
    lastError: null,
  },
}));

vi.mock('@/api/im', () => ({
  createIMTicket: vi.fn(),
  fetchThreadSnapshot: vi.fn(),
}));

vi.mock('./transport', () => ({
  WebSocketTransport: class {
    getState() {
      return transport.state;
    }

    subscribe(listener: IMTransportListener) {
      transport.listener = listener;
      return () => { transport.listener = null; };
    }

    connect() {
      return Promise.resolve();
    }

    disconnect() {
      transport.state = { ...transport.state, status: 'disconnected', disconnectedAt: 2 };
      transport.listener?.({ type: 'state.changed', state: transport.state });
    }

    send = vi.fn<(data: string) => void>();
  },
}));

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: Error) => void;
  const promise = new Promise<T>((resolvePromise, rejectPromise) => {
    resolve = resolvePromise;
    reject = rejectPromise;
  });
  return { promise, resolve, reject };
}

function snapshot(threadId = 'thread-a'): ThreadSnapshot {
  return {
    thread: { id: threadId, title: '会话', createdAt: 1, updatedAt: 2 },
    messages: [{
      id: 'assistant-a', threadId, runId: 'run-a', role: 'assistant',
      parts: null, format: 'plain_text', content: 'AB', status: 'streaming',
      createdAt: 1, completedAt: null, error: null,
    }],
    runs: [],
    blocks: [],
    lastSeqId: 2,
  };
}

function emit(event: ServerThreadEvent) {
  transport.listener?.({ type: 'message.received', data: JSON.stringify(event) });
}

function emitDelta(seqId: number, delta: string) {
  emit({
    type: 'message.content', threadId: 'thread-a', runId: 'run-a',
    messageId: 'assistant-a', seqId, timestamp: seqId, payload: { type: 'text.delta', text: delta },
  });
}

beforeEach(() => {
  vi.resetAllMocks();
  useIMStore.getState().reset();
  useAuthStore.getState().setSession({
    access_token: 'test-token', token_type: 'Bearer', expires_in: 900,
    user: { id: 'alice', nickname: 'Alice', phone: '13800000000' },
  });
  transport.state = {
    status: 'connected', reconnectAttempts: 0, connectedAt: 1,
    disconnectedAt: null, lastError: null,
  };
});

afterEach(() => {
  destroyIMService();
  useIMStore.getState().reset();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe('animation frame delta updates', () => {
  let paint: () => void;
  beforeEach(() => {
    vi.useFakeTimers();
    const frames = new Map<number, FrameRequestCallback>();
    let nextId = 0;
    vi.stubGlobal('requestAnimationFrame', (callback: FrameRequestCallback) => {
      frames.set(++nextId, callback);
      return nextId;
    });
    vi.stubGlobal('cancelAnimationFrame', (id: number) => frames.delete(id));
    paint = () => {
      const callbacks = [...frames.values()];
      frames.clear();
      callbacks.forEach((callback) => callback(0));
    };
  });

  async function load() {
    vi.mocked(fetchThreadSnapshot).mockResolvedValueOnce(snapshot());
    await synchronizeThread('thread-a');
  }

  it('commits a burst of thinking and body deltas in one store notification', async () => {
    await load();
    const changed = vi.fn();
    const unsubscribe = useIMStore.subscribe(changed);
    emit({ type: 'thinking.delta', threadId: 'thread-a', runId: 'run-a', thinkingId: 'thought-a',
      seqId: 3, timestamp: 3, payload: { delta: '思考', contentOffset: 2 } });
    for (let seqId = 4; seqId < 104; seqId++) emitDelta(seqId, '字');
    expect(changed).not.toHaveBeenCalled();
    paint();
    expect(changed).toHaveBeenCalledTimes(1);
    const detail = useIMStore.getState().detailsByThread['thread-a'];
    expect(detail?.messages[0].content).toBe(`AB${'字'.repeat(100)}`);
    expect(detail?.blocks[0]).toMatchObject({ content: '思考', contentOffset: 2 });
    unsubscribe();
  });

  it('flushes before completion and never appends stale text afterward', async () => {
    await load();
    emitDelta(3, 'C');
    emit({ type: 'message.completed', threadId: 'thread-a', runId: 'run-a', messageId: 'assistant-a',
      seqId: 4, timestamp: 4, payload: { role: 'assistant', parts: null, format: 'plain_text', content: 'ABC',
        status: 'completed', createdAt: 1, completedAt: 4, error: null } });
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0])
      .toMatchObject({ content: 'ABC', status: 'completed' });
    paint();
    vi.advanceTimersByTime(100);
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0].content).toBe('ABC');
  });

  it('does not duplicate buffered text after snapshot replacement', async () => {
    await load();
    emitDelta(3, 'C');
    const recovered = snapshot();
    recovered.lastSeqId = 3;
    recovered.messages[0].content = 'ABC';
    vi.mocked(fetchThreadSnapshot).mockResolvedValueOnce(recovered);
    await synchronizeThread('thread-a');
    paint();
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0].content).toBe('ABC');
  });

  it('flushes in a hidden tab and discards pending text on reset', async () => {
    await load();
    emitDelta(3, 'C');
    vi.advanceTimersByTime(100);
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0].content).toBe('ABC');
    emitDelta(4, 'D');
    useIMStore.getState().reset();
    paint();
    vi.advanceTimersByTime(100);
    expect(useIMStore.getState().detailsByThread).toEqual({});
  });

  it('batches nodes and flushes block boundaries without resetting user edits', async () => {
    await load();
    emit({ type: 'message.content', threadId: 'thread-a', runId: 'run-a', messageId: 'assistant-a',
      seqId: 3, timestamp: 3,
      payload: { type: 'ui.start', block: { id: 'form', initialState: { name: '' } } } });
    useIMStore.getState().updateUIField('thread-a', 'assistant-a', 'form', 'name', 'Alice');
    emit({ type: 'message.content', threadId: 'thread-a', runId: 'run-a', messageId: 'assistant-a',
      seqId: 4, timestamp: 4, payload: { type: 'ui.node', blockId: 'form',
        node: { id: 'root', parentId: null, type: 'card', label: 'Form' } } });
    const before = useIMStore.getState().detailsByThread['thread-a'];
    expect(before?.messages[0].parts?.[0]).toMatchObject({ block: { tree: null } });
    emit({ type: 'message.content', threadId: 'thread-a', runId: 'run-a', messageId: 'assistant-a',
      seqId: 5, timestamp: 5, payload: { type: 'ui.end', blockId: 'form' } });
    const detail = useIMStore.getState().detailsByThread['thread-a'];
    expect(detail?.messages[0].parts?.[0]).toMatchObject({ block: { tree: { id: 'root', children: [] } } });
    expect(detail?.uiInteractions?.['assistant-a'].form.values.name).toBe('Alice');
    paint();
    expect(useIMStore.getState().detailsByThread['thread-a']).toBe(detail);
  });

  it('flushes nodes before warnings and discards queued nodes after thread deletion', async () => {
    await load();
    emit({ type: 'message.content', threadId: 'thread-a', runId: 'run-a', messageId: 'assistant-a',
      seqId: 3, timestamp: 3,
      payload: { type: 'ui.start', block: { id: 'form', initialState: {} } } });
    emit({ type: 'message.content', threadId: 'thread-a', runId: 'run-a', messageId: 'assistant-a',
      seqId: 4, timestamp: 4, payload: { type: 'ui.node', blockId: 'form',
        node: { id: 'root', parentId: null, type: 'card', label: 'Form' } } });
    emit({ type: 'message.content', threadId: 'thread-a', runId: 'run-a', messageId: 'assistant-a',
      seqId: 5, timestamp: 5, payload: { type: 'warning', code: 'invalid_ui', message: 'invalid node' } });
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0]).toMatchObject({
      status: 'streaming', contentWarnings: [{ message: 'invalid node' }],
      parts: [{ type: 'ui', block: { tree: { id: 'root' } } }],
    });
    emit({ type: 'message.content', threadId: 'thread-a', runId: 'run-a', messageId: 'assistant-a',
      seqId: 6, timestamp: 6, payload: { type: 'ui.node', blockId: 'form',
        node: { id: 'child', parentId: 'root', type: 'card', label: 'Child' } } });
    useIMStore.setState({ detailsByThread: {} });
    paint();
    expect(useIMStore.getState().detailsByThread['thread-a']).toBeUndefined();
  });

  it.each(['identity', 'destroy'] as const)('discards scheduled text on %s changes', async (reason) => {
    await load();
    emitDelta(3, 'C');
    if (reason === 'identity') useAuthStore.getState().clearSession();
    else destroyIMService();
    paint();
    vi.advanceTimersByTime(100);
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0].content).toBe('AB');
  });
});

describe('thread snapshot synchronization', () => {
  it('recovers missing UI nodes from a snapshot and applies buffered nodes exactly once', async () => {
    const initial = snapshot();
    initial.messages[0].parts = [{ type: 'ui', id: 'form', block: {
      id: 'form', initialState: { name: '' }, tree: null,
    } }];
    vi.mocked(fetchThreadSnapshot).mockResolvedValueOnce(initial);
    await synchronizeThread('thread-a');
    useIMStore.getState().updateUIField('thread-a', 'assistant-a', 'form', 'name', 'Alice');
    const response = deferred<ThreadSnapshot>();
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise);
    const child: ServerThreadEvent = {
      type: 'message.content', threadId: 'thread-a', runId: 'run-a', messageId: 'assistant-a',
      seqId: 4, timestamp: 4, payload: { type: 'ui.node', blockId: 'form', node: {
        id: 'input', parentId: 'root', type: 'input', label: 'Name', bind: 'name',
      } },
    };
    emit(child); // The root event at sequence 3 is missing.
    await Promise.resolve();
    const recovered = snapshot();
    recovered.lastSeqId = 3;
    recovered.messages[0].parts = [{ type: 'ui', id: 'form', block: {
      id: 'form', initialState: { name: '' },
      tree: { id: 'root', type: 'card', label: 'Form', children: [] },
    } }];
    const pending = synchronizeThread('thread-a');
    response.resolve(recovered);
    await pending;
    emit(child);
    const detail = useIMStore.getState().detailsByThread['thread-a'];
    expect(detail?.messages[0].parts?.[0]).toMatchObject({ block: { tree: {
      children: [{ id: 'input', bind: 'name' }],
    } } });
    expect(detail?.uiInteractions?.['assistant-a'].form.values.name).toBe('Alice');
  });

  it('recovers a missing delta and delivers buffered completion events once', async () => {
    vi.mocked(fetchThreadSnapshot).mockResolvedValueOnce(snapshot());
    await synchronizeThread('thread-a');
    const response = deferred<ThreadSnapshot>();
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise);
    const listener = vi.fn<IMServiceListener>();
    getIMService().subscribe(listener);
    emitDelta(4, 'D'); // 3 never arrives.
    await Promise.resolve();
    expect(fetchThreadSnapshot).toHaveBeenCalledTimes(2);
    const recovered = snapshot();
    recovered.lastSeqId = 3;
    recovered.messages[0].content = 'ABC';
    const completed: ServerThreadEvent = {
      type: 'message.completed', threadId: 'thread-a', runId: 'run-a',
      messageId: 'assistant-a', seqId: 5, timestamp: 5,
      payload: { role: 'assistant', parts: null, format: 'plain_text', content: 'ABCD',
        status: 'completed', createdAt: 1, completedAt: 5, error: null },
    };
    emit(completed);
    emit({
      type: 'run.status', threadId: 'thread-a', runId: 'run-a', seqId: 6, timestamp: 6,
      payload: { modelId: 'test', inputMessageId: 'user-a', outputMessageId: 'assistant-a',
        status: 'completed', createdAt: 1, startedAt: 1, completedAt: 6, error: null },
    });
    const pending = synchronizeThread('thread-a');
    response.resolve(recovered);
    await pending;
    emitDelta(4, 'D');
    emit(completed);
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0])
      .toMatchObject({ content: 'ABCD', status: 'completed' });
    expect(useIMStore.getState().detailsByThread['thread-a']?.runs[0].status).toBe('completed');
    expect(listener.mock.calls.filter(([event]) => event.kind === 'envelope')).toHaveLength(3);
  });

  it('fetches another snapshot when resuming reveals a new gap', async () => {
    const response = deferred<ThreadSnapshot>();
    const recovered = snapshot();
    recovered.lastSeqId = 4;
    recovered.messages[0].content = 'ABCD';
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise)
      .mockResolvedValueOnce(recovered);
    const pending = synchronizeThread('thread-a');
    await Promise.resolve();
    emitDelta(3, 'C');
    emitDelta(5, 'E'); // 4 is missing while the first snapshot is in flight.
    response.resolve(snapshot());
    await pending;
    expect(fetchThreadSnapshot).toHaveBeenCalledTimes(2);
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0].content).toBe('ABCDE');
  });

  it('recovers completion during disconnection without any new websocket frame', async () => {
    vi.mocked(fetchThreadSnapshot).mockResolvedValueOnce(snapshot());
    await synchronizeThread('thread-a');
    useIMStore.getState().setActiveThread('thread-a');
    transport.state = { ...transport.state, status: 'disconnected', disconnectedAt: 3 };
    transport.listener?.({ type: 'state.changed', state: transport.state });
    const completed = snapshot();
    completed.lastSeqId = 6;
    completed.messages[0] = { ...completed.messages[0], content: 'complete', status: 'completed' };
    completed.runs = [{
      id: 'run-a', threadId: 'thread-a', modelId: 'test', inputMessageId: 'user-a',
      outputMessageId: 'assistant-a', status: 'completed', createdAt: 1,
      startedAt: 1, completedAt: 6, error: null,
    }];
    vi.mocked(fetchThreadSnapshot).mockResolvedValueOnce(completed);
    transport.state = { ...transport.state, status: 'connected', connectedAt: 7 };
    transport.listener?.({ type: 'state.changed', state: transport.state });
    await Promise.resolve();
    await Promise.resolve();
    expect(fetchThreadSnapshot).toHaveBeenCalledTimes(2);
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0])
      .toMatchObject({ content: 'complete', status: 'completed' });
    expect(useIMStore.getState().detailsByThread['thread-a']?.runs[0].status).toBe('completed');
  });

  it('isolates a throwing listener from Store updates and other listeners', () => {
    const service = getIMService();
    const errorLog = vi.spyOn(console, 'error').mockImplementation(() => {});
    service.subscribe(() => { throw new Error('listener failure'); });
    const listener = vi.fn();
    service.subscribe(listener);
    emitDelta(1, 'A');
    emitDelta(2, 'B');
    expect(listener).toHaveBeenCalledTimes(2);
    expect(errorLog).toHaveBeenCalledTimes(2);
    errorLog.mockRestore();
  });

  it('refreshes a snapshot started before the socket opened', async () => {
    transport.state = { ...transport.state, status: 'connecting' };
    const response = deferred<ThreadSnapshot>();
    const latest = snapshot();
    latest.lastSeqId = 3;
    latest.messages[0].content = 'ABC';
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise)
      .mockResolvedValueOnce(latest);
    useIMStore.getState().setActiveThread('thread-a');
    const pending = synchronizeThread('thread-a');
    await Promise.resolve();
    transport.state = { ...transport.state, status: 'connected' };
    transport.listener?.({ type: 'state.changed', state: transport.state });
    response.resolve(snapshot());
    await pending;
    expect(fetchThreadSnapshot).toHaveBeenCalledTimes(2);
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0].content).toBe('ABC');
  });

  it('drops covered events and applies later deltas once, preserving local messages and unread', async () => {
    const response = deferred<ThreadSnapshot>();
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise);
    useIMStore.getState().addSendingMessage('thread-a', 'local-user', 'hello');
    useIMStore.getState().markThreadUnread('thread-a');

    const pending = synchronizeThread('thread-a');
    expect(useIMStore.getState().detailLoadStateByThread['thread-a']?.status).toBe('loading');
    await Promise.resolve();
    emit({
      type: 'message.started', threadId: 'thread-a', runId: 'run-a',
      messageId: 'assistant-a', seqId: 1, timestamp: 1,
      payload: { role: 'assistant', parts: [], format: 'plain_text', createdAt: 1 },
    });
    emitDelta(2, 'B');
    emitDelta(3, 'C');
    response.resolve(snapshot());
    await pending;
    emitDelta(3, 'C');
    emitDelta(4, 'D');

    const state = useIMStore.getState();
    expect(state.detailsByThread['thread-a']?.messages.map((message) => message.content))
      .toEqual(['ABCD', 'hello']);
    expect(state.detailLoadStateByThread['thread-a']?.status).toBe('ready');
    expect(state.unreadByThread['thread-a']).toBe(true);
  });

  it('shares the same in-flight promise without blocking another thread', async () => {
    const response = deferred<ThreadSnapshot>();
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise)
      .mockResolvedValueOnce(snapshot('thread-b'));

    const first = synchronizeThread('thread-a');
    expect(synchronizeThread('thread-a')).toBe(first);
    await synchronizeThread('thread-b');
    expect(fetchThreadSnapshot).toHaveBeenCalledTimes(2);
    expect(useIMStore.getState().detailLoadStateByThread['thread-b']?.status).toBe('ready');
    response.resolve(snapshot());
    await first;
  });

  it('keeps content and unread on failure, then resumes buffered events after retry', async () => {
    useIMStore.getState().applySnapshot(snapshot());
    useIMStore.getState().markThreadUnread('thread-a');
    vi.mocked(fetchThreadSnapshot).mockRejectedValueOnce(new Error('加载失败'));
    await synchronizeThread('thread-a');
    emitDelta(3, 'C');

    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0].content).toBe('AB');
    expect(useIMStore.getState().detailLoadStateByThread['thread-a'])
      .toEqual({ status: 'error', message: '加载失败' });
    expect(useIMStore.getState().unreadByThread['thread-a']).toBe(true);

    vi.mocked(fetchThreadSnapshot).mockResolvedValueOnce(snapshot());
    await synchronizeThread('thread-a');
    expect(useIMStore.getState().detailsByThread['thread-a']?.messages[0].content).toBe('ABC');
    expect(useIMStore.getState().detailLoadStateByThread['thread-a']?.status).toBe('ready');
  });

  it('finishes caching after navigation without clearing the previous thread unread', async () => {
    const response = deferred<ThreadSnapshot>();
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise);
    useIMStore.getState().setActiveThread('thread-a');
    useIMStore.getState().markThreadUnread('thread-a');
    const pending = synchronizeThread('thread-a');
    await Promise.resolve();
    useIMStore.getState().setActiveThread('thread-b');
    response.resolve(snapshot());
    await pending;

    expect(useIMStore.getState().detailLoadStateByThread['thread-a']?.status).toBe('ready');
    expect(useIMStore.getState().activeThreadId).toBe('thread-b');
    expect(useIMStore.getState().unreadByThread['thread-a']).toBe(true);
  });

  it.each(['identity', 'reset', 'delete'] as const)('ignores a snapshot invalidated by %s', async (reason) => {
    const response = deferred<ThreadSnapshot>();
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise);
    const pending = synchronizeThread('thread-a');
    await Promise.resolve();

    if (reason === 'identity') {
      useAuthStore.getState().clearSession();
    } else if (reason === 'reset') {
      useIMStore.getState().reset();
    } else {
      useIMStore.setState({ detailLoadStateByThread: {} });
    }
    const before = useIMStore.getState();
    response.resolve(snapshot());
    await pending;
    expect(useIMStore.getState()).toBe(before);
  });

  it('invalidates on disconnect and does not let the old task remove its replacement', async () => {
    const oldResponse = deferred<ThreadSnapshot>();
    const newResponse = deferred<ThreadSnapshot>();
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(oldResponse.promise)
      .mockReturnValueOnce(newResponse.promise);
    const oldTask = synchronizeThread('thread-a');
    await Promise.resolve();
    getIMService().disconnect();
    expect(useIMStore.getState().detailLoadStateByThread['thread-a']?.status).toBe('error');

    const newTask = synchronizeThread('thread-a');
    await Promise.resolve();
    oldResponse.resolve(snapshot());
    await oldTask;
    expect(useIMStore.getState().detailsByThread['thread-a']).toBeUndefined();
    expect(synchronizeThread('thread-a')).toBe(newTask);
    newResponse.resolve(snapshot());
    await newTask;
    expect(useIMStore.getState().detailLoadStateByThread['thread-a']?.status).toBe('ready');
  });

  it('does not restore errors or data after reset and disconnect', async () => {
    const response = deferred<ThreadSnapshot>();
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise);
    const pending = synchronizeThread('thread-a');
    await Promise.resolve();
    useIMStore.getState().reset();
    getIMService().disconnect();
    response.reject(new Error('旧请求失败'));
    await pending;
    expect(useIMStore.getState().detailLoadStateByThread).toEqual({});
    expect(useIMStore.getState().detailsByThread).toEqual({});
  });

  it('ignores requests from a destroyed runtime', async () => {
    const response = deferred<ThreadSnapshot>();
    vi.mocked(fetchThreadSnapshot).mockReturnValueOnce(response.promise);
    const pending = synchronizeThread('thread-a');
    await Promise.resolve();
    destroyIMService();
    getIMService();
    const before = useIMStore.getState();
    response.resolve(snapshot());
    await pending;
    expect(useIMStore.getState()).toBe(before);
  });
});
