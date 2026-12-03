import { renderToStaticMarkup } from 'react-dom/server';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import type { ContentPart } from '@/features/generative-ui/types/content';
import type { ButtonNode } from '@/features/generative-ui/types/nodes/button';
import type { UINodeRenderer } from '@/features/generative-ui/UINodeRenderer';
import { useAuthStore } from '@/store/auth-store';
import { useIMStore } from '@/store/im-store';

import { ChatMessageList } from './ChatMessageList';

import type { ComponentProps } from 'react';

const fixture = vi.hoisted(() => ({
  send: vi.fn<(text: string) => Promise<void> | null>(), canSend: true,
  renderer: null as ComponentProps<typeof UINodeRenderer> | null,
}));
vi.mock('@/features/chat/model/ChatSubmission', () => ({ useChatSubmission: () => fixture }));
vi.mock('@/features/generative-ui/UINodeRenderer', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/features/generative-ui/UINodeRenderer')>();
  return { UINodeRenderer: (props: ComponentProps<typeof UINodeRenderer>) => {
    fixture.renderer = props;
    return <actual.UINodeRenderer {...props} />;
  } };
});
vi.mock('@/store/im-store', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/store/im-store')>();
  return { useIMStore: Object.assign(
    (selector: (state: ReturnType<typeof actual.useIMStore.getState>) => unknown) => selector(actual.useIMStore.getState()),
    actual.useIMStore,
  ) };
});

const button: ButtonNode = { id: 'submit', type: 'button', label: 'Submit form', keys: ['name'], promptTemplate: '姓名：{{name}}' };
function parts(): ContentPart[] {
  return [
    { type: 'text', text: '**Before**' },
    { type: 'ui', id: 'form', block: { id: 'form', initialState: { name: '' }, tree: {
      id: 'root', type: 'card', label: 'Form', children: [
        { id: 'name', type: 'input', label: 'Name', bind: 'name', required: true }, button,
      ],
    } } },
    { type: 'text', text: 'After' },
  ];
}
function seed(contentParts: ContentPart[] | null = parts(), status: 'completed' | 'streaming' = 'completed') {
  useIMStore.getState().applySnapshot({
    thread: { id: 'thread', title: 'test', createdAt: 1, updatedAt: 1 },
    messages: [{ id: 'answer', threadId: 'thread', runId: 'run', role: 'assistant', format: 'markdown',
      parts: contentParts, content: 'RAW_PROTOCOL_SHOULD_NOT_BE_VISIBLE', status,
      createdAt: 1, completedAt: 2, error: null }],
    runs: [], blocks: [
      { kind: 'thinking', id: 'thought', threadId: 'thread', runId: 'run', content: 'SECRET_THINKING', status: 'completed' },
      { kind: 'tool', id: 'tool', threadId: 'thread', runId: 'run', name: 'knowledge_search', displayName: 'SECRET_RAG',
        status: 'completed', args: null, summary: 'SECRET_TOOL', result: null, error: null },
      { kind: 'hitl', id: 'hitl', threadId: 'thread', runId: 'run', status: 'requested',
        questions: [{ questionId: 'q', prompt: 'SECRET_HITL' }], answers: null },
    ], lastSeqId: 5,
  });
}
function render() { return renderToStaticMarkup(<ChatMessageList threadId='thread' />); }
beforeEach(() => {
  useIMStore.getState().reset();
  useIMStore.getState().setActiveThread('thread');
  fixture.send.mockReset();
  fixture.send.mockResolvedValue(undefined);
  fixture.canSend = true;
  fixture.renderer = null;
});

describe('chat content without Agent process presentation', () => {
  it('renders text and cards in order and keeps process data hidden but intact', () => {
    seed();
    const html = render();
    expect(html.indexOf('<strong>Before</strong>')).toBeLessThan(html.indexOf('Submit form'));
    expect(html.indexOf('Submit form')).toBeLessThan(html.indexOf('After'));
    expect(html).not.toContain('RAW_PROTOCOL');
    expect(html).not.toContain('SECRET_');
    expect(useIMStore.getState().detailsByThread.thread?.blocks).toHaveLength(3);
  });

  it('renders legacy null content but never falls back for an empty structured reply', () => {
    seed(null);
    expect(render()).toContain('RAW_PROTOCOL_SHOULD_NOT_BE_VISIBLE');
    seed([]);
    expect(render()).not.toContain('RAW_PROTOCOL');
  });

  it('keeps waiting until the first visible node, regardless of runtime blocks', () => {
    seed([{ type: 'ui', id: 'form', block: { id: 'form', initialState: {}, tree: null } }], 'streaming');
    const html = render();
    expect(html).toContain('chat-assistant-thinking');
    expect(html).not.toContain('SECRET_');
  });

  it('validates before sending, reads the latest field values and retains the old form', async () => {
    seed();
    render();
    fixture.renderer!.onSubmit(button);
    expect(fixture.send).not.toHaveBeenCalled();
    expect(useIMStore.getState().detailsByThread.thread?.uiInteractions?.answer.form.touched.name).toBe(true);
    fixture.renderer!.onStateChange('name', 'Alice');
    fixture.renderer!.onSubmit(button);
    expect(fixture.send).toHaveBeenCalledWith('姓名：Alice');
    await Promise.resolve();
    expect(useIMStore.getState().detailsByThread.thread?.uiInteractions?.answer.form.values.name).toBe('Alice');
  });

  it('reports template and transport errors without clearing input', async () => {
    seed();
    useIMStore.getState().updateUIField('thread', 'answer', 'form', 'name', 'Alice');
    render();
    fixture.renderer!.onSubmit({ ...button, promptTemplate: '{{missing}}' });
    expect(fixture.send).not.toHaveBeenCalled();
    expect(useIMStore.getState().detailsByThread.thread?.uiInteractions?.answer.form.submitError).toContain('未声明');
    fixture.send.mockRejectedValueOnce(new Error('network failure'));
    fixture.renderer!.onSubmit(button);
    await vi.waitFor(() => expect(useIMStore.getState().detailsByThread.thread?.uiInteractions?.answer.form.submitError).toBe('network failure'));
    expect(useIMStore.getState().detailsByThread.thread?.uiInteractions?.answer.form.values.name).toBe('Alice');
  });

  it('does not submit while blocked or apply a late failure after identity changes', async () => {
    seed();
    useIMStore.getState().updateUIField('thread', 'answer', 'form', 'name', 'Alice');
    fixture.canSend = false;
    render();
    fixture.renderer!.onSubmit(button);
    expect(fixture.send).not.toHaveBeenCalled();
    fixture.canSend = true;
    let reject!: (error: Error) => void;
    fixture.send.mockReturnValueOnce(new Promise<void>((_, fail) => { reject = fail; }));
    fixture.renderer!.onSubmit(button);
    useAuthStore.getState().clearSession();
    reject(new Error('late'));
    await Promise.resolve();
    expect(useIMStore.getState().detailsByThread.thread?.uiInteractions?.answer.form.submitError).toBeNull();
  });
});
