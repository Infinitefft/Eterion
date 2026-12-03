import { beforeEach, describe, expect, it } from 'vitest';

import type { ContentEvent, ContentPart } from '@/features/generative-ui/types/content';
import type { UIState } from '@/features/generative-ui/types/ui-block';
import type { ThreadSnapshot } from '@/service/im/types';

import { useIMStore } from './im-store';

function start(messageId = 'answer', threadId = 'thread') {
  useIMStore.getState().applyEnvelope({
    type: 'message.started', threadId, messageId, runId: `run-${messageId}`,
    seqId: 1, timestamp: 1,
    payload: { role: 'assistant', format: 'markdown', parts: [], createdAt: 1 },
  });
}

function content(payload: ContentEvent, messageId = 'answer', threadId = 'thread') {
  useIMStore.getState().applyEnvelope({
    type: 'message.content', threadId, messageId, runId: `run-${messageId}`,
    seqId: 2, timestamp: 2, payload,
  });
}

function block(id = 'form', initialState: UIState = { name: '', done: false, amount: 1 }) {
  content({ type: 'ui.start', block: { id, initialState } });
}

function message() {
  return useIMStore.getState().detailsByThread.thread!.messages[0];
}

function interaction() {
  return useIMStore.getState().detailsByThread.thread!.uiInteractions!.answer.form;
}

function snapshot(parts: ContentPart[] | null): ThreadSnapshot {
  return {
    thread: { id: 'thread', title: 'test', createdAt: 1, updatedAt: 2 },
    messages: [{
      id: 'answer', threadId: 'thread', runId: 'run-answer', role: 'assistant',
      content: 'raw model output', parts, format: 'markdown', status: 'streaming',
      createdAt: 1, completedAt: null, error: null,
    }],
    runs: [], blocks: [], lastSeqId: 5,
  };
}

beforeEach(() => useIMStore.getState().reset());

describe('structured message content', () => {
  it('assembles ordered text, nested cards and multiple blocks using MVP semantics', () => {
    start();
    content({ type: 'text.delta', text: 'before' });
    content({ type: 'text.delta', text: ' card' });
    block();
    content({ type: 'ui.node', blockId: 'form', node: {
      id: 'root', type: 'card', label: 'Form', parentId: null,
    } });
    const accepted = message().parts;
    content({ type: 'ui.node', blockId: 'form', node: {
      id: 'nested', type: 'card', label: 'Nested', parentId: 'root',
    } });
    content({ type: 'ui.node', blockId: 'form', node: {
      id: 'input', type: 'input', label: 'Name', bind: 'name', parentId: 'nested',
    } });
    content({ type: 'ui.end', blockId: 'form' });
    content({ type: 'text.delta', text: 'between' });
    block('picture', {});
    content({ type: 'ui.node', blockId: 'picture', node: {
      id: 'photo', type: 'image', label: 'Photo', alt: 'photo',
      url: 'https://example.com/photo.png', parentId: null,
    } });
    content({ type: 'text.delta', text: 'after' });
    expect(message().parts?.map((part) => part.type)).toEqual(['text', 'ui', 'text', 'ui', 'text']);
    expect(message().parts?.[0]).toEqual({ type: 'text', text: 'before card' });
    expect(message().parts?.[1]).toMatchObject({ block: { tree: {
      id: 'root', children: [{ id: 'nested', children: [{ id: 'input', bind: 'name' }] }],
    } } });
    expect(JSON.stringify(message().parts)).not.toContain('parentId');
    expect(accepted?.[1]).toMatchObject({ block: { tree: { children: [] } } });
    expect(message().content).toBe('before cardbetweenafter');
  });

  it('distinguishes legacy null, structured empty and a block without its root', () => {
    useIMStore.getState().applySnapshot(snapshot(null));
    expect(message().parts).toBeNull();
    useIMStore.getState().reset();
    start();
    expect(message().parts).toEqual([]);
    block();
    expect(message().parts?.[0]).toMatchObject({ type: 'ui', block: { tree: null } });
    expect(interaction().values).toEqual({ name: '', done: false, amount: 1 });
    useIMStore.getState().addSendingMessage('thread', 'question', 'hello');
    expect(useIMStore.getState().detailsByThread.thread?.messages[1].parts).toBeNull();
  });

  it.each(['completed', 'failed', 'cancelled'] as const)('keeps accepted content and warnings on %s', (status) => {
    start();
    block();
    const warning: ContentEvent = { type: 'warning', code: 'invalid_ui', message: 'invalid node', blockId: 'form' };
    content(warning);
    expect(message().status).toBe('streaming');
    expect(message().error).toBeNull();
    const parts = message().parts;
    useIMStore.getState().applyEnvelope({
      type: 'message.completed', threadId: 'thread', messageId: 'answer', runId: 'run-answer',
      seqId: 5, timestamp: 5, payload: {
        role: 'assistant', content: ':::ui\nraw', parts, format: 'markdown', status,
        createdAt: 1, completedAt: 5, error: status === 'failed' ? { code: 'failure', message: 'stopped' } : null,
      },
    });
    content({ type: 'text.delta', text: 'late' });
    expect(message()).toMatchObject({ status, content: ':::ui\nraw', parts, contentWarnings: [warning] });
  });
});

describe('UI interaction state', () => {
  it('preserves edits and form state through appended nodes, completion and snapshot replacement', () => {
    start();
    const initialState = { name: '', done: false, amount: 1 };
    block('form', initialState);
    const store = useIMStore.getState();
    store.updateUIField('thread', 'answer', 'form', 'name', 'Alice');
    store.updateUIField('thread', 'answer', 'form', 'done', true);
    store.updateUIField('thread', 'answer', 'form', 'amount', 5);
    store.touchUIFields('thread', 'answer', 'form', ['name', 'done']);
    store.setUISubmitError('thread', 'answer', 'form', 'template error');
    const edited = interaction();
    content({ type: 'ui.node', blockId: 'form', node: {
      id: 'root', type: 'card', label: 'Form', parentId: null,
    } });
    expect(interaction()).toBe(edited);
    const parts = message().parts;
    store.applyEnvelope({
      type: 'message.completed', threadId: 'thread', messageId: 'answer', runId: 'run-answer',
      seqId: 5, timestamp: 5, payload: {
        role: 'assistant', content: 'full raw output', parts: structuredClone(parts), format: 'markdown',
        status: 'completed', createdAt: 1, completedAt: 5, error: null,
      },
    });
    expect(interaction()).toBe(edited);
    store.applySnapshot(snapshot(structuredClone(parts)));
    expect(interaction()).toBe(edited);
    expect(interaction()).toMatchObject({
      values: { name: 'Alice', done: true, amount: 5 },
      touched: { name: true, done: true, amount: true }, submitError: 'template error',
    });
    expect(initialState).toEqual({ name: '', done: false, amount: 1 });
    expect(message().parts?.[0]).toMatchObject({ block: { initialState } });
  });

  it('isolates the same block ID across messages and threads', () => {
    for (const [messageId, threadId] of [['answer', 'thread'], ['other', 'thread'], ['answer', 'elsewhere']]) {
      start(messageId, threadId);
      content({ type: 'ui.start', block: { id: 'form', initialState: { name: '' } } }, messageId, threadId);
    }
    useIMStore.getState().updateUIField('thread', 'answer', 'form', 'name', 'Alice');
    const details = useIMStore.getState().detailsByThread;
    expect(details.thread?.uiInteractions?.answer.form.values.name).toBe('Alice');
    expect(details.thread?.uiInteractions?.other.form.values.name).toBe('');
    expect(details.elsewhere?.uiInteractions?.answer.form.values.name).toBe('');
  });

  it('initializes new snapshot blocks, prunes removed blocks and messages, and preserves surviving edits', () => {
    start();
    block();
    block('removed');
    start('removed-message');
    content({ type: 'ui.start', block: { id: 'form', initialState: {} } }, 'removed-message');
    useIMStore.getState().updateUIField('thread', 'answer', 'form', 'name', 'Alice');
    const parts: ContentPart[] = [
      { type: 'ui', id: 'form', block: { id: 'form', initialState: { name: 'server initial' }, tree: null } },
      { type: 'ui', id: 'new', block: { id: 'new', initialState: { amount: 2 }, tree: null } },
    ];
    useIMStore.getState().applySnapshot(snapshot(parts));
    const states = useIMStore.getState().detailsByThread.thread?.uiInteractions;
    expect(Object.keys(states ?? {})).toEqual(['answer']);
    expect(Object.keys(states?.answer ?? {})).toEqual(['form', 'new']);
    expect(states?.answer.form.values.name).toBe('Alice');
    expect(states?.answer.new.values).toEqual({ amount: 2 });
    expect(parts[0]).toMatchObject({ block: { initialState: { name: 'server initial' } } });
    useIMStore.getState().applySnapshot(snapshot(null));
    expect(useIMStore.getState().detailsByThread.thread?.uiInteractions).toEqual({});
  });

  it('survives navigation, clears on deletion/reset and ignores late content or edits', () => {
    start();
    block();
    const store = useIMStore.getState();
    store.setActiveThread('elsewhere');
    expect(interaction().values.name).toBe('');
    useIMStore.setState({ detailsByThread: {} });
    content({ type: 'ui.start', block: { id: 'form', initialState: {} } });
    store.updateUIField('thread', 'answer', 'form', 'name', 'late');
    expect(useIMStore.getState().detailsByThread.thread).toBeUndefined();
    start();
    block();
    store.reset();
    expect(useIMStore.getState().detailsByThread).toEqual({});
  });

  it('does not introduce fields outside the declared initial state', () => {
    start();
    block();
    useIMStore.getState().updateUIField('thread', 'answer', 'form', 'unknown', 'value');
    expect(interaction().values).not.toHaveProperty('unknown');
  });
});
